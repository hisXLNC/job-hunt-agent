package sources

import (
	"context"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"jobhunt/internal/trace"
)

// Indeed through Apify: a scraper there runs Indeed's job search for a title
// and a city and hands back each posting with its whole description. It asks
// nothing of the person's Claude account and Indeed never sees Job Hunt. The
// postings are Indeed's, kept under Indeed's own job key, so one that also
// came in a job-alert e-mail or from the side panel is one role.

// IndeedActor is the scraper run when the person has not chosen one.
const IndeedActor = "curious_coder/indeed-scraper"

// The scrapers that want the country in capitals; the rest take small letters.
var indeedUpper = map[string]bool{"kaix/indeed-scraper": true, "misceres/indeed-scraper": true}

func (c *Client) findApifyIndeed(ctx context.Context, k Keys, q Query) ([]Posting, error) {
	actor := strings.TrimSpace(k.IndeedActor)
	if actor == "" {
		actor = IndeedActor
	}
	n := apifyMax
	if q.Max > 0 {
		n = min(q.Max, apifyMax)
	}
	country := indeedCountry(q.Country)
	sent := country
	if indeedUpper[strings.ToLower(actor)] {
		sent = strings.ToUpper(country)
	}
	// Indeed only knows these windows.
	days := "14"
	switch {
	case q.Within <= 0:
		days = ""
	case q.Within <= 24*time.Hour:
		days = "1"
	case q.Within <= 3*24*time.Hour:
		days = "3"
	case q.Within <= 7*24*time.Hour:
		days = "7"
	}
	title, where := strings.TrimSpace(q.Keywords), strings.TrimSpace(q.Location)
	// The inputs the common Indeed scrapers take; each uses the ones it knows.
	in := map[string]any{
		"country": sent, "location": where,
		"query": title, "title": title, "keyword": title, "position": title,
		"count": n, "limit": n, "maxItems": n, "maxRows": n, "maxItemsPerSearch": n,
		"radiusKm": keyedRadiusKM, "sort": "date",
	}
	if days != "" {
		in["postedWithinDays"], in["datePosted"], in["fromDays"] = days, days, days
	}
	items, err := c.runApify(ctx, k.ApifyIndeed, k.apifyCap(), actor, in)
	if len(items) == 0 {
		return nil, err
	}
	posts := parseApifyIndeed(items, country)
	if len(posts) < len(items) {
		var keys []string
		for k := range items[0] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		trace.Log("search", "apify indeed: %d items, %d read as postings; first item has %s", len(items), len(posts), strings.Join(keys, ","))
	} else {
		trace.Log("search", "apify indeed: %d postings", len(posts))
	}
	return posts, err
}

// indeedCountry is the two letters Indeed's own sites use: "ca" for
// ca.indeed.com, "us" for www.indeed.com, "uk" where the rest say GB.
func indeedCountry(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	switch c {
	case "":
		return "us"
	case "gb":
		return "uk"
	}
	return c
}

var indeedKey = regexp.MustCompile(`^[0-9a-fA-F]{12,20}$`)

// parseApifyIndeed reads what an Indeed scraper returned. Each scraper names
// its fields a little differently, and some nest them.
func parseApifyIndeed(items []map[string]any, country string) []Posting {
	// at follows "a.b" into nested objects and gives the value as text.
	at := func(j map[string]any, path string) string {
		var cur any = j
		for _, part := range strings.Split(path, ".") {
			m, ok := cur.(map[string]any)
			if !ok {
				return ""
			}
			cur = m[part]
		}
		switch x := cur.(type) {
		case string:
			return strings.TrimSpace(x)
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		case bool:
			return strconv.FormatBool(x)
		}
		return ""
	}
	pick := func(j map[string]any, paths ...string) string {
		for _, p := range paths {
			if s := at(j, p); s != "" {
				return s
			}
		}
		return ""
	}
	num := func(j map[string]any, paths ...string) *float64 {
		if f, err := strconv.ParseFloat(pick(j, paths...), 64); err == nil && f > 0 {
			return &f
		}
		return nil
	}
	host := "www"
	if country != "" && country != "us" {
		host = country
	}
	var out []Posting
	seen := map[string]bool{}
	for _, j := range items {
		if at(j, "expired") == "true" {
			continue
		}
		jk := pick(j, "id", "key", "jobKey", "jobkey", "jk")
		if !indeedKey.MatchString(jk) {
			jk = ""
			for _, link := range []string{pick(j, "viewJobLink"), pick(j, "url"), pick(j, "urls.indeed"), pick(j, "jobUrl"), pick(j, "link")} {
				if u, err := url.Parse(link); err == nil && indeedKey.MatchString(u.Query().Get("jk")) {
					jk = u.Query().Get("jk")
					break
				}
			}
		}
		title := plainLine(pick(j, "title", "title.text", "positionName", "jobTitle"))
		if title == "" || jk == "" || seen[strings.ToLower(jk)] {
			continue
		}
		jk = strings.ToLower(jk)
		seen[jk] = true
		desc := pick(j, "jobDescription", "description.text", "description", "descriptionText", "jobDescriptionHTML", "description.html", "descriptionHTML", "descriptionHtml")
		if strings.Contains(desc, "<") {
			desc = HTMLToText(desc)
		}
		place := plainLine(pick(j, "formattedLocation", "location", "location.formatted", "location.fullAddress"))
		if place == "" {
			place = joinNonEmptyComma(plainLine(pick(j, "jobLocationCity", "location.city")), plainLine(pick(j, "jobLocationState", "location.admin1Code")))
		}
		p := Posting{
			Source: "indeed",
			// The same key as Indeed's job-alert e-mails: one job, one role.
			Key:         alertPrefix + "indeed:" + jk,
			Company:     firstNonEmpty(plainLine(pick(j, "companyDetails.name", "employer.name", "company.name", "company", "companyName", "jobSourceName", "sourceEmployerName")), "Unknown"),
			Title:       title,
			Location:    place,
			URL:         "https://" + host + ".indeed.com/viewjob?jk=" + jk,
			Description: desc,
			Applicants:  -1,
		}
		for _, s := range []string{"salary", "baseSalary", "compensation.baseSalary"} {
			lo, hi := num(j, s+".min"), num(j, s+".max")
			if lo != nil || hi != nil {
				p.Pay = payText(lo, hi, pick(j, s+".currencyCode", s+".currency"), strings.ToLower(pick(j, s+".type", s+".unitOfWork", s+".period")))
				break
			}
		}
		if p.Pay == "" {
			p.Pay = plainLine(pick(j, "salary", "salary.text", "salaryText"))
		}
		// When it went up: a count of milliseconds, or a date.
		for _, k := range []string{"pubDate", "dateOnIndeed", "datePublished", "dates.onIndeed", "dates.published", "postedAt", "postingDateParsed"} {
			s := pick(j, k)
			if ms, err := strconv.ParseInt(s, 10, 64); err == nil && ms > 1e11 {
				p.PostedAt = time.UnixMilli(ms)
			} else if t := parseTime(s); !t.IsZero() {
				p.PostedAt = t
			}
			if !p.PostedAt.IsZero() {
				break
			}
		}
		p.Logo = LogoURL(pick(j, "companyDetails.logoUrl", "employer.logoUrl", "company.logoUrl", "companyLogo"))
		p.Site = OwnSite(pick(j, "companyDetails.websiteUrl", "employer.corporateWebsite", "company.website", "companyWebsite"))
		// Where the employer takes applications, when it is not Indeed itself.
		p.ApplyURL = webURL(pick(j, "originalApplyUrl", "urls.apply", "urls.external", "jobUrl", "externalApplyLink", "applyUrl"))
		if strings.Contains(p.ApplyURL, "indeed.") {
			p.ApplyURL = ""
		}
		switch {
		case at(j, "workArrangement.isRemote") == "true":
			p.Workplace = "remote"
		default:
			p.Workplace = workplaceOf(p.Location)
		}
		p.NeedsDetail = len(strings.Fields(p.Description)) < 40
		out = append(out, p)
	}
	return out
}

func joinNonEmptyComma(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}
