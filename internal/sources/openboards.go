package sources

import (
	"context"
	"encoding/xml"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Three more places that can be searched by job title with no key:
// Eluta (a Canadian search engine over employers' own career pages),
// Himalayas (remote roles, a public JSON search) and We Work Remotely
// (remote roles, one public feed of everything it lists).

const (
	kindEluta     = "eluta"
	kindHimalayas = "himalayas"
	kindWWR       = "wwr"

	elutaHost     = "https://www.eluta.ca"
	himalayasHost = "https://himalayas.app"
	wwrHost       = "https://weworkremotely.com"

	elutaGap     = 3 * time.Second
	himalayasGap = 2 * time.Second
	feedKeep     = 15 * time.Minute // one download of a feed serves every title of a search
)

// ---- Eluta ----

// findEluta reads the first page of Eluta's results for a title near a
// town. Each result leads to Eluta's page for the posting,
// which sends the person on to the employer's own site.
func (c *Client) findEluta(ctx context.Context, q Query) ([]Posting, error) {
	if err := c.wait(ctx, kindEluta, elutaGap); err != nil {
		return nil, err
	}
	v := url.Values{}
	v.Set("q", strings.TrimSpace(q.Keywords))
	if l := elutaPlace(q); l != "" {
		v.Set("l", l)
	}
	body, final, err := c.getHTML(ctx, c.base(kindEluta, elutaHost)+"/search?"+v.Encode())
	if err != nil {
		return nil, err
	}
	if err := elutaChecking(body, final); err != nil {
		return nil, err
	}
	if !strings.Contains(body, "organic-jobs") && !strings.Contains(body, "organic-job") {
		return nil, errChanged("Eluta")
	}
	now := c.clock()
	var out []Posting
	seen := map[string]bool{}
	d := parseHTML(body)
	for i := d.find(0, len(d.toks), withClass("organic-job")); i >= 0; {
		end := d.closeOf(i)
		p, ok := elutaPosting(d, i, end, now)
		if ok && !seen[p.Key] && !(q.Within > 0 && !p.PostedAt.IsZero() && p.PostedAt.Before(now.Add(-q.Within))) {
			seen[p.Key] = true
			out = append(out, p)
		}
		i = d.find(end+1, len(d.toks), withClass("organic-job"))
	}
	return out, nil
}

// elutaChecking reports Eluta's "User Verification" page, which it shows
// in place of results when it has had too many questions from one address.
// It asks for a captcha, which Job Hunt never answers: it is taken as being
// told to wait, and Eluta is left alone for a few hours.
func elutaChecking(body string, final *url.URL) error {
	if (final != nil && strings.HasPrefix(final.Path, "/sandbox")) || strings.Contains(body, "<title>User Verification") {
		return &HTTPError{Status: 429, URL: elutaHost, Wait: 6 * time.Hour}
	}
	return nil
}

// elutaPlace words the place the way Eluta takes it: "Toronto ON".
func elutaPlace(q Query) string {
	town, _, _ := strings.Cut(q.Location, ",")
	return strings.TrimSpace(strings.TrimSpace(town) + " " + strings.ToUpper(strings.TrimSpace(q.Province)))
}

func elutaPosting(d htmlDoc, i, end int, now time.Time) (Posting, bool) {
	u, err := url.Parse("/" + strings.TrimLeft(strings.TrimSpace(d.toks[i].attr("data-url")), "/"))
	if err != nil || !elutaRE.MatchString(u.Path) {
		return Posting{}, false
	}
	// The same address the job-alert reader gives this posting; the two are
	// matched as one role by employer, title and place.
	addr := elutaHost + u.EscapedPath()
	p := Posting{
		Source:      kindEluta,
		Key:         kindEluta + ":" + shortHash(addr),
		Title:       d.textOf(i, end, withClass("lk-job-title")),
		Company:     d.textOf(i, end, withClass("lk-employer")),
		Location:    d.textOf(i, end, withClass("location")),
		Pay:         d.textOf(i, end, withClass("position-salary")),
		Description: strings.Trim(d.textOf(i, end, withClass("description")), ". "),
		URL:         addr,
		Applicants:  -1,
		NeedsDetail: true, // the result carries a few lines only
	}
	if p.Title == "" || p.Company == "" {
		return Posting{}, false
	}
	p.PostedAt, _ = parseAgo(d.textOf(i, end, withClass("lastseen")), now)
	p.Workplace = workplaceOf(p.Title + " " + p.Location)
	return p, true
}

// detailEluta reads the posting's text from Eluta's page for it: the part
// marked as the description, without the page's own forms around it.
func (c *Client) detailEluta(ctx context.Context, p *Posting) error {
	u, err := url.Parse(p.URL)
	if err != nil || !elutaRE.MatchString(u.Path) {
		return errKey(p)
	}
	if err := c.wait(ctx, kindEluta, elutaGap); err != nil {
		return err
	}
	body, final, err := c.getHTML(ctx, c.base(kindEluta, elutaHost)+u.EscapedPath())
	if err != nil {
		return err
	}
	if err := elutaChecking(body, final); err != nil {
		return err
	}
	d := parseHTML(body)
	text := ""
	isDesc := func(t token) bool { return t.attr("itemprop") == "description" }
	for i := d.find(0, len(d.toks), isDesc); i >= 0; i = d.find(i+1, len(d.toks), isDesc) {
		if t := HTMLToText(d.inner(i)); len(t) > len(text) {
			text = t
		}
	}
	if len(strings.Fields(text)) < 40 {
		return errChanged("Eluta")
	}
	if len(text) > 30000 {
		text = text[:30000]
	}
	p.Description, p.NeedsDetail = text, false
	if p.Workplace == "" {
		p.Workplace = workplaceOf(p.Location)
	}
	return nil
}

// ---- Himalayas ----

type himalayasAnswer struct {
	Jobs []struct {
		Title     string   `json:"title"`
		Excerpt   string   `json:"excerpt"`
		Company   string   `json:"companyName"`
		Logo      string   `json:"companyLogo"`
		Min       flexID   `json:"minSalary"`
		Max       flexID   `json:"maxSalary"`
		Period    string   `json:"salaryPeriod"`
		Currency  string   `json:"currency"`
		Countries []string `json:"locationRestrictions"`
		Desc      string   `json:"description"`
		PubDate   flexID   `json:"pubDate"`
		Apply     string   `json:"applicationLink"`
		GUID      string   `json:"guid"`
	} `json:"jobs"`
}

// findHimalayas returns the newest remote roles for a title that people in
// one country may take.
func (c *Client) findHimalayas(ctx context.Context, q Query) ([]Posting, error) {
	if err := c.wait(ctx, kindHimalayas, himalayasGap); err != nil {
		return nil, err
	}
	v := url.Values{}
	v.Set("q", strings.TrimSpace(q.Keywords))
	v.Set("sort", "recent")
	if cc := strings.ToUpper(strings.TrimSpace(q.Country)); len(cc) == 2 {
		v.Set("country", cc)
	}
	var res himalayasAnswer
	if err := c.getJSON(ctx, c.base(kindHimalayas, himalayasHost)+"/jobs/api/search?"+v.Encode(), &res); err != nil {
		return nil, err
	}
	cutoff := c.clock().Add(-q.Within)
	var out []Posting
	for _, j := range res.Jobs {
		link := webURL(firstNonEmpty(j.GUID, dropParam(j.Apply, "utm_source")))
		u, err := url.Parse(link)
		if strings.TrimSpace(j.Title) == "" || strings.TrimSpace(j.Company) == "" || link == "" || err != nil {
			continue
		}
		p := Posting{
			Source:      kindHimalayas,
			Key:         kindHimalayas + ":" + strings.Trim(strings.TrimPrefix(u.Path, "/companies/"), "/"),
			Company:     strings.TrimSpace(j.Company),
			Title:       strings.TrimSpace(j.Title),
			Location:    remoteIn(j.Countries),
			Workplace:   "remote",
			URL:         link,
			Description: firstNonEmpty(HTMLToText(j.Desc), strings.TrimSpace(j.Excerpt)),
			Logo:        webURL(j.Logo),
			Applicants:  -1,
		}
		if n, err := strconv.ParseInt(string(j.PubDate), 10, 64); err == nil && n > 0 {
			p.PostedAt = time.Unix(n, 0)
		}
		if q.Within > 0 && !p.PostedAt.IsZero() && p.PostedAt.Before(cutoff) {
			continue
		}
		lo, hi := amount(string(j.Min)), amount(string(j.Max))
		p.Pay = payText(lo, hi, j.Currency, j.Period)
		p.NeedsDetail = len(strings.Fields(p.Description)) < 40
		out = append(out, p)
	}
	return out, nil
}

func amount(s string) *float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || f <= 0 {
		return nil
	}
	return &f
}

// remoteIn words where a remote role may be done from.
func remoteIn(countries []string) string {
	var named []string
	for _, c := range countries {
		if c = strings.TrimSpace(c); c != "" {
			named = append(named, c)
		}
	}
	switch n := len(named); {
	case n == 0:
		return "Remote"
	case n <= 3:
		return "Remote, " + strings.Join(named, ", ")
	default:
		return "Remote, " + strconv.Itoa(n) + " countries"
	}
}

// ---- We Work Remotely ----

type wwrFeed struct {
	Items []struct {
		Title   string `xml:"title"`
		Region  string `xml:"region"`
		Country string `xml:"country"`
		Desc    string `xml:"description"`
		PubDate string `xml:"pubDate"`
		GUID    string `xml:"guid"`
		Link    string `xml:"link"`
	} `xml:"channel>item"`
}

// feedCache keeps the last download of each feed for a few minutes.
type feedCache struct {
	mu sync.Mutex
	at map[string]time.Time
	on map[string][]byte
}

func (c *Client) feed(ctx context.Context, addr string) ([]byte, error) {
	c.feeds.mu.Lock()
	defer c.feeds.mu.Unlock()
	if data, ok := c.feeds.on[addr]; ok && c.clock().Sub(c.feeds.at[addr]) < feedKeep {
		return data, nil
	}
	data, _, err := c.fetch(ctx, "GET", addr, "application/rss+xml, application/xml;q=0.9, */*;q=0.8", nil)
	if err != nil {
		return nil, err
	}
	if c.feeds.on == nil {
		c.feeds.on, c.feeds.at = map[string][]byte{}, map[string]time.Time{}
	}
	c.feeds.on[addr], c.feeds.at[addr] = data, c.clock()
	return data, nil
}

// findWWR picks, from everything We Work Remotely lists, the roles whose
// title holds every word of the title asked for and that someone in the
// person's country may take.
func (c *Client) findWWR(ctx context.Context, q Query) ([]Posting, error) {
	data, err := c.feed(ctx, c.base(kindWWR, wwrHost)+"/remote-jobs.rss")
	if err != nil {
		return nil, err
	}
	var f wwrFeed
	if err := xml.Unmarshal(data, &f); err != nil || len(f.Items) == 0 {
		return nil, errChanged("We Work Remotely")
	}
	cutoff := c.clock().Add(-q.Within)
	var out []Posting
	for _, it := range f.Items {
		// The feed writes "Employer: Title".
		company, title, ok := strings.Cut(it.Title, ": ")
		link := webURL(firstNonEmpty(it.GUID, it.Link))
		u, err := url.Parse(link)
		if !ok || strings.TrimSpace(title) == "" || link == "" || err != nil {
			continue
		}
		if !titleHolds(title, q.Keywords) || !regionOpenTo(firstNonEmpty(it.Region, it.Country), q.Country) {
			continue
		}
		p := Posting{
			Source:      kindWWR,
			Key:         kindWWR + ":" + strings.Trim(strings.TrimPrefix(u.Path, "/remote-jobs/"), "/"),
			Company:     strings.TrimSpace(company),
			Title:       strings.TrimSpace(title),
			Location:    "Remote",
			Workplace:   "remote",
			URL:         link,
			Description: HTMLToText(it.Desc),
			Applicants:  -1,
		}
		if r := strings.TrimSpace(it.Region); r != "" && !strings.Contains(strings.ToLower(r), "anywhere") {
			p.Location = "Remote, " + strings.TrimSuffix(r, " Only")
		}
		if t, err := time.Parse(time.RFC1123Z, strings.TrimSpace(it.PubDate)); err == nil {
			p.PostedAt = t
		}
		if q.Within > 0 && !p.PostedAt.IsZero() && p.PostedAt.Before(cutoff) {
			continue
		}
		p.NeedsDetail = len(strings.Fields(p.Description)) < 40
		out = append(out, p)
	}
	return out, nil
}

// titleHolds reports whether every word of want is a word of title.
func titleHolds(title, want string) bool {
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 || r == '+' || r == '#')
		})
	}
	have := map[string]bool{}
	for _, w := range words(title) {
		have[w] = true
	}
	asked := words(want)
	for _, w := range asked {
		if !have[w] {
			return false
		}
	}
	return len(asked) > 0
}

// regionNames are the words a remote board uses for the regions a country
// belongs to, by the country's two letters.
var regionNames = map[string][]string{
	"CA": {"canada", "north america", "americas"},
	"US": {"usa", "united states", "u.s.", "north america", "americas"},
	"MX": {"mexico", "north america", "latin america", "latam", "americas"},
	"BR": {"brazil", "latin america", "latam", "south america", "americas"},
	"GB": {"uk", "united kingdom", "europe", "emea"},
	"DE": {"germany", "europe", "emea", "eu"},
	"FR": {"france", "europe", "emea", "eu"},
	"NL": {"netherlands", "europe", "emea", "eu"},
	"AT": {"austria", "europe", "emea", "eu"},
	"BE": {"belgium", "europe", "emea", "eu"},
	"CH": {"switzerland", "europe", "emea"},
	"ES": {"spain", "europe", "emea", "eu"},
	"IT": {"italy", "europe", "emea", "eu"},
	"PL": {"poland", "europe", "emea", "eu"},
	"AU": {"australia", "oceania", "apac", "asia pacific"},
	"NZ": {"new zealand", "oceania", "apac", "asia pacific"},
	"IN": {"india", "asia", "apac", "asia pacific"},
	"SG": {"singapore", "asia", "apac", "asia pacific"},
	"ZA": {"south africa", "africa", "emea"},
}

// regionOpenTo reports whether a role limited to region ("USA Only",
// "Anywhere in the World", "") may be taken from the country. A region or
// country Job Hunt cannot place is let through for the person to judge.
func regionOpenTo(region, country string) bool {
	r := strings.ToLower(strings.TrimSpace(region))
	names, known := regionNames[strings.ToUpper(strings.TrimSpace(country))]
	if r == "" || !known || strings.Contains(r, "anywhere") || strings.Contains(r, "world") || strings.Contains(r, "global") {
		return true
	}
	for _, n := range names {
		if strings.Contains(r, n) {
			return true
		}
	}
	// Named somewhere else: every list of regions above, taken together,
	// says whether this is a region Job Hunt knows.
	for _, other := range regionNames {
		for _, n := range other {
			if strings.Contains(r, n) {
				return false
			}
		}
	}
	return true
}
