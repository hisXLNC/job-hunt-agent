package connector

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func talk(t *testing.T, ask func(context.Context, string, json.RawMessage) Reply, lines ...string) map[string]map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, "1.2.3", ask); err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not one JSON message to a line: %q", l)
		}
		id, _ := json.Marshal(m["id"])
		got[string(id)] = m
	}
	return got
}

func TestTheClaudeAppIsAnswered(t *testing.T) {
	asked := ""
	got := talk(t, func(_ context.Context, name string, args json.RawMessage) Reply {
		asked = name + string(args)
		return Reply{Text: "two roles"}
	},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":"two","method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_roles","arguments":{"words":"tax"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"rm"}}`,
		`{"jsonrpc":"2.0","id":5,"method":"resources/list"}`,
		`not json`)
	if len(got) != 6 {
		t.Fatalf("%d answers, want 6 (a notice takes none): %v", len(got), got)
	}
	if v := got["1"]["result"].(map[string]any)["protocolVersion"]; v != "2025-03-26" {
		t.Errorf("speaks %v", v)
	}
	if n := len(got[`"two"`]["result"].(map[string]any)["tools"].([]any)); n != len(Tools) {
		t.Errorf("%d tools", n)
	}
	if b, _ := json.Marshal(got["3"]["result"]); !strings.Contains(string(b), "two roles") || asked != `list_roles{"words":"tax"}` {
		t.Errorf("the call was %q, the answer %s", asked, b)
	}
	if got["4"]["error"] == nil || got["5"]["error"] == nil || got["null"]["error"] == nil {
		t.Errorf("unknown things were not refused: %v", got)
	}
}

// A slow call doesn't keep the next one waiting.
func TestASlowCallHoldsNothingUp(t *testing.T) {
	quick := make(chan bool)
	talk(t, func(_ context.Context, name string, _ json.RawMessage) Reply {
		if name == "get_role" {
			select {
			case <-quick:
			case <-time.After(5 * time.Second):
				t.Error("the second call waited for the first")
			}
		} else {
			close(quick)
		}
		return Reply{}
	}, `{"id":1,"method":"tools/call","params":{"name":"get_role"}}`, `{"id":2,"method":"tools/call","params":{"name":"job_hunt_today"}}`)
}

func TestAskSaysWhenJobHuntIsNotThere(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	if r := Ask(port)(context.Background(), "job_hunt_today", nil); !r.Failed || !strings.Contains(r.Text, "isn't running") {
		t.Errorf("said %+v", r)
	}
	code, body := 200, `{"text":"hello"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/connector" || r.Header.Get("X-JobHunt") != "1" {
			t.Errorf("asked %s", r.URL.Path)
		}
		w.WriteHeader(code)
		w.Write([]byte(body))
	}))
	defer srv.Close()
	port = srv.Listener.Addr().(*net.TCPAddr).Port
	if r := Ask(port)(context.Background(), "job_hunt_today", nil); r.Failed || r.Text != "hello" {
		t.Errorf("said %+v", r)
	}
	code = 404
	if r := Ask(port)(context.Background(), "job_hunt_today", nil); !r.Failed || !strings.Contains(r.Text, "too old") {
		t.Errorf("said %+v", r)
	}
}

func TestTheClaudeAppsSettings(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, configName)
	me := filepath.Join(dir, Program)
	c := ClaudeApp{Config: cfg, Command: me}
	before := "\xef\xbb\xbf" + `{"mcpServers":{"other":{"command":"x","env":{"A":"<&>"}},"job-hunt":{"command":"C:\\Old\\JobHunt.exe","args":["--mcp"]}},"big":12345678901234567890}`
	os.WriteFile(cfg, []byte(before), 0o600)
	if s := c.State(); !s.Can || s.On || !s.Other {
		t.Fatalf("with another Job Hunt there: %+v", s)
	}
	// Taking this one out leaves the other's entry alone.
	if err := c.Set(false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cfg); string(b) != before {
		t.Fatalf("changed for nothing: %s", b)
	}
	if err := c.Set(true); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cfg)
	if s := c.State(); !s.On || s.Other || !strings.Contains(string(b), "<&>") || !strings.Contains(string(b), "12345678901234567890") {
		t.Fatalf("after adding: %+v %s", s, b)
	}
	if kept, _ := os.ReadFile(cfg + ".before-job-hunt"); string(kept) != before {
		t.Errorf("no copy of what was there: %s", kept)
	}
	if err := c.Set(false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(cfg); strings.Contains(string(b), entryName) || !strings.Contains(string(b), `"other"`) {
		t.Errorf("after taking it out: %s", b)
	}
	// A file that can't be understood is left alone.
	os.WriteFile(cfg, []byte("{broken"), 0o600)
	if c.Set(true) == nil {
		t.Error("a broken file was written over")
	}
	if b, _ := os.ReadFile(cfg); string(b) != "{broken" {
		t.Errorf("now %s", b)
	}
	// The first time there is no file at all.
	os.Remove(cfg)
	if err := c.Set(true); err != nil || !c.State().On {
		t.Errorf("starting from nothing: %v", err)
	}
	if (ClaudeApp{Config: cfg}).Set(true) == nil || (ClaudeApp{Command: me}).Set(true) == nil {
		t.Error("added without a program or a Claude app")
	}
}

func TestTheSettingsFileInUseIsPicked(t *testing.T) {
	a, b, c := t.TempDir(), t.TempDir(), t.TempDir()
	if got := pick([]string{filepath.Join(a, "none"), b}); got != filepath.Join(b, configName) {
		t.Errorf("with no file yet: %q", got)
	}
	for i, d := range []string{a, b} {
		f := filepath.Join(d, configName)
		os.WriteFile(f, []byte("{}"), 0o600)
		when := time.Now().Add(time.Duration(i-5) * time.Hour)
		os.Chtimes(f, when, when)
	}
	if got := pick([]string{a, b, c}); got != filepath.Join(b, configName) {
		t.Errorf("picked %q", got)
	}
	if got := pick(nil); got != "" {
		t.Errorf("made up %q", got)
	}
}
