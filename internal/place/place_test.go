package place

import (
	"strings"
	"testing"
)

func TestCountriesAreKnownHoweverWritten(t *testing.T) {
	for in, want := range map[string]string{"Canada": "CA", " canada ": "CA", "ca": "CA", "U.S.A.": "US", "United States of America": "US", "UK": "GB", "England": "GB", "gb": "GB", "Kuwait": "KW", "U.A.E.": "AE",
		"KSA": "SA", "Deutschland": "DE", "España": "ES", "Türkiye": "TR", "South Korea": "KR", "Narnia": "", "": "", "Hong Kong": "HK"} {
		if got := Code(in); got != want {
			t.Errorf("Code(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"Remote (Ireland)": "IE", "Dubai, United Arab Emirates": "AE", "Romania": "RO", "Canada or Germany": "", "somewhere": "",
		"Sydney, New South Wales": "", "Albuquerque, New Mexico, USA": "US", "Latin America": ""} {
		if got := CodeIn(in); got != want {
			t.Errorf("CodeIn(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEveryCountryIsComplete(t *testing.T) {
	codes, names := map[string]bool{}, map[string]bool{}
	for _, c := range countries {
		if len(c.code) != 2 || len(c.money) != 3 || c.names == "" || c.world == "" || codes[c.code] {
			t.Errorf("%+v", c)
		}
		codes[c.code] = true
		for _, w := range c.world {
			if worlds[w] == nil {
				t.Errorf("%s is in %q, which isn't a part of the world here", c.code, w)
			}
		}
		for _, n := range c.list() {
			if names[Words(n)] {
				t.Errorf("%q is two countries", n)
			}
			names[Words(n)] = true
		}
	}
	known := " " + strings.Join(Currencies(), " ") + " "
	for m := range worth {
		if !strings.Contains(known, " "+m+" ") {
			t.Errorf("no country uses %s", m)
		}
	}
}

func TestWhatACountryDecides(t *testing.T) {
	if Ending("GB") != ".uk" || Ending("kw") != ".kw" || Ending("") != "" || Ending("XX") != "" {
		t.Error("endings")
	}
	if English("us") != "en-US" || English("KW") != "en-GB" || English("") != "en-CA" {
		t.Error("English")
	}
	if Currency("KW") != "KWD" || Currency("ie") != "EUR" || Currency("") != "" || Worth("KWD") >= 1 || Worth("USD") != 1 {
		t.Error("money")
	}
	for _, c := range []struct {
		region, code string
		want         bool
	}{
		{"USA Only", "CA", false}, {"USA Only", "US", true}, {"North America Only", "CA", true}, {"Europe Only", "GB", true}, {"EU only", "GB", false}, {"EMEA", "KW", true},
		{"Anywhere in the World", "KW", true}, {"Worldwide", "JP", true}, {"", "CA", true}, {"Romania", "OM", false}, {"GCC", "KW", true}, {"Gondor", "CA", true}, {"USA Only", "", true},
		{"APAC", "SG", true}, {"Americas", "BR", true}, {"U.S.", "CA", false}, {"Nigeria", "KE", false}, {"Latin America", "US", false}, {"Latin America", "MX", true},
	} {
		if got := OpenTo(c.region, c.code); got != c.want {
			t.Errorf("OpenTo(%q, %s) = %v", c.region, c.code, got)
		}
	}
}

func TestABranchIsTheEmployerItself(t *testing.T) {
	for in, want := range map[string]string{"deloitte uk": "deloitte", "deloitte new zealand": "deloitte", "toyota australia": "toyota", "bank of ireland": "bank of ireland", "air france": "air france",
		"air india": "air india", "pwc": "pwc", "ireland": "ireland", "university of south africa": "university of south africa", "ernst and young united arab emirates": "ernst and young", "telecom italia": "telecom italia"} {
		if got := strings.Join(Branch(strings.Fields(in)), " "); got != want {
			t.Errorf("Branch(%q) = %q, want %q", in, got, want)
		}
	}
}
