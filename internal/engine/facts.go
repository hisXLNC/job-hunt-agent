package engine

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/place"
	"jobhunt/internal/store"
)

// Quick facts about a role, worked out by rule from the posting so that a
// list can show them at a glance. No Claude call is made for any of this.

// Tag is one short thing worth knowing about a row, with how loudly to say it.
type Tag struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"` // "", info, good, warn, crit
}

var (
	partRe     = regexp.MustCompile(`(?i)\bpart[- ]time\b`)
	fullRe     = regexp.MustCompile(`(?i)\b(full[- ]time|permanent)\b`)
	contractRe = regexp.MustCompile(`(?i)\b(contract(or)?( position| role| opportunity)?|fixed[- ]term|temporary|maternity (leave )?(cover|contract)|parental leave (cover|contract))\b`)
	internRe   = regexp.MustCompile(`(?i)\b(intern(ship)?|co-?op|summer student)\b`)
	monthsRe   = regexp.MustCompile(`(?i)\b(\d{1,2})[- ]?(?:\+ ?)?month(?:s)?\b`)
	typeLineRe = regexp.MustCompile(`(?i)(employment type|job type|position type|type of (?:employment|position)|work type|status)\s*[:\-]\s*([^\n.;|]{3,40})`)
)

// JobType says whether a posting is full-time, part-time, a contract or an
// internship; "" when it does not say.
func JobType(title, desc string) string {
	if len(desc) > 6000 {
		desc = desc[:6000]
	}
	months := func(s string) string {
		if m := monthsRe.FindStringSubmatch(s); m != nil {
			return ", " + m[1] + " mo"
		}
		return ""
	}
	if internRe.MatchString(title) {
		return "Internship"
	}
	if contractRe.MatchString(title) {
		return "Contract" + months(title)
	}
	if partRe.MatchString(title) {
		return "Part-time"
	}
	// A labelled line in the posting is the most trustworthy.
	if m := typeLineRe.FindStringSubmatch(desc); m != nil {
		v := m[2]
		switch {
		case partRe.MatchString(v):
			return "Part-time"
		case contractRe.MatchString(v):
			return "Contract" + months(desc)
		case internRe.MatchString(v):
			return "Internship"
		case fullRe.MatchString(v):
			return "Full-time"
		}
	}
	switch {
	case partRe.MatchString(desc) && !fullRe.MatchString(desc):
		return "Part-time"
	case regexp.MustCompile(`(?i)\b(\d{1,2})[- ]?month (contract|term|assignment)|contract (position|role|opportunity)|fixed[- ]term\b`).MatchString(desc):
		return "Contract" + months(desc)
	case fullRe.MatchString(desc):
		return "Full-time"
	}
	return ""
}

// A figure of pay: "85,000", "85 000", "70.000" as some countries write it, "42.50", "85k".
var moneyRe = regexp.MustCompile(`(?i)\$?\s*(\d{1,3}(?:[,.\s]\d{3})+\b|\d+(?:\.\d+)?)\s*(k)?`)

var thousandsRe = regexp.MustCompile(`^\d{1,3}(?:[,.\s]\d{3})+$`)

// PayPerYear reads the top of a pay range as a yearly amount; 0 when the
// posting names no pay it can read.
func PayPerYear(pay string) int {
	if strings.TrimSpace(pay) == "" {
		return 0
	}
	pay = plainSpaces.Replace(pay)
	low := notPayRe.ReplaceAllString(strings.ToLower(pay), " ")
	top, topEnd := 0.0, 0
	for _, at := range moneyRe.FindAllStringSubmatchIndex(low, -1) {
		figure := low[at[2]:at[3]]
		if thousandsRe.MatchString(figure) {
			figure = strings.Map(func(r rune) rune {
				if r < '0' || r > '9' {
					return -1
				}
				return r
			}, figure)
		}
		n, err := strconv.ParseFloat(figure, 64)
		if err != nil {
			continue
		}
		if at[4] >= 0 {
			n *= 1000
		}
		if n > top {
			top, topEnd = n, at[1]
		}
	}
	w := place.Worth(payCurrency(pay))
	if top == 0 {
		return 0
	}
	// What the figure is for stands next to it: the first such word after it
	// that fits its size, else the last one before it ("Hourly rate: $45").
	// How often it is paid out ("paid biweekly") counts only when nothing else
	// does. "$5,000 a month, paid biweekly" is pay by the month.
	type said struct{ rank, times int }
	best := said{rank: 1 << 30}
	for _, p := range payPeriods {
		if top < p.from*w || p.to > 0 && top >= p.to*w {
			continue
		}
		for _, at := range p.re.FindAllStringIndex(low, -1) {
			rank := at[0] - topEnd
			if rank < 0 {
				rank = 10000 + topEnd - at[0]
			}
			if paidOutRe.MatchString(low[:at[0]]) {
				rank += 100000
			}
			if rank < best.rank {
				best = said{rank, p.times}
			}
		}
	}
	switch {
	case best.times > 0:
		return int(top * float64(best.times))
	case top < 400*w && !strings.Contains(low, "month") && !perYearRe.MatchString(low):
		return int(top * 2080)
	}
	return int(top)
}

var (
	// payPeriods are what a figure can be for, how many of them a year has,
	// and the sizes of figure that go with it. Of two at one place the first counts.
	payPeriods = []struct {
		re       *regexp.Regexp
		from, to float64
		times    int
	}{
		{regexp.MustCompile(`hour|/h|\bhrs?\b`), 0, 1500, 2080},
		{perTwoWeeksRe, 200, 20000, 26},
		{perWeekRe, 200, 10000, 52},
		{perDayRe, 60, 5000, 230},
		{perHalfMonthRe, 0, 20000, 24},
		{regexp.MustCompile(`month`), 0, 40000, 12},
		{perYearRe, 10000, 0, 1},
	}
	// notPayRe is what says how long the work is, or what comes on top of the pay.
	notPayRe       = regexp.MustCompile(`\b\d+(?:\.\d+)?(?:\s?(?:-|–|to)\s?\d+(?:\.\d+)?)?[\s-]?(?:hours?|hrs?|h|days?)\s?(?:/|per|an?|each|every)\s?(?:week|wk|day|month)\b|\b(?:annual|yearly|monthly|weekly|daily)\s(?:performance\s|incentive\s)?(?:bonus(?:es)?|incentives?|leave|vacation|allowances?|stipend|per diem)\b`)
	paidOutRe      = regexp.MustCompile(`\b(?:paid|payable|payments?|payroll)\s*(?:out\s*)?(?:is\s*)?$`)
	perTwoWeeksRe  = regexp.MustCompile(`\bbi-?\s?weekly\b|\b(?:every|per) (?:two|2) weeks\b|\bfortnight`)
	perWeekRe      = regexp.MustCompile(`(?:/|\b(?:per|an?|each)\s)\s?(?:week|wk)\b|\bweekly\b`)
	perDayRe       = regexp.MustCompile(`(?:/|\b(?:per|an?|each)\s)\s?day\b|\bdaily\b|\bday rate\b`)
	perHalfMonthRe = regexp.MustCompile(`\bsemi-?\s?monthly\b|\btwice a month\b`)
	perYearRe      = regexp.MustCompile(`(?:/|\b(?:per|an?|each)\s)\s?(?:year|yr|annum)\b|\bannual|\byearly\b`)
)

// plainSpaces turns the narrow and the unbreakable spaces that stand between
// thousands ("90 000 $") into ordinary ones.
var plainSpaces = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\u2009", " ")

var closesRe = regexp.MustCompile(`(?i)(?:closing date|closes(?: on)?|apply by|applications? (?:close|due|deadline)(?: on)?|deadline(?: to apply)?(?: is)?|posting end date)\s*[:\-]?\s*(?:is\s+)?((?:\d{4}-\d{2}-\d{2})|(?:[A-Za-z]{3,9}\.? \d{1,2}(?:st|nd|rd|th)?,? \d{4})|(?:\d{1,2}(?:st|nd|rd|th)? [A-Za-z]{3,9}\.?,? \d{4}))`)

// Closes finds the date a posting says it stops taking applications.
func Closes(desc string) (time.Time, bool) {
	m := closesRe.FindStringSubmatch(desc)
	if m == nil {
		return time.Time{}, false
	}
	v := regexp.MustCompile(`(\d)(st|nd|rd|th)`).ReplaceAllString(strings.NewReplacer(",", "", ".", "").Replace(m[1]), "$1")
	for _, f := range []string{"2006-01-02", "January 2 2006", "Jan 2 2006", "2 January 2006", "2 Jan 2006"} {
		if t, err := time.Parse(f, v); err == nil {
			return t.Add(23 * time.Hour), true
		}
	}
	return time.Time{}, false
}

// Glance is a role with the at-a-glance facts Today shows for it: the kind of
// job and the "worth knowing" tags.
type Glance struct {
	store.Role
	JobType string `json:"job_type"`
	Tags    []Tag  `json:"tags,omitempty"`
}

// RoleGlance works those facts out for one role, as Today does.
func (e *Engine) RoleGlance(r store.Role) Glance {
	var c Card
	desc, rd := "", (*brain.Reading)(nil)
	if full, err := e.S.Role(r.ID); err == nil {
		desc = full.Description
		var got brain.Reading
		if json.Unmarshal(full.Reading, &got) == nil {
			rd = &got
		}
	}
	e.roleFacts(&c, r, desc, rd, e.S.Profile(), e.Now())
	return Glance{Role: r, JobType: c.JobType, Tags: c.Tags}
}

// roleFacts fills the at-a-glance columns and the "worth knowing" tags of a card.
func (e *Engine) roleFacts(c *Card, r store.Role, desc string, rd *brain.Reading, p store.Profile, now time.Time) {
	c.Company, c.CompanyID, c.Place, c.Workplace, c.Pay = r.Company, r.CompanyID, r.Location, r.Workplace, r.Pay
	c.JobType = JobType(r.Title, desc)
	c.PayYear = PayPerYear(r.Pay)
	add := func(text, tone string) { c.Tags = append(c.Tags, Tag{Text: text, Tone: tone}) }
	if r.CompanyID != 0 {
		if n := e.S.Count(`SELECT COUNT(*) FROM roles WHERE company_id = ? AND id <> ? AND applied_at > 0`, r.CompanyID, r.ID); n > 0 {
			add("Applied here "+times(n), "info")
		}
		if n := e.S.Count(`SELECT COUNT(*) FROM roles WHERE company_id = ? AND id <> ? AND closed <> 'screened' AND lower(title) = lower(?)`, r.CompanyID, r.ID, r.Title); n > 0 {
			add(fmt.Sprintf("Posted %d times", n+1), "warn")
		}
	}
	if t, ok := Closes(desc); ok {
		switch d := t.Sub(now); {
		case d < 0:
			add("Closed "+t.Format("2 Jan"), "crit")
		case d < 5*24*time.Hour:
			add("Closes "+t.Format("Mon 2 Jan"), "warn")
		default:
			add("Closes "+t.Format("2 Jan"), "")
		}
	}
	if payBelow(p, r.Pay) {
		add("Under your pay floor", "crit")
	}
	switch c.JobType {
	case "Part-time", "Internship":
		add(c.JobType, "warn")
	}
	if age := now.Sub(time.Unix(r.Age(), 0)); age > 30*24*time.Hour {
		add(fmt.Sprintf("Open %d days", int(age.Hours()/24)), "warn")
	}
	switch r.Band {
	case "step_up":
		add("A step up", "")
	case "sideways":
		add("Sideways", "")
	}
	if rd != nil {
		if rd.Agency {
			add("Through a recruiter", "")
		}
		for _, a := range rd.Asks {
			if a.Strength == "gap" && len(a.Ask) <= 34 {
				add("Gap: "+a.Ask, "warn")
				break
			}
		}
	}
	if len(c.Tags) > 3 {
		c.Tags = c.Tags[:3]
	}
}

func times(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return fmt.Sprintf("%d times", n)
}

// ---- pay named in the posting's own words ---------------------------------------------

var payCodes = strings.Join(place.Currencies(), "|")
var payCur = `(?:` + payCodes + `|C\$|CA\$|US\$|AU\$|A\$|NZ\$|S\$|HK\$|R\$|\$|£|€|₹|¥)`

const payNum = `\d{1,3}(?:[,.\s]\d{3})+(?:\.\d{2})?|\d{2,3}(?:\.\d{1,2})?\s?[kK]|\d{2,6}(?:\.\d{1,2})?`
const payPer = `(?:\s?(?:per|a|an|each|/)\s?(?:hour|hr|h|year|yr|annum|month|week|day)\b|\s?(?:annually|hourly|yearly|p\.?a\.?)(?:\b|$))`

var (
	// "$85,000 - $105,000 a year", "CAD 40.50/hour", "£45k–£55k"
	payMarkedRe = regexp.MustCompile(`(?i)` + payCur + `\s?(?:` + payNum + `)` + payPer + `?(?:\s?(?:-|–|—|to|and)\s?` + payCur + `?\s?(?:` + payNum + `))?(?:\s?(?:` + payCodes + `))?` + payPer + `?`)
	// "110 000 $ – 130 000 $", the sign after the number as in French
	payTrailRe = regexp.MustCompile(`(?i)(?:` + payNum + `)\s?\$(?:\s?(?:-|–|—|to|à)\s?(?:` + payNum + `)\s?\$)?` + payPer + `?`)
	// "90,000 to 110,000 CAD per year", where no sign comes first
	payBareRe   = regexp.MustCompile(`(?i)(?:` + payNum + `)\s?(?:-|–|—|to)\s?(?:` + payNum + `)(?:\s?(?:` + payCodes + `|dollars))?` + payPer + `?`)
	payPerEndRe = regexp.MustCompile(`(?i)` + payPer + `$`)
	payWordRe   = regexp.MustCompile(`(?i)\b(salary|salaries|salaire|compensation|pay range|base pay|pay rate|pay:|wage|hourly rate|remuneration|pay band|pay scale|rate of pay|earn|OTE|on-target earnings|per hour|per year|annually|/hr|/hour|/yr|/year)\b`)
	// payLooseRe counts only next to a currency sign: "a range of 25,000 to
	// 50,000 users" is not pay, "the range for this role is $95,000" is.
	payLooseRe = regexp.MustCompile(`(?i)\b(range|pays|paying)\b`)
	// payThingRe: what a bare "$50,000 - $500,000" is about when it isn't pay.
	payThingRe = regexp.MustCompile(`(?i)\b(transactions?|deals?|loans?|accounts?|contracts?|projects?|clients?|claims?|invoices?|purchases?|spend|limits?|grants?|awards?|prizes?|donations?)\b`)
	payNotRe   = regexp.MustCompile(`(?i)\b(revenue|funding|raised|valuation|billion|million|customers|assets|portfolio|budget|turnover|sales of|ARR|bonus of|sign-?on|signing bonus|referral|allowance|stipend|reimburse|tuition|rrsp|401\(?k|coverage|benefit of|up to \$?\d+ (?:for|toward))`)
)

// PayFromText finds the pay a posting names in its own text, for the many
// postings whose source gives no pay of its own. "" when it names none it
// can be sure of: a wrong figure is worse than none.
func PayFromText(desc string) string {
	if len(desc) > 60000 {
		desc = desc[:60000]
	}
	desc = plainSpaces.Replace(desc)
	best, bestScore := "", 0
	try := func(loc []int, marked bool) {
		got := strings.Join(strings.Fields(desc[loc[0]:loc[1]]), " ")
		from, to := max(0, loc[0]-90), min(len(desc), loc[1]+40)
		around := desc[from:to]
		hasPer := payPerEndRe.MatchString(got)
		worded := payWordRe.MatchString(around) || (marked && payLooseRe.MatchString(around))
		ranged := strings.ContainsAny(got, "-–—") || strings.Contains(strings.ToLower(got), " to ") || strings.Contains(got, " à ")
		// "$90K - $110K" on a line of its own is a pay line too.
		if !hasPer && !worded && !(marked && ranged && !payThingRe.MatchString(desc[max(0, loc[0]-45):min(len(desc), loc[1]+25)])) {
			return
		}
		if payNotRe.MatchString(desc[max(0, loc[0]-45):min(len(desc), loc[1]+25)]) {
			return
		}
		y := PayPerYear(got)
		// What a year's pay can be, in the money it names.
		if w := int(1000 * place.Worth(payCurrency(got))); y < 20*w || y > 1500*w {
			return
		}
		score := 1
		if marked {
			score++
		}
		if hasPer {
			score++
		}
		if worded {
			score++
		}
		if ranged {
			score++ // a range is what a posting's pay line looks like
		}
		if score > bestScore {
			best, bestScore = got, score
		}
	}
	for _, loc := range payMarkedRe.FindAllStringIndex(desc, 40) {
		try(loc, true)
	}
	for _, loc := range payTrailRe.FindAllStringIndex(desc, 40) {
		try(loc, true)
	}
	for _, loc := range payBareRe.FindAllStringIndex(desc, 40) {
		if inDate(desc, loc) {
			continue
		}
		try(loc, false)
	}
	if bestScore < 3 {
		return ""
	}
	return strings.TrimRight(best, " .,;")
}

// inDate says whether two numbers with a dash between them are part of a
// date, a telephone number or the like ("2026-06-12", "06-12") rather than a range.
func inDate(s string, loc []int) bool {
	if s[loc[0]] == '0' {
		return true
	}
	joins := func(c byte) bool { return c == '-' || c == '/' || c == '.' }
	digit := func(i int) bool { return i >= 0 && i < len(s) && s[i] >= '0' && s[i] <= '9' }
	return loc[0] > 0 && joins(s[loc[0]-1]) && digit(loc[0]-2) || loc[1] < len(s) && joins(s[loc[1]]) && digit(loc[1]+1)
}

// payBelow reports whether a posting's pay is under the person's floor. Pay in
// another currency than the one where the person will work is never compared:
// a role is not set aside on a guessed exchange rate.
func payBelow(p store.Profile, pay string) bool {
	floor, y := floorPerYear(p), PayPerYear(pay)
	if floor <= 0 || y <= 0 {
		return false
	}
	if c, home := payCurrency(pay), homeCurrency(p.Country); c != "" && home != "" && c != home {
		return false
	}
	if y < int(10000*place.Worth(firstOf(payCurrency(pay), homeCurrency(p.Country)))) {
		return false // "CAD 600 to 900 a year" is a slip in the posting, not its pay
	}
	return y < floor
}

var currencyWords = []struct{ code, re string }{
	{"USD", `\bUSD\b|US\$|\bU\.S\. dollars?`}, {"CAD", `\bCAD\b|C\$|CA\$|\bCanadian dollars?`},
	{"GBP", `£|\bGBP\b`}, {"EUR", `€|\bEUR\b|\beuros?\b`}, {"AUD", `\bAUD\b|A\$|AU\$`},
	{"AED", `\bAED\b|\bdirhams?\b`}, {"INR", `₹|\bINR\b|\blakhs?\b`}, {"SGD", `\bSGD\b|S\$`}, {"NZD", `\bNZD\b|NZ\$`},
	{"SAR", `\bSAR\b`}, {"HKD", `\bHKD\b|HK\$`}, {"BRL", `\bBRL\b|R\$`}, {"KWD", `\bKWD\b|\bKD\b`},
}

var moneyCodeRe = regexp.MustCompile(`(?i)\b(?:` + payCodes + `)\b`)

var currencyRes = func() []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, c := range currencyWords {
		out = append(out, regexp.MustCompile(`(?i)`+c.re))
	}
	return out
}()

// payCurrency is the currency a pay line names, or "" when it names none (a
// bare $ is taken to be the local dollar).
func payCurrency(pay string) string {
	for i, re := range currencyRes {
		if re.MatchString(pay) {
			return currencyWords[i].code
		}
	}
	if m := moneyCodeRe.FindString(pay); m != "" {
		return strings.ToUpper(m)
	}
	return ""
}

// homeCurrency is the currency of the country the person will work in.
func homeCurrency(country string) string { return place.Currency(place.Code(country)) }
