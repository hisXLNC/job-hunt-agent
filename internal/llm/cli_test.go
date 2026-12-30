package llm

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// A long system prompt (a CV and profile) goes through a file, so the command
// line stays short; the file is gone afterwards.
func TestCLISystemPromptGoesThroughAFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the stand-in")
	}
	dir := t.TempDir()
	fake := filepath.Join(dir, "claude")
	script := `#!/bin/sh
total=0
for a in "$@"; do total=$((total + ${#a})); done
while [ $# -gt 0 ]; do
  if [ "$1" = "--system-prompt-file" ]; then f="$2"; fi
  if [ "$1" = "--system-prompt" ]; then echo "inline" >&2; exit 3; fi
  shift
done
cat > /dev/null
n=$(wc -c < "$f")
printf '{"type":"result","result":"%s %s %s","is_error":false}\n' "$n" "$total" "$(head -c 5 "$f")"
`
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work")
	c := &CLI{Path: fake, Dir: work}
	system := "HELLO" + strings.Repeat("x", 60000)
	res, err := c.Do(context.Background(), Request{System: system, Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(res.Text)
	if len(f) != 3 || f[0] != "60005" || f[2] != "HELLO" {
		t.Fatalf("the stand-in saw %q", res.Text)
	}
	if len(f[1]) > 4 {
		t.Fatalf("the command line is %s characters", f[1])
	}
	left, _ := os.ReadDir(work)
	if len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

// A program Claude Code started can outlive it and keep hold of its output.
// The request ends all the same: it holds one of the few places there are.
func TestCLIDoesNotWaitForWhatWasLeftBehind(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the stand-in")
	}
	defer func(d time.Duration) { letGo = d }(letGo)
	letGo = 300 * time.Millisecond
	fake := filepath.Join(t.TempDir(), "claude")
	write := func(script string) {
		if err := os.WriteFile(fake, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// It answered and ended; something it started did not.
	write("cat >/dev/null\nsleep 20 &\nprintf '{\"type\":\"result\",\"result\":\"fine\",\"is_error\":false}\\n'\n")
	c := &CLI{Path: fake, Dir: t.TempDir()}
	start := time.Now()
	res, err := c.Do(context.Background(), Request{Prompt: "hi"})
	if err != nil || res.Text != "fine" {
		t.Fatalf("the answer was lost: %q %v", res.Text, err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("waited %s for a program nobody needs", d)
	}
	// The person pressed Stop while it was working.
	write("sleep 20 &\nsleep 20\n")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start = time.Now()
	if _, err := c.Do(ctx, Request{Prompt: "hi"}); err == nil {
		t.Fatal("a stopped request has no answer")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("still held %s after it was stopped", d)
	}
}

// Claude says when a plan's usage comes back, with a day for the weekly limit.
func TestResetTime(t *testing.T) {
	istanbul := time.FixedZone("+03", 3*3600)
	now := time.Date(2026, 12, 30, 1, 30, 0, 0, istanbul) // a Wednesday
	for msg, want := range map[string]time.Time{
		"You've hit your limit · resets 6am (Europe/Istanbul)":         time.Date(2026, 12, 30, 6, 0, 0, 0, istanbul),
		"5-hour limit reached ∙ resets 12:30am":                        time.Date(2026, 12, 31, 0, 30, 0, 0, istanbul),
		"You've hit your weekly limit · resets Dec 31, 6am":            time.Date(2026, 12, 31, 6, 0, 0, 0, istanbul),
		"You've hit your weekly limit · resets Jan 3 at 5pm":           time.Date(2027, 1, 3, 17, 0, 0, 0, istanbul),
		"You've hit your weekly limit · resets Jan 3, 5:15pm":          time.Date(2027, 1, 3, 17, 15, 0, 0, istanbul),
		"You've hit your weekly limit · resets Fri 9am":                time.Date(2027, 1, 1, 9, 0, 0, 0, istanbul),
		"You've hit your weekly limit · resets Wednesday at 1am":       time.Date(2027, 1, 6, 1, 0, 0, 0, istanbul),
		"You're out of usage, and it doesn't say when it will be back": {},
		"Your usage resets at 3pm UTC":                                 time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC),
	} {
		if got := resetTime(msg, now); !got.Equal(want) {
			t.Errorf("%q: got %s, want %s", msg, got, want)
		}
	}
}

func TestShortKeepsWholeLetters(t *testing.T) {
	s := short(strings.Repeat("é", 400))
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) != 301 {
		t.Errorf("cut in the middle of a letter: %q", s[len(s)-8:])
	}
}
