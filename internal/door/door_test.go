package door

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestTheKeyIsMadeOnceAndKept(t *testing.T) {
	dir := t.TempDir()
	if Key(dir) != "" {
		t.Fatal("a key before there is one")
	}
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Open(dir)
	if len(Key(dir)) != 64 || string(d.key) != Key(dir) || string(again.key) != string(d.key) {
		t.Fatal("the key changed")
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(filepath.Join(dir, file)); st.Mode().Perm() != 0o600 {
			t.Errorf("others can read the key: %v", st.Mode())
		}
	}
	// A new one shuts out whoever came in with the old.
	w, r := httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil)
	d.LetIn(w)
	r.AddCookie(w.Result().Cookies()[0])
	was := Key(dir)
	if err := d.Renew(); err != nil || Key(dir) == was || Key(dir) != string(d.key) || d.May(r) {
		t.Errorf("a new key: %v", err)
	}
	// A damaged file is no key, and is made again.
	os.WriteFile(filepath.Join(dir, file), []byte("abc"), 0o600)
	if Key(dir) != "" {
		t.Error("a damaged file was taken for a key")
	}
	if d, err := Open(dir); err != nil || string(d.key) == "abc" || len(d.key) != 64 {
		t.Errorf("%v", err)
	}
}

func TestALinkWorksOnceForTwoMinutes(t *testing.T) {
	d, other := With("a"), With("b")
	now := time.Now()
	d.now = func() time.Time { return now }
	code := func(link string) string {
		_, c, _ := strings.Cut(link, "?k=")
		c, _, _ = strings.Cut(c, "#")
		return c
	}
	link := d.Link("http://127.0.0.1:47700/", "#/roles/5")
	if !strings.HasPrefix(link, "http://127.0.0.1:47700/open?k=") || !strings.HasSuffix(link, "#/roles/5") {
		t.Fatal(link)
	}
	if other.Take(code(link)) {
		t.Error("somebody else's link opened the door")
	}
	if !d.Take(code(link)) {
		t.Error("the link didn't open")
	}
	if d.Take(code(link)) {
		t.Error("the link opened twice")
	}
	late := code(d.Link("", ""))
	stretched := "9" + late
	now = now.Add(3 * time.Minute)
	for _, c := range []string{late, stretched, "", ".", "x.y.z"} {
		if d.Take(c) {
			t.Errorf("%q opened", c)
		}
	}
}

func TestOnlyTheKeyOrTheCookieOpens(t *testing.T) {
	d, other := With("a"), With("b")
	r := httptest.NewRequest("GET", "/", nil)
	if d.May(r) {
		t.Error("nothing shown, and let in")
	}
	d.Show(r)
	if !d.May(r) || other.May(r) {
		t.Error("the key")
	}
	w := httptest.NewRecorder()
	d.LetIn(w)
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || strings.Contains(c.Value, "a.") || c.Value == "a" {
		t.Errorf("%+v", c)
	}
	r = httptest.NewRequest("GET", "/", nil)
	r.AddCookie(c)
	if !d.May(r) || other.May(r) {
		t.Error("the cookie")
	}
	// The header is the key, not the cookie's value, and a wrong one isn't helped by a cookie.
	r.Header.Set(Header, c.Value)
	if d.May(r) {
		t.Error("a wrong key was let in")
	}
}
