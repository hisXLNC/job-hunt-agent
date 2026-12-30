package llm

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func argAfter(args []string, flag string) (string, bool) {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

// The command line for Claude Code: built-in tools off, the web only when
// asked for, a connector's tools only when named, and never a way around the
// permission check.
func TestCLIArgs(t *testing.T) {
	plain := cliArgs("claude-haiku-5-5", "/tmp/s.txt", Request{Effort: "low"})
	if m, _ := argAfter(plain, "--model"); m != "claude-haiku-5-5" {
		t.Errorf("model = %q", m)
	}
	if v, _ := argAfter(plain, "--effort"); v != "low" {
		t.Errorf("effort = %q", v)
	}
	if v, ok := argAfter(plain, "--tools"); !ok || v != "" {
		t.Errorf("built-in tools must be off: %q %v", v, ok)
	}
	if _, ok := argAfter(plain, "--allowedTools"); ok {
		t.Error("nothing is allowed on a plain request")
	}
	tools := cliArgs("m", "f", Request{Tools: []string{"mcp__claude_ai_Indeed__search_jobs", "Bash", "mcp__x__y(*)", "mcp__claude_ai_Indeed__get_job_details"}})
	allow, _ := argAfter(tools, "--allowedTools")
	if allow != "mcp__claude_ai_Indeed__search_jobs,mcp__claude_ai_Indeed__get_job_details" {
		t.Errorf("only well-formed connector tools may be allowed, got %q", allow)
	}
	if v, _ := argAfter(tools, "--tools"); v != "" {
		t.Errorf("a connector request still has no built-in tools: %q", v)
	}
	web := cliArgs("m", "f", Request{Web: true})
	if allow, _ := argAfter(web, "--allowedTools"); allow != "WebSearch,WebFetch" {
		t.Errorf("web allow = %q", allow)
	}
	// With the person's CV in the request, no address is opened.
	own := cliArgs("m", "f", Request{Web: true, Own: true})
	if v, _ := argAfter(own, "--tools"); v != "WebSearch" {
		t.Errorf("tools beside the person's own details = %q", v)
	}
	if allow, _ := argAfter(own, "--allowedTools"); allow != "WebSearch" {
		t.Errorf("allowed beside the person's own details = %q", allow)
	}
	for _, a := range append(append(append(plain, tools...), web...), own...) {
		if strings.Contains(a, "dangerously") || strings.Contains(a, "bypass") || a == "--permission-mode" {
			t.Errorf("no permission bypass, got %q", a)
		}
	}
}

// Claude Code keeps a record of every request unless told not to. Job Hunt
// makes thousands and never opens one again: left alone they grew to 380,000
// files and brought the Claude app on the same computer to a standstill.
func TestCLIKeepsNoSessions(t *testing.T) {
	for name, req := range map[string]Request{
		"plain":      {},
		"shaped":     {Schema: Obj("a", Str(""))},
		"web":        {Web: true},
		"pictures":   {Images: []Image{{Mime: "image/png", Data: []byte("x")}}},
		"connectors": {Tools: []string{"mcp__claude_ai_Indeed__search_jobs"}, UserSettings: true},
		"listing":    {ListConnectors: true, UserSettings: true},
	} {
		if args := cliArgs("m", "f", req); !slices.Contains(args, "--no-session-persistence") {
			t.Errorf("%s request leaves a session behind: %q", name, args)
		}
	}
	// The settings a request may ask for still land where they belong.
	args := cliArgs("m", "f", Request{UserSettings: true, Images: []Image{{}}})
	if v, _ := argAfter(args, "--setting-sources"); v != "user" {
		t.Errorf("setting sources = %q", v)
	}
	if v, _ := argAfter(args, "--output-format"); v != "stream-json" {
		t.Errorf("output format = %q", v)
	}
}

// A request that was waiting its turn when the plan ran out is not made.
func TestMeteredStopsTheOnesWaiting(t *testing.T) {
	var asked atomic.Int32
	m := &Metered{Slots: 1, Pick: func() (Engine, error) {
		return Func(func(ctx context.Context, r Request) (Response, error) {
			asked.Add(1)
			time.Sleep(50 * time.Millisecond)
			return Response{}, &LimitError{Msg: "out of usage", Until: time.Now().Add(time.Hour)}
		}), nil
	}}
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := m.Do(context.Background(), Request{Task: "read_role"})
			var lim *LimitError
			if !errors.As(err, &lim) {
				t.Errorf("want the limit, got %v", err)
			}
		}()
	}
	wg.Wait()
	if n := asked.Load(); n != 1 {
		t.Errorf("Claude was asked %d times after saying it is out of usage", n)
	}
}

// Shape sees every request before it goes out, and a request's own model
// wins over the engine's.
func TestMeteredShape(t *testing.T) {
	var seen Request
	m := &Metered{
		Pick: func() (Engine, error) {
			return Func(func(ctx context.Context, r Request) (Response, error) { seen = r; return Response{Text: "{}"}, nil }), nil
		},
		Shape: func(r *Request) {
			if r.Task == "read_role" {
				r.Model, r.Effort = "claude-haiku-5-5", "low"
			}
		},
	}
	m.Do(context.Background(), Request{Task: "read_role", Effort: "medium"})
	if seen.Model != "claude-haiku-5-5" || seen.Effort != "low" {
		t.Errorf("shape not applied: %+v", seen)
	}
	m.Do(context.Background(), Request{Task: "tailor", Effort: "high"})
	if seen.Model != "" || seen.Effort != "high" {
		t.Errorf("other tasks keep their own: %+v", seen)
	}
}
