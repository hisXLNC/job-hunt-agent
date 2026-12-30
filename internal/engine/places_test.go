package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

// elsewhere stands in for Job Bank, FreeHire, Eluta, Himalayas, We Work
// Remotely and a recruiter's site.
type elsewhere struct {
	mu         sync.Mutex
	hits       map[string]int
	siteStatus int
}

func (w *elsewhere) count(k string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hits[k]
}

func otherPlaces(t *testing.T, e *Engine) *elsewhere {
	t.Helper()
	w := &elsewhere{hits: map[string]int{}, siteStatus: 200}
	long := strings.Repeat("Own the indirect tax engine on SAP S/4HANA with Vertex and e-invoicing. ", 8)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		switch {
		case r.URL.Path == "/jobsearch/jobsearch":
			w.hits["jobbank"]++
			if r.URL.Query().Get("fprov") != "ON" {
				t.Errorf("Job Bank was not asked for Ontario: %s", r.URL.RawQuery)
			}
			rw.Write([]byte(`<span class="found" id="results-count">2</span>
<article id="article-44640615"><a href="/jobsearch/jobposting/44640615?source=searchresults" class="resultJobItem"><h3 class="title"><span class="noctitle"> tax technology manager </span></h3>
 <ul class="list-unstyled"><li class="date">November 20, 2026</li><li class="business">Maple Accounting Ltd.</li><li class="location"><span class="wb-inv">Location</span> Toronto (ON)</li></ul></a></article>
<article id="article-44650001"><a href="/jobsearch/jobposting/44650001?source=searchresults" class="resultJobItem"><h3 class="title"><span class="noctitle">line cook</span></h3>
 <ul class="list-unstyled"><li class="date">November 20, 2026</li><li class="business">Corner Diner</li><li class="location"><span class="wb-inv">Location</span> Toronto (ON)</li></ul></a></article>`))
		case strings.HasPrefix(r.URL.Path, "/jobsearch/jobposting/"):
			rw.Write([]byte(`<div typeof="JobPosting"><h1 property="title">tax technology manager</h1><div class="job-posting-detail-requirements"><h3>Responsibilities</h3><p>` + long + `</p></div></div>`))
		case r.URL.Path == "/api/v1/agent/jobs/search":
			w.hits["freehire"]++
			if r.URL.Query().Get("countries") != "CA" {
				t.Errorf("FreeHire was not asked for Canada: %s", r.URL.RawQuery)
			}
			json.NewEncoder(rw).Encode(map[string]any{"data": []map[string]any{{"title": "Senior Tax Technology Manager", "company": "Polar Freight", "url": "https://polar.example/jobs/1?utm_source=x",
				"public_slug": "polar-1", "location": "Toronto, ON, Canada", "description": long, "posted_at": time.Now().Add(-3 * time.Hour).Format(time.RFC3339)}}})
		case r.URL.Path == "/search":
			w.hits["eluta"]++
			w.hits["eluta "+r.URL.Query().Get("l")]++
			rw.Write([]byte(`<div id="organic-jobs"><div data-url="spl/tax-technology-manager-57e58f97eebef021?imo=12" class="organic-job odd"><h2 class="title"><a class="lk-job-title" href="#!" title="x">Tax Technology Manager</a></h2>
<a class="employer lk-employer" href="#!">Birch Bank</a><span class="location"><span>Toronto ON</span></span><span class="description">...short</span><a class="lk lastseen" href="#!">2 hours ago</a></div>
<div data-url="spl/line-cook-11?imo=12" class="organic-job even"><h2 class="title"><a class="lk-job-title" href="#!">Line Cook</a></h2><a class="employer lk-employer" href="#!">Corner Diner</a><span class="location"><span>Toronto ON</span></span><a class="lk lastseen" href="#!">1 hour ago</a></div></div>`))
		case strings.HasPrefix(r.URL.Path, "/spl/"):
			rw.Write([]byte(`<div class="description" itemprop="description"><p>` + long + `</p></div>`))
		case r.URL.Path == "/jobs/api/search":
			w.hits["himalayas"]++
			if r.URL.Query().Get("country") != "CA" {
				t.Errorf("Himalayas was not asked for Canada: %s", r.URL.RawQuery)
			}
			json.NewEncoder(rw).Encode(map[string]any{"jobs": []map[string]any{{"title": "Tax Technology Lead", "companyName": "Fjord Freight", "locationRestrictions": []string{"Canada"},
				"description": "<p>" + long + "</p>", "pubDate": fmt.Sprint(time.Now().Add(-2 * time.Hour).Unix()), "guid": "https://himalayas.app/companies/fjord/jobs/tax-technology-lead", "minSalary": "120000", "maxSalary": "140000", "currency": "CAD", "salaryPeriod": "annual"}}})
		case r.URL.Path == "/remote-jobs.rss":
			w.hits["wwr"]++
			at := time.Now().Add(-time.Hour).Format(time.RFC1123Z)
			rw.Write([]byte(`<rss><channel>
<item><title>Ice Works: Senior Tax Technology Manager</title><region>Anywhere in the World</region><description>&lt;p&gt;` + long + `&lt;/p&gt;</description><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/ice-works-senior-tax-technology-manager</guid></item>
<item><title>Tide Co: Tax Technology Manager</title><region>USA Only</region><description>x</description><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/tide-co-tax-technology-manager</guid></item>
<item><title>Ice Works: Line Cook</title><region>Anywhere in the World</region><description>x</description><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/ice-works-line-cook</guid></item>
</channel></rss>`))
		case r.URL.Path == "/jobs":
			w.hits["site"]++
			if w.siteStatus != 200 {
				rw.WriteHeader(w.siteStatus)
				return
			}
			if r.URL.Query().Get("q") == "" {
				t.Errorf("the site was not asked for a title: %s", r.URL.RawQuery)
			}
			rw.Write([]byte(`<html><head><script type="application/ld+json">{"@type":"JobPosting","title":"Tax Technology Manager (contract)","url":"/jobs/770011-tax-technology-manager",
				"identifier":{"@type":"PropertyValue","value":"770011"},"jobLocation":{"@type":"Place","address":{"addressLocality":"Toronto","addressRegion":"ON"}},"description":"` + long + `"}</script></head><body></body></html>`))
		case r.URL.Path == "/careers":
			w.hits["careers"]++
			rw.Write([]byte(`<html><body><ul><li><a href="/careers/jobs/55012-tax-technology-manager">Tax Technology Manager</a></li><li><a href="/careers/jobs/55013-payroll-clerk">Payroll Clerk</a></li></ul></body></html>`))
		default:
			rw.Write([]byte(`<html><body><main><div class="job-description"><p>` + long + `</p></div></main></body></html>`))
		}
	}))
	t.Cleanup(srv.Close)
	for _, k := range []string{"jobbank", "freehire", "eluta", "himalayas", "wwr", "page"} {
		e.Src.Base[k] = srv.URL
	}
	return w
}

func TestOtherPlacesAreSearched(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	w := otherPlaces(t, e)
	ctx := context.Background()

	e.S.Set(placesKey, placeSet{}) // as on a real start: everything on
	view := e.Places()
	var names []string
	for _, p := range view.Places {
		names = append(names, p.ID)
		if !p.On {
			t.Errorf("%s should start switched on", p.ID)
		}
	}
	if strings.Join(names, ",") != "linkedin,jobbank,eluta,freehire,himalayas,wwr" || len(view.Suggested) == 0 {
		t.Fatalf("places = %v, suggested %d", names, len(view.Suggested))
	}

	// A site added by its address is tried at once.
	if _, _, _, err := e.AddSite(ctx, "", "", "http://127.0.0.1:9/jobs?q={title}"); err == nil {
		t.Fatal("an address on this computer was accepted")
	}
	place, found, note, err := e.AddSite(ctx, "", "Northstar Recruiting", "recruiter.example/jobs?q={title}")
	if err != nil || found != 1 || note != "" || !place.Mine {
		t.Fatalf("AddSite: %+v found=%d note=%q err=%v", place, found, note, err)
	}
	if _, _, _, err := e.AddSite(ctx, "", "Northstar Recruiting", "recruiter.example/jobs?q={title}"); err == nil {
		t.Fatal("the same site was added twice")
	}

	// The person said no to a job LinkedIn showed; a remote board's copy of
	// it must not reopen it.
	fjord, _, _ := e.S.UpsertCompany(store.Company{Name: "Fjord Freight", State: "suggested", Source: "posting"})
	saidNo, err := e.S.AddRole(store.Role{CompanyID: fjord.ID, Key: "linkedin:900", Source: "linkedin", Title: "Tax Technology Lead", Location: "Toronto, ON", Closed: "no", Applicants: -1})
	if err != nil {
		t.Fatal(err)
	}

	if err := e.Search(ctx, "full"); err != nil {
		t.Fatal(err)
	}
	if _, _, seen := e.S.SeenRole("himalayas:fjord/jobs/tax-technology-lead"); seen {
		t.Error("the remote copy of a job the person said no to was taken as a new role")
	}
	if r, _ := e.S.Role(saidNo); r.Closed != "no" {
		t.Errorf("the role said no to was reopened: %+v", r)
	}
	for key, company := range map[string]string{"jobbank:44640615": "Maple Accounting Ltd.", "freehire:polar-1": "Polar Freight"} {
		id, closed, ok := e.S.SeenRole(key)
		if !ok || closed != "" {
			t.Errorf("%s was not kept (ok=%v closed=%q)", key, ok, closed)
			continue
		}
		if r, _ := e.S.Role(id); r.Company != company || r.Fit < 0 || !strings.Contains(r.Description, "indirect tax engine") {
			t.Errorf("%s: %+v", key, r)
		}
	}
	// A posting with no employer named belongs to the recruiter whose site showed it.
	roles, _, _ := e.S.Roles(store.RoleFilter{Closed: []string{"*"}, Limit: 100})
	var fromSite *store.Role
	for i := range roles {
		if roles[i].Company == "Northstar Recruiting" {
			fromSite = &roles[i]
		}
	}
	if fromSite == nil || fromSite.Closed != "" || !strings.HasPrefix(fromSite.URL, "https://recruiter.example/jobs/770011") {
		t.Fatalf("the recruiter's posting: %+v", fromSite)
	}
	if _, closed, ok := e.S.SeenRole("jobbank:44650001"); !ok || closed != "screened" {
		t.Fatalf("a loose match from Job Bank was not set aside by the title rules: ok=%v closed=%q", ok, closed)
	}
	// Eluta, Himalayas and We Work Remotely: each role under its real
	// employer; a remote role limited to another country is left out.
	for key, company := range map[string]string{"eluta:": "Birch Bank", "wwr:ice-works-senior-tax-technology-manager": "Ice Works"} {
		found := false
		for _, r := range roles {
			if strings.HasPrefix(r.Key, key) && r.Company == company && r.Closed == "" {
				found = true
			}
		}
		if !found {
			t.Errorf("no open role from %s at %s", key, company)
		}
	}
	for _, r := range roles {
		if r.Company == "Tide Co" {
			t.Errorf("a role only for the USA was taken for a person in Canada: %+v", r)
		}
		if r.Title == "Line Cook" && r.Closed == "" {
			t.Errorf("a loose match was not set aside: %+v", r)
		}
	}
	// Eluta: Toronto, and the GTA's edges for the top titles.
	if w.count("eluta Toronto ON") == 0 || w.count("eluta Oshawa ON") == 0 || w.count("eluta Burlington ON") == 0 {
		t.Errorf("Eluta asked: Toronto %d, Oshawa %d, Burlington %d", w.count("eluta Toronto ON"), w.count("eluta Oshawa ON"), w.count("eluta Burlington ON"))
	}
	view = e.Places()
	for _, p := range view.Places {
		if (p.ID == "jobbank" || p.ID == "freehire" || p.ID == "eluta" || p.ID == "himalayas" || p.ID == "wwr" || p.Mine) && (p.Seen == 0 || p.Note != "") {
			t.Errorf("%s: seen %d, note %q", p.ID, p.Seen, p.Note)
		}
	}

	// A quick check leaves the slower places alone.
	jb, fh, site := w.count("jobbank"), w.count("freehire"), w.count("site")
	e.Search(ctx, "fast")
	if w.count("jobbank") != jb || w.count("freehire") != fh || w.count("site") != site {
		t.Fatal("a quick check asked the slow places")
	}

	// Switched off means not asked.
	if err := e.SetPlaceOn("freehire", false); err != nil {
		t.Fatal(err)
	}
	// A site that says slow down is left alone until later, and says so.
	w.mu.Lock()
	w.siteStatus = 429
	w.mu.Unlock()
	e.Search(ctx, "full")
	if w.count("freehire") != fh {
		t.Fatal("FreeHire was asked while switched off")
	}
	afterBlock := w.count("site")
	if afterBlock != site+1 {
		t.Fatalf("the site was asked %d more times after it said slow down", afterBlock-site)
	}
	var resting Place
	for _, p := range e.Places().Places {
		if p.Mine {
			resting = p
		}
	}
	if !strings.Contains(resting.Note, "slow down") || resting.RestUntil <= e.Now().Unix() || !resting.RestAsked {
		t.Fatalf("the rest is not shown: %+v", resting)
	}
	e.Search(ctx, "full")
	if w.count("site") != afterBlock {
		t.Fatal("a resting site was asked again")
	}
	// Switching it on again is asking to try again.
	e.SetPlaceOn(resting.ID, true)
	w.mu.Lock()
	w.siteStatus = 200
	w.mu.Unlock()
	e.Search(ctx, "full")
	if w.count("site") == afterBlock {
		t.Fatal("the site was not tried again")
	}
	if err := e.RemoveSite(resting.ID); err != nil || len(e.Places().Places) != 6 {
		t.Fatalf("remove: %v", err)
	}
	if e.SetPlaceOn("nowhere", true) == nil || e.RemoveSite("nowhere") == nil {
		t.Fatal("an unknown place was accepted")
	}

	// An employer on no job system: its own careers page is read as it stands.
	co, _, _ := e.S.UpsertCompany(store.Company{Name: "Harbour Works", State: "following"})
	if err := e.SetBoardFromURL(co.ID, "https://harbour.example/careers"); err != nil {
		t.Fatal(err)
	}
	if co, _ = e.S.Company(co.ID); co.BoardKind != "page" || co.BoardToken != "https://harbour.example/careers" {
		t.Fatalf("board = %+v", co)
	}
	if err := e.SetBoardFromURL(co.ID, "https://harbour.example/nothing-here"); err == nil {
		t.Fatal("a page with no postings was accepted as a job board")
	}
	e.Search(ctx, "full")
	if _, closed, ok := e.S.SeenRole("page:harbour.example:55012"); !ok || closed != "" {
		t.Fatalf("the careers page's matching role: ok=%v closed=%q", ok, closed)
	}
	if _, closed, ok := e.S.SeenRole("page:harbour.example:55013"); !ok || closed != "screened" {
		t.Fatalf("the careers page's other role: ok=%v closed=%q", ok, closed)
	}
}

func TestRestFollowsRetryAfter(t *testing.T) {
	if d, _ := restFor(&sources.HTTPError{Status: 429, Wait: 43199 * time.Second}, false); d != 12*time.Hour {
		t.Errorf("rest %v, want the 12 hours the site asked for", d)
	}
	if d, _ := restFor(&sources.HTTPError{Status: 429}, false); d != 3*time.Hour {
		t.Errorf("rest %v, want 3 hours when the site says nothing", d)
	}
}

// With many titles, Eluta still asks each plain title, and the GTA's edges,
// within a few searches.
func TestElutaAsksWithManyTitles(t *testing.T) {
	var titles []string
	for _, lvl := range []string{"", "Senior ", "Lead ", "Principal "} {
		for _, t := range []string{"Product Manager", "Program Manager", "Tax Technology Manager", "Product Owner", "Delivery Manager", "Transformation Manager", "Business Analyst", "Project Manager", "Digital Product Lead", "Tax Systems Manager", "Regulatory Product Manager", "Platform Owner", "Product Director", "Head of Product", "Programme Director", "Tax Transformation Lead", "Delivery Lead"} {
			titles = append(titles, lvl+t)
		}
	}
	p := store.Profile{City: "Toronto", Country: "Canada"}
	all := elutaAsks(p, titles, where{Town: "Toronto", Loc: "Toronto, Canada", Province: "ON"})
	if len(titles) < 60 || len(all) > 10 {
		t.Fatalf("%d titles gave %d asks", len(titles), len(all))
	}
	towns := map[string]int{}
	for _, a := range all[:6] { // the first two searches, at four a search, and then some
		towns[a.at.Town]++
	}
	if towns["Toronto"] == 0 || towns["Oshawa"] == 0 || towns["Burlington"] == 0 {
		t.Errorf("first asks: %+v", all[:6])
	}
}
