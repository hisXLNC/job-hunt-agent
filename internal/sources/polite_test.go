package sources

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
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

// One look for an employer's logo asks the site for its home page once, also
// when it refuses; the next look asks again.
func TestOneLookOpensAHomePageOnce(t *testing.T) {
	home := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			home++
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	c := &Client{Base: map[string]string{"logo": srv.URL}}
	for look := 1; look <= 2; look++ {
		ctx := OneLook(context.Background())
		c.Logo(ctx, "acme.example", "")
		c.Logo(ctx, "acme.example", "Acme")
		c.PageLogo(ctx, "acme.example", "")
		c.PageLogo(ctx, "acme.example", "Acme")
		if home != look {
			t.Fatalf("after look %d the home page was asked for %d times", look, home)
		}
	}
}

// A site that turns the visitor away is asked once, not at every address it
// might have: not for its icon, and not for its careers pages.
func TestASiteThatRefusesIsLeftAlone(t *testing.T) {
	for _, status := range []int{403, 429} {
		var mu sync.Mutex
		var asked []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			asked = append(asked, r.URL.Path)
			mu.Unlock()
			w.WriteHeader(status)
		}))
		c := &Client{Base: map[string]string{"logo": srv.URL, kindPage: srv.URL}}
		ctx := OneLook(context.Background())
		c.Logo(ctx, "northwind.example", "")
		c.PageLogo(ctx, "northwind.example", "")
		if len(asked) != 1 {
			t.Errorf("%d: for a logo it was asked for %v", status, asked)
		}
		asked = nil
		if _, _, err := c.DetectPage(context.Background(), "https://northwind.example"); !errors.Is(err, ErrNoBoard) || len(asked) != 1 {
			t.Errorf("%d: for its openings it was asked for %v (%v)", status, asked, err)
		}
		srv.Close()
	}
}

// A page that isn't there says nothing about the others.
func TestAMissingPageIsNoRefusal(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n++; w.WriteHeader(404) }))
	defer srv.Close()
	c := &Client{Base: map[string]string{kindPage: srv.URL}}
	if c.DetectPage(context.Background(), "https://northwind.example"); n != len(careersPaths) {
		t.Errorf("asked for %d pages, want all %d", n, len(careersPaths))
	}
}

// A run on Apify is paid for: answers missed now and then don't lose it, and
// one that stops answering is given up.
func TestAPaidRunIsAskedAfterPatiently(t *testing.T) {
	for name, up := range map[string]bool{"now and then": true, "gone": false} {
		polls := 0 // the twentieth answer is the one that ends it; before it every other one is missed
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/runs"):
				w.Write([]byte(`{"data":{"id":"r1","status":"RUNNING","defaultDatasetId":"d1"}}`))
			case strings.Contains(r.URL.Path, "/actor-runs/"):
				polls++
				switch {
				case polls == 20:
					w.Write([]byte(`{"data":{"id":"r1","status":"SUCCEEDED","defaultDatasetId":"d1"}}`))
				case !up || polls%2 == 0:
					w.WriteHeader(502)
				default:
					w.Write([]byte(`{"data":{"id":"r1","status":"RUNNING","defaultDatasetId":"d1"}}`))
				}
			default:
				w.Write([]byte(`[{"id":"1"}]`))
			}
		}))
		c := &Client{Base: map[string]string{kindApify: srv.URL}}
		items, err := c.runApify(context.Background(), "made-up", "1", "a/b", nil)
		srv.Close()
		if up && (err != nil || len(items) != 1) {
			t.Errorf("%s: %v after %d answers", name, err, polls)
		}
		if !up && (err == nil || polls != len(askAgain)+1) {
			t.Errorf("%s: %v after %d answers", name, err, polls)
		}
	}
	total := time.Duration(0)
	for _, d := range askAgain {
		total += d
	}
	if total < 30*time.Second {
		t.Errorf("a short fault at Apify outlasts %s", total)
	}
}
