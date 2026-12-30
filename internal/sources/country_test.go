package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"jobhunt/internal/place"
)

// An employer's site is looked for among the addresses of the country the
// person works in, beside the ones used everywhere.
func TestAnEmployersOwnSiteInTheirCountry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("query") {
		case "tesco":
			w.Write([]byte(`[{"name":"Tesco","domain":"tesco.pl"},{"name":"Tesco","domain":"tesco.co.uk"}]`))
		case "zain":
			w.Write([]byte(`[{"name":"Zain","domain":"zain.com.kw"}]`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()
	home := "GB"
	c := &Client{Base: map[string]string{"suggest": srv.URL}, Country: func() string { return home }}
	for _, x := range [][3]string{{"GB", "Tesco UK", "tesco.co.uk"}, {"PL", "Tesco", "tesco.pl"}, {"CA", "Tesco", ""}, {"KW", "Zain Kuwait", "zain.com.kw"}, {"", "Zain", ""}} {
		home = x[0]
		if got, _ := c.FindDomain(context.Background(), x[1]); got != x[2] {
			t.Errorf("for someone in %q, %s is at %q, want %q", x[0], x[1], got, x[2])
		}
	}
	if HomeOf("Bell", "CA") != "bell.ca" || HomeOf("Bell", "US") != "" || HomeOf("RBC", "US") != "rbc.com" || HomeOf("Bell Canada", "GB") != "bell.ca" {
		t.Error("employers known by name")
	}
}

func TestPagesAreAskedForInTheirCountrysEnglish(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Get("Accept-Language"); w.Write([]byte(`[]`)) }))
	defer srv.Close()
	c := &Client{Base: map[string]string{"suggest": srv.URL}, Country: func() string { return "IE" }}
	c.FindDomain(context.Background(), "Acme")
	if got != "en-IE,en;q=0.9" {
		t.Errorf("asked in %q", got)
	}
}

// The links are ones these sites showed on 30 December 2026.
func TestSuggestedSitesOutsideCanada(t *testing.T) {
	for id, x := range map[string][3]string{
		"michaelpage-uk": {"London", "https://www.michaelpage.co.uk/jobs/project-manager/london", "https://www.michaelpage.co.uk/job-detail/sanctions-project-manager/ref/jn-122026-7167788"},
		"michaelpage-us": {"New York", "https://www.michaelpage.com/jobs/project-manager/new-york", "https://www.michaelpage.com/job-detail/project-manager/ref/jn-122026-7163382"},
		"reed":           {"Manchester", "https://www.reed.co.uk/jobs/project-manager-jobs-in-manchester", "https://www.reed.co.uk/jobs/project-manager/54505399"},
		"irishjobs":      {"Dublin", "https://www.irishjobs.ie/jobs/project-manager/in-dublin", "https://www.irishjobs.ie/job/project-manager/aecom-job108469599"},
		"gulftalent-kw":  {"Kuwait City", "https://www.gulftalent.com/kuwait/jobs/title/project-manager", "https://www.gulftalent.com/kuwait/jobs/head-of-project-controls-622841"},
	} {
		k, ok := KnownByID(id)
		if !ok {
			t.Errorf("no %s", id)
			continue
		}
		addr := k.Address("Project Manager", x[0])
		if addr != x[1] {
			t.Errorf("%s asks %s", id, addr)
		}
		re := regexp.MustCompile("(?i)" + k.Link)
		if !re.MatchString(x[2]) || re.MatchString(strings.TrimPrefix(addr, "https://")) {
			t.Errorf("%s: %s doesn't tell a posting from the list", id, k.Link)
		}
	}
	seen := map[string]bool{}
	for _, k := range Known {
		if seen[k.ID] || k.Country != "" && place.Currency(k.Country) == "" {
			t.Errorf("%s: twice, or in no country known", k.ID)
		}
		seen[k.ID] = true
	}
}
