package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"jobhunt/internal/connector"
)

func fromApp(t *testing.T, h http.Handler, tool, args string) connector.Reply {
	t.Helper()
	w := do(h, call{method: "POST", path: "/api/connector", marker: true, body: `{"tool":"` + tool + `","args":` + args + `}`})
	if w.Code != 200 {
		t.Fatalf("%s: %d %s", tool, w.Code, w.Body)
	}
	var r connector.Reply
	json.Unmarshal(w.Body.Bytes(), &r)
	return r
}

func TestTheClaudeAppLooksAndAdds(t *testing.T) {
	srv, h := newServer(t)
	for _, tl := range connector.Tools {
		if r := fromApp(t, h, tl.Name, `{}`); strings.Contains(r.Text, "no tool") {
			t.Errorf("%s is offered but not answered", tl.Name)
		}
	}
	r := fromApp(t, h, "add_role", `{"title":"Tax Technology Manager","company":"Acme","description":"`+strings.Repeat("Leads the tax systems work. ", 10)+`"}`)
	if r.Failed {
		t.Fatalf("not added: %+v", r)
	}
	var added struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal([]byte(r.Text), &added)
	if role, err := srv.S.Role(added.ID); err != nil || role.Company != "Acme" {
		t.Fatalf("role %d: %v", added.ID, err)
	}
	if r := fromApp(t, h, "list_roles", `{"words":"technology","stage":"new,found","closed":"all","page":1}`); r.Failed || !strings.Contains(r.Text, "Tax Technology Manager") {
		t.Errorf("listed %+v", r)
	}
	if r := fromApp(t, h, "get_role", `{"id":`+strconv.FormatInt(added.ID, 10)+`}`); r.Failed || !strings.Contains(r.Text, "Acme") {
		t.Errorf("read %+v", r)
	}
	if r := fromApp(t, h, "get_role", `{}`); !r.Failed {
		t.Errorf("a role with no number: %+v", r)
	}
}

// What waits for the person's button in Job Hunt waits for it here too, and
// what the assistant may never do is refused.
func TestTheClaudeAppKeepsTheRules(t *testing.T) {
	srv, h := newServer(t)
	id, err := srv.E.AddRole("Acme", "Analyst", "", "", strings.Repeat("Looks after the numbers. ", 10), "manual")
	if err != nil {
		t.Fatal(err)
	}
	closing := `{"method":"POST","path":"/api/roles/` + strconv.FormatInt(id, 10) + `/no","body":{"reason":"too junior"},"why":"You asked"}`
	for range 2 {
		if r := fromApp(t, h, "job_hunt_change", closing); r.Failed || !strings.Contains(r.Text, "waiting for the user's OK") {
			t.Fatalf("closing a role: %+v", r)
		}
	}
	if role, _ := srv.S.Role(id); role.Closed != "" {
		t.Fatal("the role was closed without the person's button")
	}
	var v chatView
	json.Unmarshal(do(h, call{path: "/api/assistant"}).Body.Bytes(), &v)
	if len(v.Turns) != 1 || len(v.Turns[0].Extra.Held) != 1 {
		t.Fatalf("asked twice, shown %d times", len(v.Turns))
	}
	if w := do(h, call{method: "POST", path: "/api/assistant/confirm", marker: true, body: `{"turn":` + strconv.FormatInt(v.Turns[0].ID, 10) + `,"index":0,"ok":true}`}); !strings.Contains(w.Body.String(), "done") {
		t.Fatalf("the button: %s", w.Body)
	}
	if role, _ := srv.S.Role(id); role.Closed == "" {
		t.Error("the button did nothing")
	}
	// An address the app never showed waits as well.
	if r := fromApp(t, h, "add_role", `{"title":"T","company":"C","url":"https://made.up.example/x","description":"`+strings.Repeat("words ", 30)+`"}`); !strings.Contains(r.Text, "waiting for the user's OK") {
		t.Errorf("a strange address: %+v", r)
	}
	for _, args := range []string{
		`{"method":"POST","path":"/api/quit"}`, `{"method":"PUT","path":"/api/claudeapp","body":{"on":false}}`, `{"method":"POST","path":"/api/connector","body":{}}`,
		`{"method":"POST","path":"/api/assistant/confirm","body":{"turn":1,"index":0,"ok":true}}`, `{"method":"PUT","path":"/api/otherai","body":{"key":"x"}}`,
		`{"method":"GET","path":"/api/today"}`, `{"method":"POST","path":"https://example.com/api/roles"}`,
	} {
		if r := fromApp(t, h, "job_hunt_change", args); !r.Failed {
			t.Errorf("%s was let through: %+v", args, r)
		}
	}
	if r := fromApp(t, h, "job_hunt_look", `{"path":"/api/owncal"}`); !r.Failed {
		t.Errorf("the calendar's address was read: %+v", r)
	}
	if w := do(h, call{method: "POST", path: "/api/connector", marker: true, origin: "https://example.com", body: `{"tool":"job_hunt_today"}`}); w.Code == 200 {
		t.Error("a web page got in")
	}
}

func TestTheClaudeAppSwitch(t *testing.T) {
	srv, h := newServer(t)
	if w := do(h, call{method: "PUT", path: "/api/claudeapp", marker: true, body: `{"on":true}`}); w.Code == 200 {
		t.Error("switched on where the Claude app is out of reach")
	}
	dir := t.TempDir()
	app := connector.ClaudeApp{Config: filepath.Join(dir, "c.json"), Command: filepath.Join(dir, connector.Program)}
	srv.ClaudeApp = func() connector.ClaudeApp { return app }
	os.WriteFile(app.Config, []byte(`{"mcpServers":{"job-hunt":{"command":"old.exe"}}}`), 0o600)
	if b := do(h, call{path: "/api/connections"}).Body.String(); !strings.Contains(b, `"claude_app":{"can":true,"on":false,"other":true}`) {
		t.Errorf("the settings page is told %.200s", b)
	}
	if w := do(h, call{method: "PUT", path: "/api/claudeapp", marker: true, body: `{"on":true}`}); w.Code != 200 || !app.State().On {
		t.Errorf("not switched: %d %s", w.Code, w.Body)
	}
}
