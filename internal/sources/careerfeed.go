package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Employers' career sites through Apify: a feed there gathers postings
// straight from employers' own hiring systems (Workday, Greenhouse, iCIMS and
// others) and is searched for all the person's titles in one run. It charges
// about a cent for each posting, so it is asked once a day for a few.

// CareerActor is the feed.
const CareerActor = "fantastic-jobs/career-site-job-listing-api"

// careerMax is the most postings one run brings, which is also what it can cost.
const careerMax = 50

func (c *Client) findCareers(ctx context.Context, k Keys, qs []Query) ([]Posting, error) {
	var titles, towns []string
	n, window := careerMax, "24h"
	for _, q := range qs {
		if t := strings.TrimSpace(q.Keywords); t != "" && !slices.Contains(titles, t) {
			titles = append(titles, t)
		}
		if t := strings.TrimSpace(q.Location); t != "" && !slices.Contains(towns, t) {
			towns = append(towns, t)
		}
		if q.Max > 0 {
			n = min(n, max(q.Max, 10)) // it takes no fewer than ten
		}
		if q.Within <= 0 || q.Within > 24*time.Hour {
			window = "7d"
		}
	}
	if len(titles) == 0 || len(towns) == 0 {
		return nil, nil // never the whole feed
	}
	items, err := c.runApify(ctx, k.ApifyCareers, k.apifyCap(), CareerActor, map[string]any{
		"timeRange": window, "limit": n, "titleSearch": titles, "locationSearch": towns, "descriptionType": "text",
	})
	return parseCareers(items), err
}

func parseCareers(items []map[string]any) []Posting {
	text := func(j map[string]any, k string) string {
		switch x := j[k].(type) {
		case string:
			return strings.TrimSpace(x)
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		case json.Number:
			return x.String()
		case []any:
			if len(x) > 0 {
				if s, ok := x[0].(string); ok {
					return strings.TrimSpace(s)
				}
			}
		}
		return ""
	}
	num := func(j map[string]any, k string) *float64 {
		if f, err := strconv.ParseFloat(text(j, k), 64); err == nil && f > 0 {
			return &f
		}
		return nil
	}
	var out []Posting
	seen := map[string]bool{}
	for _, j := range items {
		id, title, link := text(j, "id"), plainLine(text(j, "title")), webURL(text(j, "url"))
		if id == "" || title == "" || link == "" || seen[id] {
			continue
		}
		seen[id] = true
		p := Posting{
			Source: kindCareers, Key: kindCareers + ":" + id, Title: title, URL: link, ApplyURL: link, Applicants: -1,
			Company:     firstNonEmpty(plainLine(text(j, "organization")), "Unknown"),
			Location:    plainLine(firstNonEmpty(text(j, "locations_normalized"), text(j, "locations_derived"), text(j, "locations_alt"))),
			Description: firstNonEmpty(text(j, "description_text"), HTMLToText(text(j, "description_html"))),
			PostedAt:    parseTime(text(j, "date_posted")),
			Logo:        LogoURL(text(j, "org_logo_permalink")),
			Site:        OwnSite(text(j, "domain_derived")),
		}
		lo, hi := num(j, "ai_salary_min_value"), num(j, "ai_salary_max_value")
		if lo == nil && hi == nil {
			lo = num(j, "ai_salary_value")
		}
		if lo != nil || hi != nil {
			p.Pay = payText(lo, hi, text(j, "ai_salary_currency"), strings.ToLower(text(j, "ai_salary_unit_text")))
		}
		switch work := strings.ToLower(text(j, "ai_work_arrangement")); {
		case strings.HasPrefix(work, "remote"), strings.EqualFold(text(j, "location_type"), "TELECOMMUTE"):
			p.Workplace = "remote"
		case work == "hybrid":
			p.Workplace = "hybrid"
		case work == "on-site":
			p.Workplace = "onsite"
		default:
			p.Workplace = workplaceOf(p.Location)
		}
		p.NeedsDetail = len(strings.Fields(p.Description)) < 40
		out = append(out, p)
	}
	return out
}

// ApifySpend is what an Apify account has used in its present month.
type ApifySpend struct {
	USD      float64
	From, To time.Time // the month Apify counts, which starts on the day the plan did
}

// SpentOnApify asks Apify what this account has used this month. It is free.
func (c *Client) SpentOnApify(ctx context.Context, token string) (ApifySpend, error) {
	var res struct {
		Data struct {
			Cycle struct {
				From time.Time `json:"startAt"`
				To   time.Time `json:"endAt"`
			} `json:"monthlyUsageCycle"`
			Current struct {
				USD *float64 `json:"monthlyUsageUsd"`
			} `json:"current"`
		} `json:"data"`
	}
	err := c.keyedJSON(ctx, "GET", c.base(kindApify, apifyHost)+"/v2/users/me/limits", "api.apify.com/v2/users/me/limits", map[string]string{"Authorization": "Bearer " + strings.TrimSpace(token)}, nil, &res)
	if err != nil {
		return ApifySpend{}, keyedErr(kindApify, err)
	}
	d := res.Data
	if d.Current.USD == nil || !d.Cycle.To.After(d.Cycle.From) {
		return ApifySpend{}, fmt.Errorf("sources: apify did not say what was spent")
	}
	return ApifySpend{USD: *d.Current.USD, From: d.Cycle.From, To: d.Cycle.To}, nil
}
