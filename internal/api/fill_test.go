package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func fillDo(h http.Handler, method, path, key string, body ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(strings.Join(body, "")))
	r.Host = "192.168.1.20:47701"
	if key != "" {
		r.Header.Set(fillHeader, key)
	}
	// As an add-on sends it: from another place than the phone's own pages.
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// makeFiller presses "Make my link" on a paired phone and fetches the script the way the add-on does.
func makeFiller(t *testing.T, h http.Handler, cookie string) (path, script, key string) {
	t.Helper()
	w := phoneDo(h, "POST", "/api/phone/fill", cookie, true)
	var got struct {
		Path    string `json:"path"`
		Minutes int    `json:"minutes"`
	}
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || !regexp.MustCompile(`^/fill/[0-9a-f]{32}/jobhunt\.user\.js$`).MatchString(got.Path) || got.Minutes != 15 {
		t.Fatalf("asking for the form filler: %d %s", w.Code, w.Body.String())
	}
	f := phoneDo(h, "GET", got.Path, "", false) // no cookie: the add-on fetches it by itself
	if f.Code != 200 || !strings.HasPrefix(f.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("fetching the script: %d %s", f.Code, f.Header().Get("Content-Type"))
	}
	m := regexp.MustCompile(`const KEY = '([0-9a-f]{64})'`).FindStringSubmatch(f.Body.String())
	if m == nil {
		t.Fatal("the script carries no key")
	}
	return got.Path, f.Body.String(), m[1]
}

func TestAPhonesFormFillerHasAKeyOfItsOwnAndAsksOnlyForAHello(t *testing.T) {
	s, _ := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)

	// Only a paired phone's own page can ask for one.
	if w := phoneDo(h, "POST", "/api/phone/fill", "", true); w.Code != 401 {
		t.Errorf("an unpaired phone asked for the form filler and got %d", w.Code)
	}
	if w := phoneDo(h, "POST", "/api/phone/fill", cookie, false); w.Code != 403 {
		t.Errorf("without the marker a page on another site can't send, it got %d", w.Code)
	}
	path, script, key := makeFiller(t, h, cookie)
	for _, want := range []string{"// ==UserScript==", "// @match        *://example.com/*", "// @match        *://www.example.com/*", "// @match        https://*.greenhouse.io/*",
		"// @connect      192.168.1.20\n", `"http://192.168.1.20:47701"`, "// @version      " + Version, "// @inject-into  content", "// @noframes", "X-JobHunt-Fill"} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q", want)
		}
	}
	for _, left := range []string{"__KEY__", "__BASES__", "__VERSION__", "//__"} {
		if strings.Contains(script, left) {
			t.Errorf("%q was left in the script", left)
		}
	}
	// It only ever calls Job Hunt, and never through the page's own fetch.
	if strings.Contains(script, "fetch(") || strings.Contains(script, "innerHTML") || strings.Contains(script, "eval(") {
		t.Error("the script uses something a page could turn against it")
	}

	// Only the key's hash is kept, and the computer's own pages get neither.
	raw, _ := json.Marshal(s.phoneAccess())
	if strings.Contains(string(raw), key) || s.phoneAccess().Devices[0].Fill != hashKey(key) {
		t.Errorf("the form filler's key is kept as it is: %s", raw)
	}

	hello := fillDo(h, "GET", "/api/fill/hello", key)
	var said map[string]any
	json.Unmarshal(hello.Body.Bytes(), &said)
	if hello.Code != 200 || said["version"] != Version || len(said) != 2 {
		t.Fatalf("hello: %d %s", hello.Code, hello.Body.String())
	}
	sample := fillDo(h, "GET", "/api/fill/sample", key)
	if b := sample.Body.Bytes(); sample.Code != 200 || len(b) != 1024 || b[255] != 255 || b[1023] != 255 {
		t.Fatalf("the test file: %d, %d bytes", sample.Code, sample.Body.Len())
	}
	echo := fillDo(h, "POST", "/api/fill/echo", key, strings.Repeat("x", 2014))
	if echo.Code != 200 || strings.TrimSpace(echo.Body.String()) != `{"bytes":2014}` {
		t.Fatalf("what was sent: %d %s", echo.Code, echo.Body.String())
	}
	if strings.Contains(script, "\r") {
		t.Error("the script has line endings of two kinds")
	}
	// Nothing lets a page's own script read an answer: only the add-on can.
	for _, w := range []*httptest.ResponseRecorder{hello, sample, echo, fillDo(h, "OPTIONS", "/api/fill/hello", "")} {
		for name := range w.Header() {
			if strings.HasPrefix(name, "Access-Control-") {
				t.Errorf("an answer carries %s", name)
			}
		}
	}
	if w := fillDo(h, "OPTIONS", "/api/fill/hello", ""); w.Code != 401 {
		t.Errorf("a page's script asking first got %d", w.Code)
	}

	// The key opens those three calls and nothing else.
	for _, c := range [][2]string{{"GET", "/api/fill/me"}, {"POST", "/api/fill/hello"}, {"GET", "/api/fill/echo"}, {"GET", "/api/fill/hello/x"}, {"GET", "/api/fill/"}} {
		if w := fillDo(h, c[0], c[1], key); w.Code != 403 {
			t.Errorf("the form filler asked %s %s and got %d", c[0], c[1], w.Code)
		}
	}
	for _, p := range []string{"/api/today", "/api/roles/1", "/api/phone/me", "/api/connections"} {
		if w := fillDo(h, "GET", p, key); w.Code != 401 {
			t.Errorf("the form filler's key opened %s: %d", p, w.Code)
		}
	}
	if w := phoneDo(h, "GET", "/api/today", key, false); w.Code != 401 {
		t.Errorf("the form filler's key worked as the phone's own: %d", w.Code)
	}
	for _, bad := range []string{"", strings.Repeat("a", 64), cookie} {
		if w := fillDo(h, "GET", "/api/fill/hello", bad); w.Code != 401 {
			t.Errorf("a key that isn't the form filler's (%.6s) got %d", bad, w.Code)
		}
	}

	// The link is for the add-on to fetch once, soon: not a standing address.
	if w := phoneDo(h, "GET", "/fill/"+strings.Repeat("0", 32)+"/jobhunt.user.js", "", false); w.Code != 404 {
		t.Errorf("a made-up link got %d", w.Code)
	}
	if w := phoneDo(h, "GET", strings.Replace(path, "jobhunt.user.js", "other.js", 1), "", false); w.Code != 404 {
		t.Errorf("another name under the link got %d", w.Code)
	}
	token := strings.Split(path, "/")[2]
	s.phone.mu.Lock()
	o := s.phone.offers[token]
	o.at = time.Now().Add(-fillOfferFor - time.Minute)
	s.phone.offers[token] = o
	s.phone.mu.Unlock()
	if w := phoneDo(h, "GET", path, "", false); w.Code != 404 || strings.Contains(w.Body.String(), key) {
		t.Errorf("a link that ran out got %d", w.Code)
	}
	if w := fillDo(h, "GET", "/api/fill/hello", key); w.Code != 200 {
		t.Errorf("the installed script stopped with its link: %d", w.Code)
	}

	// Making another ends the one before.
	_, _, key2 := makeFiller(t, h, cookie)
	if w := fillDo(h, "GET", "/api/fill/hello", key); w.Code != 401 {
		t.Errorf("the earlier script still got %d", w.Code)
	}
	if w := fillDo(h, "GET", "/api/fill/hello", key2); w.Code != 200 {
		t.Errorf("the new script got %d", w.Code)
	}
	// Removing the phone ends its form filler; so does shutting the door.
	p := s.phoneAccess()
	s.S.Set("phoneaccess", PhoneAccess{On: false, Devices: p.Devices})
	if w := fillDo(h, "GET", "/api/fill/hello", key2); w.Code != 403 {
		t.Errorf("with phone access off the form filler got %d", w.Code)
	}
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	if w := fillDo(h, "GET", "/api/fill/hello", key2); w.Code != 401 {
		t.Errorf("a removed phone's form filler got %d", w.Code)
	}
}

// The computer's own pages list the phones without either key's hash.
func TestTheListOfPhonesShowsNoKeys(t *testing.T) {
	s, mux := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)
	_, _, key := makeFiller(t, h, cookie)
	w := do(mux, call{method: "GET", path: "/api/phoneaccess"})
	if w.Code != 200 || strings.Contains(w.Body.String(), hashKey(key)) || strings.Contains(w.Body.String(), hashKey(cookie)) || strings.Contains(w.Body.String(), `"fill"`) {
		t.Errorf("the list of phones: %d %s", w.Code, w.Body.String())
	}
}

// The script runs on the hiring systems the side panel knows, and one plain page to try it on.
func TestTheFormFillerRunsWhereTheSidePanelDoes(t *testing.T) {
	raw, err := os.ReadFile("../../extension/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Hosts []string `json:"host_permissions"`
	}
	json.Unmarshal(raw, &m)
	known := map[string]bool{"*://example.com/*": true, "*://www.example.com/*": true}
	for _, h := range m.Hosts {
		known[h] = true
	}
	for _, site := range fillSites {
		if !known[site] {
			t.Errorf("the form filler runs on %s, which the side panel doesn't", site)
		}
	}
	if len(fillSites) < 10 {
		t.Error("the form filler runs almost nowhere")
	}
}
