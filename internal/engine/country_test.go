package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

func person(city, country string) store.Profile { return store.Profile{City: city, Country: country} }

func TestTheCountryIsFoundHoweverItIsWritten(t *testing.T) {
	for _, c := range [][3]string{
		{"Toronto", "Canada", "CA"}, {"Toronto, ON", "", "CA"}, {"Toronto", "", "CA"}, {"London", "", "GB"}, {"London", "Canada", "CA"}, {"Kuwait City", "Kuwait", "KW"},
		{"Dublin", "Republic of Ireland", "IE"}, {"New York", "U.S.A.", "US"}, {"Austin, Texas", "", "US"}, {"Paris, France", "", "FR"}, {"Ottawa", "Can.", "CA"}, {"Somewhere", "", ""},
	} {
		if got := searchCountry(person(c[0], c[1])); got != c[2] {
			t.Errorf("%s, %s: %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestEachCountryGetsItsOwnPlaces(t *testing.T) {
	has := func(list []string, id string) bool {
		return strings.Contains(" "+strings.Join(list, " ")+" ", " "+id+" ")
	}
	for _, c := range []struct {
		city, country string
		jobbank       bool
	}{{"Toronto", "Canada", true}, {"", "", true}, {"London", "United Kingdom", false}, {"London", "", false}, {"Kuwait City", "Kuwait", false}} {
		f := finders(person(c.city, c.country))
		if has(f, "jobbank") != c.jobbank || has(f, "eluta") != c.jobbank || !has(f, "linkedin") || !has(f, "freehire") {
			t.Errorf("%s, %s: %v", c.city, c.country, f)
		}
	}
	e, _ := newEngine(t)
	suggested := func(city, country string) map[string]bool {
		p := e.S.Profile()
		p.City, p.Country = city, country
		e.S.SaveProfile(p)
		out := map[string]bool{}
		for _, s := range e.Places().Suggested {
			out[s.ID] = true
		}
		return out
	}
	kw := suggested("Kuwait City", "Kuwait")
	if !kw["gulftalent-kw"] || kw["gulftalent-ae"] || kw["randstad"] || kw["jobgether"] || !kw["dice"] {
		t.Errorf("Kuwait is offered %v", kw)
	}
	gb := suggested("Leeds", "UK")
	if !gb["reed"] || !gb["michaelpage-uk"] || gb["michaelpage"] || gb["irishjobs"] {
		t.Errorf("Britain is offered %v", gb)
	}
	if ca := suggested("Toronto", "Canada"); !ca["michaelpage"] || !ca["jobgether"] || ca["reed"] {
		t.Errorf("Canada is offered %v", ca)
	}
}

func TestACityOfTheSameNameElsewhereIsNotTheirs(t *testing.T) {
	for _, c := range []struct {
		city, country, location, how string
		want                         bool
	}{
		{"Dublin", "Ireland", "Dublin, County Dublin, Ireland", "", true}, {"Dublin", "Ireland", "Dublin, Ohio, United States", "", false}, {"Dublin", "Ireland", "Sandyford", "", true},
		{"London", "United Kingdom", "Croydon", "", true}, {"London", "United Kingdom", "London, Ontario, Canada", "", false},
		{"London", "Canada", "London, Ontario, Canada", "", true}, {"London", "Canada", "London, England, United Kingdom", "", false}, {"London", "Canada", "Canary Wharf", "", false},
		{"Sydney", "Australia", "Sydney, New South Wales", "", true}, {"Albuquerque", "United States", "Albuquerque, New Mexico", "", true},
		{"Kuwait City", "Kuwait", "Kuwait City, Al Asimah, Kuwait", "", true}, {"Kuwait City", "Kuwait", "Kuwait", "", true}, {"Kuwait City", "Kuwait", "Remote, Kuwait", "remote", true}, {"Kuwait City", "Kuwait", "Remote, Germany", "remote", false},
		{"Mexico City", "Mexico", "Mexico City, Mexico", "", true}, {"Singapore", "Singapore", "Singapore", "", true}, {"Toronto", "Canada", "Toronto, Ontario, Canada", "", true},
	} {
		if got := placeOK(person(c.city, c.country), c.location, c.how); got != c.want {
			t.Errorf("someone in %s, %s is shown %q: %v, want %v", c.city, c.country, c.location, got, c.want)
		}
	}
}

func TestASearchThatReachesAbroadIsTold(t *testing.T) {
	p := person("Dublin", "Ireland")
	for loc, want := range map[string]bool{"Dublin, Ohio, United States": true, "Dublin": false, "Naas, County Kildare": false, "Berlin, Germany": true, "Dublin, Ireland; Berlin, Germany": false, "Berlin, Germany; Paris, France": true, "": false} {
		if got := otherMarket(p, loc, ""); got != want {
			t.Errorf("%q: %v", loc, got)
		}
	}
	if otherMarket(p, "Berlin, Germany", "remote") {
		t.Error("where a remote role's employer sits doesn't matter")
	}
	if us := person("Lebanon", "United States"); otherMarket(us, "Lebanon, PA", "") || !placeOK(us, "Lebanon, PA", "") {
		t.Error("a town that shares its name with a country")
	}
}

func TestTheTownsAroundAnUnknownCityAreAskedOnce(t *testing.T) {
	e, _ := newEngine(t)
	stand, n, fail := brain.StandIn(), 0, true
	e.Sample = llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		if req.Task == "area" {
			if n++; fail {
				return llm.Response{}, context.DeadlineExceeded
			}
			if strings.Contains(req.Prompt, "\n\n") || !strings.Contains(req.Prompt, "City: Testville") {
				t.Errorf("asked %q", req.Prompt)
			}
		}
		return stand.Do(ctx, req)
	})
	p := e.S.Profile()
	p.City, p.Country = "Testville", "Kuwait"
	e.S.SaveProfile(p)
	ctx := context.Background()
	e.learnArea(ctx)
	e.learnArea(ctx)
	if n != 1 {
		t.Fatalf("after a failure it was asked %d times the same day", n)
	}
	now := e.Now()
	e.Now = func() time.Time { return now.Add(25 * time.Hour) }
	fail = false
	e.learnArea(ctx)
	e.learnArea(ctx)
	if n != 2 {
		t.Fatalf("asked %d times", n)
	}
	p = e.S.Profile()
	m, known := metroOf(p)
	if !known || m.Miles != 18 || strings.Join(m.Towns, ",") != "testville,little test,~springfield" {
		t.Fatalf("%v %+v", known, m)
	}
	for loc, want := range map[string]bool{"Little Test": true, "Springfield": false, "Springfield, Testshire": true, "Springfield, Illinois, United States": false, "Elsewhere": false} {
		if placeOK(p, loc, "") != want {
			t.Errorf("%s: %v", loc, !want)
		}
	}
	if got := searchedPlaces(p); got[0].Miles != 18 {
		t.Errorf("LinkedIn looks %d miles around", got[0].Miles)
	}
	// Another city: what was said about the last one no longer counts, and a
	// city there is a list for is never asked about.
	p.City, p.Country = "Toronto", "Canada"
	e.S.SaveProfile(p)
	e.learnArea(ctx)
	if m, _ := metroOf(e.S.Profile()); n != 2 || m.Miles != 35 {
		t.Errorf("asked %d times, %+v", n, m)
	}
}

func TestPayIsReadInOtherCurrencies(t *testing.T) {
	for in, want := range map[string]int{"KWD 1,200 - 1,500 per month": 18000, "KWD 350 per month": 4200, "USD 300 per month": 3600, "INR 80,000 per month": 960000, "₹12,00,000": 0, "JPY 8,000,000 per year": 8000000, "£45k": 45000, "$45 per hour": 93600, "AED 25,000 per month": 300000} {
		if got := PayPerYear(in); want > 0 && got != want {
			t.Errorf("%q a year is %d, want %d", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"Salary: KWD 1,200 - 1,500 per month plus benefits.": "KWD 1,200 - 1,500 per month", "Compensation: JPY 8,000,000 - 10,000,000 per year": "JPY 8,000,000 - 10,000,000 per year",
		"The salary range is SEK 45,000 to 55,000 per month.": "SEK 45,000 to 55,000 per month", "We raised USD 40,000,000 last year.": "", "Salary: $95,000 - $110,000 per year": "$95,000 - $110,000 per year",
	} {
		if got := PayFromText(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"KWD 1,200": "KWD", "1,200 KD a month": "KWD", "SEK 45,000": "SEK", "$45,000": "", "C$45,000": "CAD", "HK$45,000": "HKD", "£45k": "GBP"} {
		if got := payCurrency(in); got != want {
			t.Errorf("%q is in %q, want %q", in, got, want)
		}
	}
	// Pay in another currency is never held against the floor.
	p := person("Kuwait City", "Kuwait")
	p.PayFloor = 20000
	if payBelow(p, "USD 15,000 per year") || !payBelow(p, "KWD 1,000 per month") {
		t.Error("the floor in Kuwaiti dinars")
	}
}
