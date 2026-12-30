// Package place is what Job Hunt knows about countries: the ways each is
// written, its money, the web addresses its employers use, and the parts of
// the world a remote role may name to include it. Every other part asks here,
// so a country is added in one place.
package place

import (
	"sort"
	"strings"
	"unicode"
)

type country struct {
	code  string // two letters
	money string // its currency
	world string // the parts of the world it is in: letters of worlds
	names string // how it is written, its usual English name first
}

// worlds are the parts of the world remote roles are open to, by letter.
var worlds = map[rune][]string{
	'n': {"north america", "americas"},
	'l': {"latin america", "latam", "americas"},
	's': {"south america"},
	'e': {"europe", "european", "emea"},
	'u': {"eu", "european union", "eea"},
	'm': {"middle east", "mena", "emea"},
	'g': {"gcc", "gulf"},
	'f': {"africa", "emea"},
	'a': {"asia", "apac", "asia pacific"},
	'o': {"oceania", "apac", "asia pacific", "anz"},
}

// Names of two letters that are also words or another place's letters ("in",
// "no", "ca" for California) are left out here; Code takes a country's own
// two letters as well.
var countries = []country{
	{"CA", "CAD", "n", "canada"},
	{"US", "USD", "n", "united states, united states of america, usa, us, u s, u s a, america"},
	{"MX", "MXN", "nl", "mexico, méxico"},
	{"GB", "GBP", "e", "united kingdom, uk, u k, great britain, britain, england, scotland, wales, northern ireland"},
	{"IE", "EUR", "eu", "ireland, republic of ireland, éire"},
	{"DE", "EUR", "eu", "germany, deutschland"},
	{"FR", "EUR", "eu", "france"},
	{"NL", "EUR", "eu", "netherlands, the netherlands, holland, nederland"},
	{"BE", "EUR", "eu", "belgium, belgië, belgique"},
	{"LU", "EUR", "eu", "luxembourg"},
	{"AT", "EUR", "eu", "austria, österreich"},
	{"CH", "CHF", "e", "switzerland, schweiz, suisse, svizzera"},
	{"ES", "EUR", "eu", "spain, españa"},
	{"PT", "EUR", "eu", "portugal"},
	{"IT", "EUR", "eu", "italy, italia"},
	{"GR", "EUR", "eu", "greece"},
	{"CY", "EUR", "eu", "cyprus"},
	{"MT", "EUR", "eu", "malta"},
	{"FI", "EUR", "eu", "finland, suomi"},
	{"SE", "SEK", "eu", "sweden, sverige"},
	{"NO", "NOK", "e", "norway, norge"},
	{"DK", "DKK", "eu", "denmark, danmark"},
	{"IS", "ISK", "e", "iceland"},
	{"EE", "EUR", "eu", "estonia"},
	{"LV", "EUR", "eu", "latvia"},
	{"LT", "EUR", "eu", "lithuania"},
	{"PL", "PLN", "eu", "poland, polska"},
	{"CZ", "CZK", "eu", "czech republic, czechia"},
	{"SK", "EUR", "eu", "slovakia"},
	{"HU", "HUF", "eu", "hungary"},
	{"RO", "RON", "eu", "romania, românia"},
	{"BG", "EUR", "eu", "bulgaria"},
	{"HR", "EUR", "eu", "croatia"},
	{"SI", "EUR", "eu", "slovenia"},
	{"RS", "RSD", "e", "serbia"},
	{"UA", "UAH", "e", "ukraine"},
	{"TR", "TRY", "em", "turkey, türkiye, turkiye"},
	{"IL", "ILS", "m", "israel"},
	{"AE", "AED", "mg", "united arab emirates, uae, u a e, emirates"},
	{"SA", "SAR", "mg", "saudi arabia, ksa, kingdom of saudi arabia"},
	{"KW", "KWD", "mg", "kuwait"},
	{"QA", "QAR", "mg", "qatar"},
	{"BH", "BHD", "mg", "bahrain"},
	{"OM", "OMR", "mg", "oman"},
	{"JO", "JOD", "m", "jordan"},
	{"LB", "USD", "m", "lebanon"},
	{"IQ", "IQD", "m", "iraq"},
	{"EG", "EGP", "mf", "egypt"},
	{"MA", "MAD", "mf", "morocco, maroc"},
	{"TN", "TND", "mf", "tunisia, tunisie"},
	{"ZA", "ZAR", "f", "south africa"},
	{"NG", "NGN", "f", "nigeria"},
	{"KE", "KES", "f", "kenya"},
	{"GH", "GHS", "f", "ghana"},
	{"IN", "INR", "a", "india"},
	{"PK", "PKR", "a", "pakistan"},
	{"BD", "BDT", "a", "bangladesh"},
	{"LK", "LKR", "a", "sri lanka"},
	{"SG", "SGD", "a", "singapore"},
	{"MY", "MYR", "a", "malaysia"},
	{"ID", "IDR", "a", "indonesia"},
	{"PH", "PHP", "a", "philippines, the philippines"},
	{"TH", "THB", "a", "thailand"},
	{"VN", "VND", "a", "vietnam, viet nam"},
	{"HK", "HKD", "a", "hong kong"},
	{"TW", "TWD", "a", "taiwan"},
	{"CN", "CNY", "a", "china"},
	{"JP", "JPY", "a", "japan"},
	{"KR", "KRW", "a", "south korea, korea, republic of korea"},
	{"AU", "AUD", "o", "australia"},
	{"NZ", "NZD", "o", "new zealand, aotearoa"},
	{"BR", "BRL", "ls", "brazil, brasil"},
	{"AR", "ARS", "ls", "argentina"},
	{"CL", "CLP", "ls", "chile"},
	{"CO", "COP", "ls", "colombia"},
	{"PE", "PEN", "ls", "peru, perú"},
	{"UY", "UYU", "ls", "uruguay"},
	{"CR", "CRC", "l", "costa rica"},
}

// worth is about how many of a currency make one US dollar, for those far
// from one. It only tells a salary from some other number and is never used
// to turn one currency into another.
var worth = map[string]float64{
	"KWD": 0.3, "BHD": 0.4, "OMR": 0.4, "JOD": 0.7, "MXN": 18, "SEK": 10, "NOK": 10, "DKK": 7, "ISK": 130, "PLN": 4, "CZK": 22, "HUF": 350,
	"RON": 4.5, "RSD": 105, "UAH": 41, "TRY": 40, "ILS": 3.6, "AED": 3.7, "SAR": 3.75, "QAR": 3.6, "IQD": 1300, "EGP": 48, "MAD": 9.5, "TND": 3,
	"ZAR": 18, "NGN": 1500, "KES": 129, "GHS": 12, "INR": 86, "PKR": 280, "BDT": 121, "LKR": 300, "MYR": 4.3, "IDR": 16300, "PHP": 57, "THB": 33,
	"VND": 25500, "HKD": 7.8, "TWD": 31, "CNY": 7.2, "JPY": 150, "KRW": 1400, "BRL": 5.5, "ARS": 1300, "CLP": 950, "COP": 4100, "PEN": 3.7, "UYU": 41, "CRC": 510,
}

var (
	byCode = map[string]*country{}
	byName = map[string]string{}
)

func init() {
	for i := range countries {
		c := &countries[i]
		byCode[c.code] = c
		for _, n := range c.list() {
			byName[Words(n)] = c.code
		}
	}
}

func (c *country) list() []string { return strings.Split(c.names, ", ") }

// Words is a name in lower case with single spaces between its words, so
// "U.S.A." and "u s a" are one.
func Words(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

// Code gives a country's two letters, however it is written, or "".
func Code(name string) string {
	w := Words(name)
	if c := byName[w]; c != "" {
		return c
	}
	if c := byCode[strings.ToUpper(w)]; c != nil {
		return c.code
	}
	return ""
}

// CodeIn finds the one country named among other words, "Remote (Canada)", or
// "" when none is, or more than one.
func CodeIn(text string) string {
	padded, found := " "+Words(text)+" ", ""
	for _, t := range []string{"new mexico", "new england", "new south wales", "north america", "latin america", "south america", "central america"} {
		padded = strings.ReplaceAll(padded, " "+t+" ", "  ") // no country, though one's name is in it
	}
	for n, code := range byName {
		if len(n) > 2 && strings.Contains(padded, " "+n+" ") {
			if found != "" && found != code {
				return ""
			}
			found = code
		}
	}
	return found
}

// CodeAt is the country one place ends with, "Dublin, Ohio, United States", or
// "" when it names none at its end. A state's two letters are no country.
func CodeAt(one string) string {
	last := one[strings.LastIndex(one, ",")+1:]
	if w := Words(last); w == "us" || w == "uk" {
		return Code(w)
	}
	return CodeIn(last)
}

// Currency is the money of a country, by its two letters.
func Currency(code string) string {
	if c := byCode[strings.ToUpper(strings.TrimSpace(code))]; c != nil {
		return c.money
	}
	return ""
}

// Currencies lists every currency known here, once.
func Currencies() []string {
	seen, out := map[string]bool{}, []string{}
	for _, c := range countries {
		if !seen[c.money] {
			seen[c.money] = true
			out = append(out, c.money)
		}
	}
	sort.Strings(out)
	return out
}

// Worth is about how many of a currency make one US dollar.
func Worth(currency string) float64 {
	if w := worth[currency]; w > 0 {
		return w
	}
	return 1
}

var english = map[string]bool{"US": true, "GB": true, "CA": true, "AU": true, "NZ": true, "IE": true, "ZA": true, "IN": true, "SG": true, "HK": true, "PH": true, "MY": true}

// English is the English written in a country, "en-GB" where it has none of
// its own.
func English(code string) string {
	switch code = strings.ToUpper(strings.TrimSpace(code)); {
	case code == "":
		return "en-CA"
	case english[code]:
		return "en-" + code
	}
	return "en-GB"
}

// Ending is the end of the web addresses a country's own sites have: ".uk"
// takes in .co.uk and .ac.uk.
func Ending(code string) string {
	switch code = strings.ToUpper(strings.TrimSpace(code)); {
	case byCode[code] == nil:
		return ""
	case code == "GB":
		return ".uk"
	default:
		return "." + strings.ToLower(code)
	}
}

// Open lists the words that tell a role open to a country: its own names and
// the parts of the world it is in.
func Open(code string) []string {
	c := byCode[strings.ToUpper(strings.TrimSpace(code))]
	if c == nil {
		return nil
	}
	var out []string
	for _, n := range c.list() {
		if n != "america" { // "Latin America" is no United States
			out = append(out, n)
		}
	}
	for _, w := range c.world {
		out = append(out, worlds[w]...)
	}
	return out
}

// OpenTo reports whether a role limited to region ("USA Only", "Europe") may
// be taken from a country. Words it can't place are let through, for the
// person to judge.
func OpenTo(region, code string) bool {
	r := " " + Words(region) + " "
	mine := Open(code)
	if r == "  " || mine == nil || strings.Contains(r, " anywhere ") || strings.Contains(r, " world") || strings.Contains(r, " global") {
		return true
	}
	names := func(list []string) bool {
		for _, n := range list {
			if strings.Contains(r, " "+Words(n)+" ") {
				return true
			}
		}
		return false
	}
	if names(mine) {
		return true
	}
	for i := range countries {
		if names(Open(countries[i].code)) {
			return false // it names somewhere, and not this country
		}
	}
	return true
}

// alone are first words that say nothing without their country: Air France
// is not Air India, and Telecom Italia is no other Telecom.
var alone = map[string]bool{"air": true, "bank": true, "telecom": true, "post": true, "rail": true, "energy": true, "petroleum": true, "airways": true, "insurance": true,
	"media": true, "network": true, "steel": true, "tourism": true, "tourist": true, "food": true, "sport": true, "sports": true, "gas": true, "power": true, "hydro": true, "jobs": true, "team": true,
	"invest": true, "visit": true, "health": true, "medicines": true, "standards": true, "data": true, "cricket": true, "athletics": true, "swimming": true, "radio": true, "airlines": true, "airport": true, "national": true, "royal": true, "group": true}

var joins = map[string]bool{"of": true, "in": true, "for": true, "and": true, "the": true, "to": true, "de": true, "du": true, "la": true, "el": true, "al": true, "von": true, "der": true}

// Branch takes the country off the end of an employer's name in lower case
// words: "deloitte new zealand" is Deloitte. Where the country is part of the
// name ("bank of ireland", "air france") the name stays as it is.
func Branch(words []string) []string {
	for n := min(3, len(words)-1); n >= 1; n-- {
		tail := strings.Join(words[len(words)-n:], " ")
		if byName[tail] == "" {
			continue
		}
		rest := words[:len(words)-n]
		if joins[rest[len(rest)-1]] || len(rest) == 1 && (alone[rest[0]] || len(rest[0]) < 2) {
			return words
		}
		return rest
	}
	return words
}
