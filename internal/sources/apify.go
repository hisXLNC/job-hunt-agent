package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"jobhunt/internal/trace"
)

// LinkedIn through Apify (apify.com): a scraper there runs LinkedIn's job
// search and hands back each posting with its whole description. The person
// pays Apify per result after its free monthly credit. The postings are
// LinkedIn's, named as LinkedIn names them, so one found both ways is one role.

// ApifyActor is the scraper run when the person has not chosen one. It takes
// LinkedIn job-search links.
const ApifyActor = "curious_coder/linkedin-jobs-scraper"

const apifyHost = "https://api.apify.com"

// apifyMax is how many postings one title asks for: the newest, since the
// last search, so most runs return far fewer.
const apifyMax = 25

// linkedInRunMax is that for the scraper Job Hunt knows. Its searches reach
// back only to the last one, so this is seldom met.
const linkedInRunMax = 100

// apifyRunUSD is the most one run may ever charge.
const apifyRunUSD = 1.0

// apifyCap is that for this run, as Apify takes it.
func (k Keys) apifyCap() string {
	usd := apifyRunUSD
	if k.ApifyCap > 0 {
		usd = min(usd, k.ApifyCap)
	}
	return strconv.FormatFloat(math.Floor(usd*1000)/1000, 'f', -1, 64)
}

func (c *Client) findApify(ctx context.Context, k Keys, qs []Query) ([]Posting, error) {
	q := qs[0]
	actor := strings.TrimSpace(k.ApifyActor)
	if actor == "" {
		actor = ApifyActor
	}
	n := apifyMax
	if k.OneRun(kindApify) {
		n = linkedInRunMax
	}
	if q.Max > 0 {
		n = min(q.Max, n)
	}
	var links []string
	var starts []map[string]string
	for _, q := range qs {
		v := url.Values{}
		v.Set("keywords", strings.TrimSpace(q.Keywords))
		if where := strings.TrimSpace(q.Location); where != "" {
			v.Set("location", where)
		}
		if q.Within > 0 {
			v.Set("f_TPR", "r"+strconv.FormatInt(max(int64(q.Within/time.Second), 1), 10))
		}
		v.Set("sortBy", "DD")
		link := linkedInHost + "/jobs/search/?" + v.Encode()
		links, starts = append(links, link), append(starts, map[string]string{"url": link})
	}
	// The inputs the common LinkedIn job scrapers take; each uses the ones it knows.
	published := "r604800"
	if q.Within > 0 && q.Within <= 24*time.Hour {
		published = "r86400"
	}
	in := map[string]any{
		"urls": links, "startUrls": starts,
		"limitPerSource": n, "count": n, "rows": n, "maxItems": n, "scrapeCompany": false,
		"title": q.Keywords, "location": q.Location, "publishedAt": published,
	}
	items, err := c.runApify(ctx, k.Apify, k.apifyCap(), actor, in)
	if len(items) == 0 {
		return nil, err
	}
	posts := parseApify(items)
	// What the scraper gave back, so a problem can be told from "nothing new".
	if len(posts) < len(items) {
		var keys []string
		for k := range items[0] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		trace.Log("search", "apify: %d items, %d read as postings; first item has %s", len(items), len(posts), strings.Join(keys, ","))
	} else {
		trace.Log("search", "apify: %d postings", len(posts))
	}
	return posts, err
}

// askAgain is how long is waited after each answer missed in a row.
var askAgain = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second, 20 * time.Second}

// runApify starts a scraper with this input, waits for it and hands back
// what it saved, one item a posting. most is what it may charge. A run that stopped part-way gives an
// error and what it had saved by then, which was paid for.
func (c *Client) runApify(ctx context.Context, token, most, actor string, in map[string]any) ([]map[string]any, error) {
	// Started, then asked after until it is done: each call is short, though
	// the scraper itself takes a minute or more.
	headers := map[string]string{"Authorization": "Bearer " + strings.TrimSpace(token)}
	base := c.base(kindApify, apifyHost)
	var run apifyRun
	path := "/v2/acts/" + url.PathEscape(strings.ReplaceAll(actor, "/", "~")) + "/runs?timeout=240&maxTotalChargeUsd=" + most
	if err := c.keyedJSON(ctx, "POST", base+path, "api.apify.com"+path, headers, in, &run); err != nil {
		// A search the scraper will not take, or a scraper that is not there,
		// is said in Apify's own words: nothing else tells the person what to change.
		var he *HTTPError
		if errors.As(err, &he) && (he.Status == 400 || he.Status == 404) {
			var said struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			json.Unmarshal([]byte(he.Body), &said)
			why := plainLine(said.Error.Message)
			if he.Status == 404 {
				why = "Apify has no scraper named " + actor
			} else if why == "" {
				why = "Apify did not take the search"
			}
			return nil, &ScraperError{Why: why[:min(len(why), 240)]}
		}
		return nil, err
	}
	missed := 0
	for run.Data.Status == "READY" || run.Data.Status == "RUNNING" || run.Data.Status == "" {
		if run.Data.ID == "" {
			return nil, fmt.Errorf("sources: apify started nothing")
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path := "/v2/actor-runs/" + url.PathEscape(run.Data.ID) + "?waitForFinish=15"
		if err := c.keyedJSON(ctx, "GET", base+path, "api.apify.com/v2/actor-runs/…", headers, nil, &run); err != nil {
			// The search is under way and paid for: one answer missed is asked for again.
			var he *HTTPError
			if missed++; missed > len(askAgain) || errors.As(err, &he) && he.Status < 500 && he.Status != 429 {
				return nil, err
			}
			wait := askAgain[missed-1]
			if he != nil && he.Wait > 0 {
				wait = min(he.Wait, time.Minute)
			}
			if err := c.rest(ctx, kindApify, wait); err != nil {
				return nil, err
			}
			continue
		}
		missed = 0
	}
	var stopped error
	if run.Data.Status != "SUCCEEDED" {
		why := strings.ToLower(run.Data.Status)
		if m := strings.TrimSpace(run.Data.Message); m != "" {
			why += ": " + m[:min(len(m), 200)]
		}
		stopped = &ScraperError{Why: "the scraper stopped (" + why + ")"}
		if run.Data.Dataset == "" {
			return nil, stopped
		}
	}
	var items []map[string]any
	path = "/v2/datasets/" + url.PathEscape(run.Data.Dataset) + "/items?clean=true&format=json"
	if err := c.keyedJSON(ctx, "GET", base+path, "api.apify.com/v2/datasets/…/items", headers, nil, &items); err != nil {
		if stopped != nil {
			return nil, stopped
		}
		return nil, err
	}
	return items, stopped
}

// ScraperError is a run on Apify that did not happen or did not finish, with
// the reason. The reason is Apify's or the scraper's text: untrusted.
type ScraperError struct{ Why string }

func (e *ScraperError) Error() string { return "sources: apify: " + e.Why }

type apifyRun struct {
	Data struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Dataset string `json:"defaultDatasetId"`
		Message string `json:"statusMessage"`
	} `json:"data"`
}

// parseApify reads what a LinkedIn scraper returned. Each scraper names its
// fields a little differently.
func parseApify(items []map[string]any) []Posting {
	pick := func(j map[string]any, keys ...string) string {
		for _, k := range keys {
			switch x := j[k].(type) {
			case string:
				if s := strings.TrimSpace(x); s != "" {
					return s
				}
			case float64:
				return strconv.FormatFloat(x, 'f', -1, 64)
			case json.Number:
				return x.String()
			case map[string]any:
				if s, ok := x["name"].(string); ok && strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
		return ""
	}
	var out []Posting
	seen := map[string]bool{}
	for _, j := range items {
		title := plainLine(pick(j, "title", "jobTitle", "position", "name"))
		id := linkedInJobID(pick(j, "link", "jobUrl", "url", "jobLink"))
		if id == "" {
			if x := pick(j, "jobId", "id", "job_id"); isDigits(x) && len(x) >= 6 {
				id = x
			}
		}
		if title == "" || id == "" || seen[id] {
			continue
		}
		seen[id] = true
		desc := pick(j, "descriptionText", "description", "jobDescription", "descriptionHtml")
		if strings.Contains(desc, "<") {
			desc = HTMLToText(desc)
		}
		p := Posting{
			Source:      kindLinkedIn,
			Key:         kindLinkedIn + ":" + id,
			Company:     firstNonEmpty(plainLine(pick(j, "companyName", "company", "company_name", "companyTitle")), "Unknown"),
			Title:       title,
			Location:    plainLine(pick(j, "location", "jobLocation", "place", "formattedLocation")),
			URL:         linkedInHost + "/jobs/view/" + id,
			Description: desc,
			Pay:         plainLine(pick(j, "salary", "salaryInfo", "salaryRange", "compensation")),
			PostedAt:    parseTime(pick(j, "postedAt", "publishedAt", "postedDate", "listedAt", "datePosted")),
			Applicants:  -1,
		}
		if n, ok := ParseApplicants(pick(j, "applicantsCount", "applicants", "numApplicants")); ok {
			p.Applicants = n
		} else if x := pick(j, "applicantsCount"); isDigits(x) {
			p.Applicants, _ = strconv.Atoi(x)
		}
		p.Logo = LogoURL(pick(j, "companyLogo", "company_logo", "companyLogoUrl", "logo"))
		p.Site = OwnSite(pick(j, "companyWebsite", "company_website", "companyUrl"))
		p.ApplyURL = webURL(pick(j, "applyUrl", "applyLink", "companyApplyUrl"))
		if strings.Contains(p.ApplyURL, "linkedin.com") {
			p.ApplyURL = ""
		}
		work := strings.ToLower(pick(j, "workplaceType", "workType", "workplace"))
		switch {
		case strings.Contains(work, "remote"):
			p.Workplace = "remote"
		case strings.Contains(work, "hybrid"):
			p.Workplace = "hybrid"
		case strings.Contains(work, "on-site"), strings.Contains(work, "onsite"):
			p.Workplace = "onsite"
		default:
			p.Workplace = workplaceOf(p.Location)
		}
		p.NeedsDetail = len(strings.Fields(p.Description)) < 40
		out = append(out, p)
	}
	return out
}

// TestApify checks a token without running a scraper (which costs).
func (c *Client) TestApify(ctx context.Context, token string) error {
	var me map[string]any
	err := c.keyedJSON(ctx, "GET", c.base(kindApify, apifyHost)+"/v2/users/me", "api.apify.com/v2/users/me", map[string]string{"Authorization": "Bearer " + strings.TrimSpace(token)}, nil, &me)
	return keyedErr(kindApify, err)
}
