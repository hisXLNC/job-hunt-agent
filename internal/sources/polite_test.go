package sources

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// A site that asks to slow down is not asked again through the hidden
// browser, and LinkedIn is never opened in it.
func TestTheHiddenBrowserDoesntGoRoundARefusal(t *testing.T) {
	status := 429
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	shown := 0
	c := &Client{Base: map[string]string{kindPage: srv.URL}, Render: func(context.Context, string) (string, error) {
		shown++
		return "<html><body>" + "words " + "</body></html>", nil
	}}
	var he *HTTPError
	if _, _, _, err := c.open(context.Background(), "https://jobs.example.com/1", false); !errors.As(err, &he) || he.Status != 429 || shown != 0 {
		t.Errorf("asked to slow down: %v, opened %d times", err, shown)
	}
	status = 403
	if _, _, _, err := c.open(context.Background(), "https://www.linkedin.com/jobs/view/1", false); err == nil || shown != 0 {
		t.Errorf("LinkedIn: %v, opened %d times", err, shown)
	}
	if _, _, _, err := c.open(context.Background(), "https://www.linkedin.com/jobs/view/1", true); err == nil || shown != 0 {
		t.Errorf("LinkedIn, browser first: %v, opened %d times", err, shown)
	}
	if _, _, rendered, err := c.open(context.Background(), "https://jobs.example.com/1", false); err != nil || !rendered || shown != 1 {
		t.Errorf("a page that wants a browser still gets one: %v, opened %d times", err, shown)
	}
}

func TestTheHiddenBrowsersFolderIsKeptSmall(t *testing.T) {
	dir := t.TempDir()
	put := func(p string, size int) string {
		f := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(f), 0o700)
		if err := os.WriteFile(f, make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	there := func(f string) bool { _, err := os.Stat(f); return err == nil }
	pages, code, cookies := put("Default/Cache/Cache_Data/f_1", 9000), put("Default/Code Cache/js/1", 9000), put("Default/Network/Cookies", 100)
	tidyProfile(dir)
	if there(pages) || there(code) || !there(cookies) {
		t.Errorf("pages kept %v, scripts kept %v, cookies kept %v", there(pages), there(code), there(cookies))
	}
	big := put("Default/blob", 0)
	if err := os.Truncate(big, profileMost+1); err != nil {
		t.Skip(err)
	}
	tidyProfile(dir)
	if there(big) || there(cookies) {
		t.Error("too big even so: it starts afresh")
	}
}
