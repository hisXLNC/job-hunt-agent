package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"jobhunt/internal/door"
)

// Another Windows account on this computer reaches the same address. It gets
// the page that says how to be let in, and nothing about the person.
func TestAnotherAccountOnThisComputerGetsNothing(t *testing.T) {
	srv, h := newServer(t)
	srv.Web = fstest.MapFS{"index.html": {Data: []byte("the app")}, "door.html": {Data: []byte("the door")}, "app.js": {Data: []byte("code")}}
	h = srv.Handler()
	for _, c := range []struct {
		method, path string
		code         int
		body         string
	}{
		{"GET", "/", 403, "the door"}, {"GET", "/index.html", 403, "the door"},
		{"GET", "/app.js", 200, "code"}, {"GET", "/theme.js", 200, "dataset"},
		{"GET", "/api/state", 403, `"locked":true`}, {"GET", "/api/events", 403, `"locked":true`}, {"GET", "/api/companies/1/logo", 403, `"locked":true`},
		{"PUT", "/api/llm", 403, `"locked":true`}, {"POST", "/api/quit", 403, `"locked":true`}, {"POST", "/api/ext/pair", 403, `"locked":true`},
		{"POST", "/api/door/answer", 403, `"locked":true`}, {"POST", "/api/door/renew", 403, `"locked":true`}, {"POST", "/api/window", 403, `"locked":true`},
		{"POST", "/api/connector", 403, "quit the Claude app"}, {"GET", "/api/door?id=1", 200, `"gone"`}, {"GET", "/open?k=1.2.3", 303, ""},
	} {
		w := do(h, call{method: c.method, path: c.path, body: "{}", marker: true, stranger: true})
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s %s: %d %.90q", c.method, c.path, w.Code, w.Body)
		}
		if w.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s %s let a stranger in", c.method, c.path)
		}
	}
	// Every route there is, but the ones that say how to get in.
	for p := range notForAssistant {
		m, path, _ := strings.Cut(p, " ")
		path = strings.NewReplacer("{id}", "1", "{key}", "1", "{what}", "1").Replace(path)
		if w := do(h, call{method: m, path: path, body: "{}", marker: true, stranger: true}); w.Code != 403 && !strings.HasPrefix(path, "/api/door") {
			t.Errorf("%s answered a stranger with %d", p, w.Code)
		}
	}
	// A copy that was given no key to compare with lets nobody in.
	srv.Door = nil
	if w := do(srv.Handler(), call{path: "/api/state"}); w.Code != 403 {
		t.Errorf("without a key: %d", w.Code)
	}
}

func cookieOf(w *httptest.ResponseRecorder) *http.Cookie {
	if cs := w.Result().Cookies(); len(cs) == 1 {
		return cs[0]
	}
	return nil
}

func with(h http.Handler, path string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	r.Host = "127.0.0.1:47700"
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestJobHuntsOwnWindowComesInOnItsLink(t *testing.T) {
	srv, h := newServer(t)
	link := strings.TrimPrefix(srv.Door.Link("http://127.0.0.1:47700/", ""), "http://127.0.0.1:47700")
	w := with(h, link, nil)
	c := cookieOf(w)
	if w.Code != 303 || w.Header().Get("Location") != "/" || c == nil || !c.HttpOnly {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	if got := with(h, "/api/state", c).Code; got != 200 {
		t.Errorf("with the cookie: %d", got)
	}
	if cookieOf(with(h, link, nil)) != nil {
		t.Error("the link worked twice")
	}
	// The cookie does not help a page of another site.
	r := httptest.NewRequest("GET", "/api/state", nil)
	r.Host = "127.0.0.1:47700"
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.AddCookie(c)
	out := httptest.NewRecorder()
	if h.ServeHTTP(out, r); out.Code != 403 {
		t.Errorf("another site with the cookie: %d", out.Code)
	}
}

func TestABrowserIsLetInOnlyByThePerson(t *testing.T) {
	srv, h := newServer(t)
	now := time.Now()
	srv.E.Now = func() time.Time { return now }
	shown := 0
	srv.Show = func(string) { shown++ }
	knock := func() (id, code string, status int) {
		w := do(h, call{method: "POST", path: "/api/door", body: "{}", marker: true, stranger: true})
		var out map[string]string
		json.Unmarshal(w.Body.Bytes(), &out)
		return out["id"], out["code"], w.Code
	}
	state := func(id string) *httptest.ResponseRecorder { return with(h, "/api/door?id="+id, nil) }
	answer := func(code string, yes bool) int {
		b, _ := json.Marshal(map[string]any{"code": code, "yes": yes})
		return do(h, call{method: "POST", path: "/api/door/answer", body: string(b), marker: true}).Code
	}
	id, code, st := knock()
	if st != 200 || len(code) != 4 || len(id) != 32 || shown != 1 {
		t.Fatalf("%q %q %d, shown %d", id, code, st, shown)
	}
	if got := do(h, call{path: "/api/state"}).Body.String(); !strings.Contains(got, `"door_ask":"`+code+`"`) {
		t.Error("the window isn't told")
	}
	if w := state(id); !strings.Contains(w.Body.String(), "waiting") || cookieOf(w) != nil {
		t.Errorf("before an answer: %s", w.Body)
	}
	if _, _, st := knock(); st != 429 {
		t.Errorf("asked twice at once: %d", st)
	}
	if answer("x"+code, true) == 200 {
		t.Error("another number was taken")
	}
	if got := answer(code, true); got != 200 {
		t.Fatal(got)
	}
	if w := state("somebody-else"); cookieOf(w) != nil {
		t.Error("another browser was let in on this yes")
	}
	c := cookieOf(state(id))
	if c == nil || with(h, "/api/state", c).Code != 200 {
		t.Fatal("the browser wasn't let in")
	}
	if cookieOf(state(id)) != nil {
		t.Error("let in twice on one yes")
	}

	// Shut out again: the browser's cookie is worth nothing, the window's new one is.
	w := with(h, strings.TrimPrefix(srv.Door.Link("http://127.0.0.1:47700/", ""), "http://127.0.0.1:47700"), nil)
	own := cookieOf(w)
	r := httptest.NewRequest("POST", "/api/door/renew", strings.NewReader("{}"))
	r.Host = "127.0.0.1:47700"
	r.Header.Set("X-JobHunt", "1")
	r.AddCookie(own)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, r)
	if out.Code != 200 || with(h, "/api/state", c).Code != 403 || with(h, "/api/state", own).Code != 403 || with(h, "/api/state", cookieOf(out)).Code != 200 {
		t.Errorf("after shutting browsers out: %d", out.Code)
	}
	srv.Door = door.With("the-person")

	// A no holds for a while; a question nobody answers goes away.
	now = now.Add(time.Minute)
	id, code, _ = knock()
	answer(code, false)
	if w := state(id); !strings.Contains(w.Body.String(), `"no"`) || cookieOf(w) != nil {
		t.Errorf("after a no: %s", w.Body)
	}
	now = now.Add(5 * time.Minute)
	if _, _, st := knock(); st != 429 {
		t.Errorf("asked again after a no: %d", st)
	}
	now = now.Add(20 * time.Minute)
	id, code, st = knock()
	now = now.Add(6 * time.Minute)
	if st != 200 || answer(code, true) == 200 || !strings.Contains(state(id).Body.String(), "gone") {
		t.Error("a question from six minutes ago was still open")
	}
}
