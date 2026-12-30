package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Large employers whose name doesn't lead to their website are known by
// name, however the posting writes it, and nobody is asked.
func TestHomeOf(t *testing.T) {
	for name, want := range map[string]string{
		"Royal Bank of Canada":      "rbc.com",
		"RBC":                       "rbc.com",
		"TD Bank Group":             "td.com",
		"The Toronto-Dominion Bank": "td.com",
		"BMO Financial Group":       "bmo.com",
		"Ontario Power Generation":  "opg.com",
		"Canada Revenue Agency":     "canada.ca",
		"Ryan":                      "ryan.com",
		"Ryan, LLC":                 "ryan.com",
		"Bell Canada":               "bell.ca",
		"SickKids":                  "sickkids.ca",
		"The Hospital for Sick Children (SickKids)":           "sickkids.ca",
		"Healthcare of Ontario Pension Plan (HOOPP)":          "hoopp.com",
		"Investment Management Corporation of Ontario (IMCO)": "imcoinvest.com",
		"Fidelity Investments Canada ULC":                     "fidelity.ca",
		"S.i. Systems":                                        "sisystems.com",
		"The Co-operators":                                    "cooperators.ca",
		"Queen's University":                                  "queensu.ca",
		"Procter & Gamble":                                    "pg.com",
		// Not these: another company of a similar name.
		"Ryan Homes":              "",
		"Bell Textron":            "",
		"National Bank of Greece": "",
		"Meta Consulting":         "",
		"":                        "",
	} {
		if got := HomeOf(name, "CA"); got != want {
			t.Errorf("HomeOf(%q) = %q, want %q", name, got, want)
		}
	}
	for n, d := range homes {
		if n != strings.Join(nameKey(n), " ") {
			t.Errorf("%q (%s) is not written the way names are matched: %q", n, d, strings.Join(nameKey(n), " "))
		}
	}
}

func TestPlausibleKnowsAbbreviations(t *testing.T) {
	for _, c := range []struct {
		name, domain string
		want         bool
	}{
		{"Royal Bank of Canada", "rbc.com", true},
		{"Centre for Addiction and Mental Health", "camh.ca", true},
		{"Ontario Power Generation", "opg.com", true},
		{"Royal Bank of Canada", "sosonko.com", false},
		{"Bank of Montreal", "bm.com", false}, // two letters say too little
	} {
		if got := Plausible(c.name, c.domain, "CA"); got != c.want {
			t.Errorf("Plausible(%q, %q) = %v", c.name, c.domain, got)
		}
	}
	if !TheirSite("Google", "google.com", "CA") || TheirSite("Google", "", "CA") || TheirSite("TD", "sosonko.com", "CA") {
		t.Error("TheirSite")
	}
}

// The company lookup is asked for the name without its brackets, then for
// the abbreviation in them, which has to be the address itself.
func TestFindDomainWithBrackets(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		asked = append(asked, q)
		switch q {
		case "oqrs":
			w.Write([]byte(`[{"name":"OQRS","domain":"oqrsgames.com"},{"name":"OQRS","domain":"oqrs.ca"}]`))
		case "wxyz":
			w.Write([]byte(`[{"name":"WXYZ","domain":"wxyzradio.com"}]`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()
	c := &Client{Base: map[string]string{"suggest": srv.URL}}
	if d, err := c.FindDomain(context.Background(), "Office of Quiet Rivers (OQRS)"); d != "oqrs.ca" || err != nil {
		t.Errorf("got %q, %v", d, err)
	}
	if strings.Join(asked, "|") != "office of quiet rivers|oqrs" {
		t.Errorf("asked %q", asked)
	}
	if d, _ := c.FindDomain(context.Background(), "Western Xylophone Yard (WXYZ)"); d != "" {
		t.Errorf("a radio station's site was taken: %q", d)
	}
	asked = nil
	c.FindDomain(context.Background(), "Quiet Bank of Canada")
	if strings.Join(asked, "|") != "quiet bank of canada" {
		t.Errorf("asked %q", asked)
	}
}
