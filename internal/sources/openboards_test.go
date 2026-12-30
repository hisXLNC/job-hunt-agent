package sources

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/place"
)

func TestElutaSearchAndPosting(t *testing.T) {
	long := strings.Repeat("Own indirect tax technology across the group. ", 10)
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			if r.URL.Query().Get("q") != "Tax Manager" || r.URL.Query().Get("l") != "Toronto ON" {
				t.Errorf("asked %s", r.URL.RawQuery)
			}
			w.Write([]byte(`<div id="organic-jobs">
<div data-url="spl/tax-manager-toronto-57e58f97?imo=12" class="organic-job odd"><h2 class="title"><a class="lk-job-title" data-url="x" href="#!" title="t">Tax Manager &amp; Lead</a>
 <span class="position-salary"><span>$92,000</span> - <span>$138,000</span></span></h2>
 <a class="employer lk-employer" href="#!" onclick="x">EY</a><span class="location"><span>Toronto ON</span></span>
 <span class="description">...short <span class="highlight">bit</span>...</span><a class="lk lastseen" href="#!">3 hours ago</a></div>
<div data-url="spl/old-one-11" class="organic-job even"><h2><a class="lk-job-title" href="#!">Old Tax Manager</a></h2><a class="lk-employer" href="#!">Old Co</a><a class="lk lastseen" href="#!">20 days ago</a></div>
<div data-url="javascript:alert(1)" class="organic-job"><a class="lk-job-title">Bad</a><a class="lk-employer">X</a></div>
</div>`))
		case "/spl/tax-manager-toronto-57e58f97":
			w.Write([]byte(`<form><p>Report Job:</p></form><div class="description" itemprop="description"><p>` + long + `</p><script>ignore()</script></div>`))
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}), "eluta")
	got, err := c.Find(context.Background(), "eluta", Query{Keywords: "Tax Manager", Location: "Toronto, Ontario, Canada", Province: "on", Within: 7 * 24 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want the one recent posting with a real address, got %+v", got)
	}
	p := got[0]
	addr := "https://www.eluta.ca/spl/tax-manager-toronto-57e58f97"
	if p.Title != "Tax Manager & Lead" || p.Company != "EY" || p.Location != "Toronto ON" || p.URL != addr || p.Key != "eluta:"+shortHash(addr) ||
		p.Pay != "$92,000 - $138,000" || !p.NeedsDetail || !p.PostedAt.Equal(testNow.Add(-3*time.Hour)) {
		t.Errorf("posting: %+v", p)
	}
	// The job-alert reader gives a posting from Eluta's mail the same address.
	u, _ := url.Parse(addr + "?imo=99")
	for _, a := range alertSites {
		if a.id == "eluta" {
			if _, got := a.link(u); got != p.URL {
				t.Errorf("alert address %q, search address %q", got, p.URL)
			}
		}
	}
	if err := c.Detail(context.Background(), &p); err != nil || p.NeedsDetail || !strings.HasPrefix(p.Description, "Own indirect tax") || strings.Contains(p.Description, "Report Job") {
		t.Errorf("detail: %v %q", err, p.Description)
	}
}

func TestHimalayasSearch(t *testing.T) {
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/jobs/api/search" || r.URL.Query().Get("country") != "CA" || r.URL.Query().Get("q") != "Tax Manager" {
			t.Errorf("asked %s", r.URL)
		}
		w.Write([]byte(`{"jobs":[
		 {"title":"Tax Manager","companyName":"Fjord","locationRestrictions":["Canada","United States"],"minSalary":"120000","maxSalary":"140000","currency":"CAD","salaryPeriod":"annual",
		  "description":"<p>Lead tax.</p>","excerpt":"Lead tax","pubDate":"` + unixText(testNow.Add(-2*time.Hour).Unix()) + `","guid":"https://himalayas.app/companies/fjord/jobs/tax-manager","applicationLink":"https://himalayas.app/companies/fjord/jobs/tax-manager?utm_source=api"},
		 {"title":"Old","companyName":"Fjord","pubDate":"` + unixText(testNow.Add(-30*24*time.Hour).Unix()) + `","guid":"https://himalayas.app/companies/fjord/jobs/old"},
		 {"title":"Bad","companyName":"X","guid":"javascript:alert(1)"}]}`))
	}), "himalayas")
	got, err := c.Find(context.Background(), "himalayas", Query{Keywords: "Tax Manager", Country: "ca", Within: 72 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	p := got[0]
	if p.Key != "himalayas:fjord/jobs/tax-manager" || p.Company != "Fjord" || p.Location != "Remote, Canada, United States" || p.Workplace != "remote" ||
		p.Pay != "CAD 120,000 to 140,000 a year" || p.URL != "https://himalayas.app/companies/fjord/jobs/tax-manager" || !p.NeedsDetail {
		t.Errorf("posting: %+v", p)
	}
}

func TestWWRFeed(t *testing.T) {
	asked := 0
	at := testNow.Add(-time.Hour).Format(time.RFC1123Z)
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.Write([]byte(`<rss><channel>
<item><title>Ice Works: Senior Tax Manager</title><region>Anywhere in the World</region><description>&lt;p&gt;Lead tax.&lt;/p&gt;</description><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/ice-works-senior-tax-manager</guid></item>
<item><title>Tide: Tax Manager</title><region>USA Only</region><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/tide-tax-manager</guid></item>
<item><title>North: Tax Manager</title><region>North America Only</region><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/north-tax-manager</guid></item>
<item><title>Ice Works: Manager of Payroll</title><region>Anywhere in the World</region><pubDate>` + at + `</pubDate><guid>https://weworkremotely.com/remote-jobs/ice-works-payroll</guid></item>
</channel></rss>`))
	}), "wwr")
	q := Query{Keywords: "Tax Manager", Country: "CA", Within: 72 * time.Hour}
	got, err := c.Find(context.Background(), "wwr", q)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, p := range got {
		keys = append(keys, p.Key+"|"+p.Company+"|"+p.Location)
	}
	if strings.Join(keys, ",") != "wwr:ice-works-senior-tax-manager|Ice Works|Remote,wwr:north-tax-manager|North|Remote, North America" {
		t.Errorf("kept %v", keys)
	}
	// A second title in the same search reads the feed already fetched.
	c.Find(context.Background(), "wwr", Query{Keywords: "Payroll", Country: "CA"})
	if asked != 1 {
		t.Errorf("the feed was fetched %d times", asked)
	}
}

func TestBoardNamesEachEmployer(t *testing.T) {
	page := `<html><body>
<div><a href="/company/acme"><h2 class="x">Acme</h2></a><a href="/jobs/101-tax-manager">Tax Manager</a></div>
<div><a href="/company/birch"><h2 class="x">Birch &amp; Co</h2></a><a href="/jobs/102-tax-lead">Tax Lead</a></div>
</body></html>`
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(page)) }), "page")
	s := Site{ID: "wf", Name: "Board", URL: "https://board.example/l/{title-}", Link: `/jobs/\d+-`, Employer: `href="/company/[^"]+"[^>]*><h2[^>]*>([^<]+)</h2>`, Before: true}
	got, err := c.ReadSite(context.Background(), s, "Tax Manager", "Toronto")
	if err != nil || len(got) != 2 {
		t.Fatalf("%v %+v", err, got)
	}
	if got[0].Company != "Acme" || got[1].Company != "Birch & Co" || got[0].Location != "" {
		t.Errorf("got %+v", got)
	}
	// A board whose links say only "Show more" takes the title from beside them.
	page = `<div><h2 class="JobCard_title__a">Tax Manager</h2><span class="JobCard_company__b">Acme</span><a href="/view?id=1">Show more</a></div>`
	s = Site{ID: "t", URL: "https://board.example/jobs?k={title}&l={place}", Link: `/view\?id=`, Before: true, Title: `JobCard_title__[^"]*">([^<]+)<`, Employer: `JobCard_company__[^"]*">([^<]+)<`, Remote: false}
	got, _ = c.ReadSite(context.Background(), s, "Tax Manager", "Toronto")
	if len(got) != 1 || got[0].Title != "Tax Manager" || got[0].Company != "Acme" || got[0].Location != "Toronto" {
		t.Errorf("got %+v", got)
	}
}

func TestRegionOpenTo(t *testing.T) {
	for _, c := range []struct {
		region, country string
		want            bool
	}{
		{"Anywhere in the World", "CA", true}, {"", "CA", true}, {"USA Only", "CA", false}, {"North America Only", "CA", true},
		{"Europe Only", "DE", true}, {"UK Only", "CA", false}, {"Mars Only", "CA", true}, {"USA Only", "", true},
	} {
		if got := place.OpenTo(c.region, c.country); got != c.want {
			t.Errorf("OpenTo(%q, %q) = %v", c.region, c.country, got)
		}
	}
	if !titleHolds("Senior Tax Manager, Canada", "tax manager") || titleHolds("Manager of Payroll", "tax manager") || titleHolds("Tax", "") {
		t.Error("titleHolds")
	}
}

func unixText(n int64) string { return strconv.FormatInt(n, 10) }

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for v, want := range map[string]time.Duration{"43199": 43199 * time.Second, "": 0, "soon": 0, "999999": 0,
		"Sun, 06 Dec 2026 14:00:00 GMT": 2 * time.Hour, "Sun, 06 Dec 2026 10:00:00 GMT": 0} {
		if got := retryAfter(v, now); got != want {
			t.Errorf("retryAfter(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestElutaVerificationIsAWait(t *testing.T) {
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			http.Redirect(w, r, "/sandbox?destination=x", http.StatusFound)
			return
		}
		w.Write([]byte(`<html><head><title>User Verification | Eluta.ca</title></head><body>captcha</body></html>`))
	}), "eluta")
	_, err := c.Find(context.Background(), "eluta", Query{Keywords: "Tax Manager"})
	var he *HTTPError
	if !errors.As(err, &he) || he.Status != 429 || he.Wait != 6*time.Hour {
		t.Fatalf("want a 429 with a six-hour wait, got %v", err)
	}
}
