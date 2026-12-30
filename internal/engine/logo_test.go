package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

func TestEmployerLogoFromTheJobSource(t *testing.T) {
	e, _ := newEngine(t)
	var pic bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	img.Set(3, 3, color.RGBA{200, 10, 10, 255})
	png.Encode(&pic, img)
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dms/image/v2/abc/company-logo_100_100/0/1" {
			asked++
			w.Write(pic.Bytes())
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	e.Src.Base["logo"] = srv.URL

	c, _, err := e.S.UpsertCompany(store.Company{Name: "Zyxwv Quarterly Partners"})
	if err != nil {
		t.Fatal(err)
	}
	// Nothing known yet: no website, no logo from a source.
	if _, _, ok := e.Logo(context.Background(), c.ID); ok {
		t.Fatal("found a picture with nowhere to take it from")
	}
	// A LinkedIn posting shows the employer's logo; the "none found" from before is set aside.
	e.noteEmployerLooks(c.ID, sources.Posting{Logo: "https://media.licdn.com/dms/image/v2/abc/company-logo_100_100/0/1?e=1"})
	b, kind, ok := e.Logo(context.Background(), c.ID)
	if !ok || kind != "image/png" || !bytes.Equal(b, pic.Bytes()) || asked != 1 {
		t.Fatalf("logo from the source: ok=%v kind=%q asked=%d", ok, kind, asked)
	}
	// Kept: not asked again.
	if _, _, ok := e.Logo(context.Background(), c.ID); !ok || asked != 1 {
		t.Fatalf("the logo was not kept: asked=%d", asked)
	}
	// The source's own website for the employer is kept when it is theirs.
	e.noteEmployerLooks(c.ID, sources.Posting{Site: "zyxwvquarterly.example"})
	if got, _ := e.S.Company(c.ID); got.Site != "zyxwvquarterly.example" {
		t.Errorf("site = %q", got.Site)
	}
	e.noteEmployerLooks(c.ID, sources.Posting{Site: "someoneelse.example"})
	if got, _ := e.S.Company(c.ID); got.Site != "zyxwvquarterly.example" {
		t.Errorf("site changed to %q", got.Site)
	}
	// An address that isn't a public https picture is never kept.
	for _, bad := range []string{"http://media.licdn.com/x.png", "https://127.0.0.1/x.png", "https://localhost/x.png", "file:///c:/x.png", "https://intranet/x.png"} {
		if sources.LogoURL(bad) != "" {
			t.Errorf("kept %q", bad)
		}
	}
}

// An employer with no website on record, whose own site turns plain
// requests away: its website is found from its name and the icon comes
// from Google's copy.
func TestEmployerLogoFromItsNameWhenTheSiteRefuses(t *testing.T) {
	e, _ := newEngine(t)
	var pic bytes.Buffer
	png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 40, 40)))
	asked := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch r.URL.Path {
		case "/v1/companies/suggest":
			if r.URL.Query().Get("query") != "quillfeather" {
				w.Write([]byte(`[]`))
				return
			}
			w.Write([]byte(`[{"name":"Quillfeather Toys","domain":"quillfeathertoys.com"},{"name":"Quillfeather","domain":"quillfeather.com"}]`))
		case "/s2/favicons":
			w.Write(pic.Bytes())
		default:
			http.Error(w, "Access denied", http.StatusForbidden) // the site itself
		}
	}))
	defer srv.Close()
	e.Src.Base["logo"], e.Src.Base["suggest"] = srv.URL, srv.URL
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Quillfeather"})
	if _, kind, ok := e.Logo(context.Background(), c.ID); !ok || kind != "image/png" {
		t.Fatalf("no logo: %v %q (asked %v)", ok, kind, asked)
	}
	// The website found is kept: the name isn't asked about again.
	os.Remove(filepath.Join(e.Dir, "logos3", fmt.Sprint(c.ID)))
	e.Logo(context.Background(), c.ID)
	if asked["/v1/companies/suggest"] != 1 {
		t.Fatalf("asked about the name %d times", asked["/v1/companies/suggest"])
	}
}

// The free ways find no logo for some employers: Claude is asked about all of
// them in one small request to the cheapest model, about each once ever, and
// never while a page waits. A website that doesn't fit the name is not used.
func TestEmployerWebsitesFromClaude(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	stand := brain.StandIn()
	var reqs []llm.Request
	fail := error(nil)
	e.Sample = llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		if req.Task != "employer_sites" {
			return stand.Do(ctx, req)
		}
		reqs = append(reqs, req)
		if fail != nil {
			return llm.Response{}, fail
		}
		var sites []map[string]any
		for i, a := range req.Input.([]brain.SiteAsk) {
			if d := map[string]string{"Quietwater Holdings": "quietwater.com", "Quietly Wrong Ltd": "someoneelse.com"}[a.Name]; d != "" {
				sites = append(sites, map[string]any{"n": i + 1, "domain": d})
			}
		}
		b, _ := json.Marshal(map[string]any{"sites": sites})
		return llm.Response{Text: string(b)}, nil
	})
	var pic bytes.Buffer
	png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 40, 40)))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/companies/suggest":
			w.Write([]byte(`[]`))
		case "/s2/favicons":
			w.Write(pic.Bytes()) // asked for only once a website is known
		default:
			http.Error(w, "Access denied", http.StatusForbidden)
		}
	}))
	defer srv.Close()
	e.Src.Base["logo"], e.Src.Base["suggest"] = srv.URL, srv.URL
	add := func(name, state string, open bool) int64 {
		c, _, err := e.S.UpsertCompany(store.Company{Name: name, State: state})
		if err != nil {
			t.Fatal(err)
		}
		if open {
			if _, err := e.S.AddRole(store.Role{CompanyID: c.ID, Company: name, Title: "Analyst", Location: "Toronto, ON", Key: name, Stage: "found"}); err != nil {
				t.Fatal(err)
			}
		}
		return c.ID
	}
	bank := add("Royal Bank of Canada", "suggested", true)
	good, wrong := add("Quietwater Holdings", "suggested", true), add("Quietly Wrong Ltd", "suggested", true)
	followed, unseen := add("Zyxwv Quarterly Partners", "following", false), add("Never Looked At Partners", "suggested", false)
	for _, id := range []int64{bank, good, wrong, followed, unseen} {
		if _, _, ok := e.Logo(context.Background(), id); ok != (id == bank) {
			t.Errorf("employer %d: logo=%v by the free ways", id, ok)
		}
	}
	if len(reqs) != 0 {
		t.Fatalf("Claude was asked while a page waited: %d requests", len(reqs))
	}

	// A failed request is tried on another day; nobody is marked as asked.
	fail = errOdd
	if err := e.askForSites(context.Background()); err != nil || len(reqs) != 1 {
		t.Fatalf("%v, %d requests", err, len(reqs))
	}
	fail = nil
	if err := e.askForSites(context.Background()); err != nil || len(reqs) != 2 {
		t.Fatalf("%v, %d requests", err, len(reqs))
	}
	asks := map[string]string{}
	for _, a := range reqs[1].Input.([]brain.SiteAsk) {
		asks[a.Name] = a.Where
	}
	if len(asks) != 3 || asks["Quietwater Holdings"] != "Toronto, ON" {
		t.Errorf("asked about %v", asks)
	}
	if _, ok := asks["Zyxwv Quarterly Partners"]; !ok {
		t.Error("an employer the person follows was left out")
	}
	if reqs[1].Model != llm.CheapModel || reqs[1].Effort != "low" {
		t.Errorf("went to %s at %s effort", reqs[1].Model, reqs[1].Effort)
	}
	if _, _, ok := e.Logo(context.Background(), good); !ok {
		t.Error("the website Claude named gave no logo")
	}
	if _, _, ok := e.Logo(context.Background(), wrong); ok {
		t.Error("someone else's logo was taken")
	}
	// Once ever: also after the "none" marks are cleared by an update.
	noLogosDone.Delete(filepath.Join(e.Dir, "logos3"))
	e.S.Set(noLogosKey, false)
	for _, id := range []int64{wrong, followed} {
		e.Logo(context.Background(), id)
	}
	e.askForSites(context.Background())
	if len(reqs) != 2 {
		t.Errorf("asked again: %d requests", len(reqs))
	}
}

// A request that keeps failing ends: after three the employers in it are let go.
func TestAskingForWebsitesEnds(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	n := 0
	e.Sample = llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		n++
		return llm.Response{}, errOdd
	})
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Quietwater Holdings", State: "following"})
	os.MkdirAll(filepath.Join(e.Dir, "logos3"), 0o700)
	os.WriteFile(filepath.Join(e.Dir, "logos3", fmt.Sprint(c.ID)), nil, 0o600)
	for range 6 {
		e.askForSites(context.Background())
	}
	if n != sitesTries {
		t.Errorf("asked %d times", n)
	}
	// Nothing left to ask means nothing is due.
	e.FetchLogos = true
	e.logosFrom.Store(e.Now().Add(-time.Hour).Unix())
	if e.sitesDue(e.Now()) {
		t.Error("due with nobody left to ask about")
	}
}

// An employer whose site names an icon that isn't there, and which was
// marked "no logo" before this version: it is looked for once more, and the
// logo its own page shows is taken.
func TestAnEmployerMarkedNoLogoIsLookedForAgain(t *testing.T) {
	e, _ := newEngine(t)
	var pic bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 120, 110))
	img.Set(5, 5, color.RGBA{20, 90, 200, 255})
	png.Encode(&pic, img)
	asked := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch r.URL.Path {
		case "/v1/companies/suggest":
			w.Write([]byte(`[]`))
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><head><title>NORTHLIGHT STAFFING - people first</title><link rel="icon" href="assets/images/favicon."></head><body><img src="assets/image/Logo Final.png" class="logo_default"></body></html>`))
		case "/assets/image/Logo Final.png":
			w.Write(pic.Bytes())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	e.Src.Base["logo"], e.Src.Base["suggest"] = srv.URL, srv.URL
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Northlight Staffing"})
	// As the version before left it: "none", and "no website" for the name.
	dir := filepath.Join(e.Dir, "logos3")
	os.MkdirAll(dir, 0o700)
	file := filepath.Join(dir, fmt.Sprint(c.ID))
	os.WriteFile(file, nil, 0o600)
	e.S.Set(fmt.Sprintf("logo_domain:%d", c.ID), map[string]any{"domain": "-", "at": e.Now().Unix(), "asked": true})
	e.S.Set("logo_none_cleared_pagelogo", true)

	b, kind, ok := e.Logo(context.Background(), c.ID)
	if !ok || kind != "image/png" || !bytes.Equal(b, pic.Bytes()) {
		t.Fatalf("no logo after the update: ok=%v kind=%q (asked %v)", ok, kind, asked)
	}
	if asked["/v1/companies/suggest"] == 0 {
		t.Error("the name was not asked about again")
	}
	// Once only: a "none" made from now on stands.
	other, _, _ := e.S.UpsertCompany(store.Company{Name: "Zyxwv Quarterly Partners"})
	os.WriteFile(filepath.Join(dir, fmt.Sprint(other.ID)), nil, 0o600)
	if _, _, ok := e.Logo(context.Background(), other.ID); ok {
		t.Error("a later \"none\" was set aside")
	}
	if st, err := os.Stat(filepath.Join(dir, fmt.Sprint(other.ID))); err != nil || st.Size() != 0 {
		t.Error("a later \"none\" was removed")
	}
}
