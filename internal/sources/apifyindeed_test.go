package sources

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestApifyIndeed(t *testing.T) {
	var started map[string]any
	var actor string
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer apify-secret-2" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/v2/acts/nobody~nothing/runs":
			w.WriteHeader(404)
			io.WriteString(w, `{"error":{"type":"record-not-found","message":"Actor was not found"}}`)
		case r.Method == "POST" && r.URL.Path == "/v2/acts/picky~indeed/runs":
			w.WriteHeader(400)
			io.WriteString(w, `{"error":{"type":"invalid-input","message":"Input is not valid: Field input.country must be equal to one of the allowed values"}}`)
		case r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/v2/acts/"):
			actor = strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v2/acts/"), "/runs")
			b, _ := io.ReadAll(r.Body)
			started = nil
			json.Unmarshal(b, &started)
			io.WriteString(w, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/actor-runs/run1":
			io.WriteString(w, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/datasets/ds1/items":
			io.WriteString(w, `[
			 {"id":"A1B2C3D4E5F60718","title":"Tax Technology Manager","companyDetails":{"name":"Maple Bank","websiteUrl":"https://maplebank.example"},"viewJobLink":"/viewjob?jk=a1b2c3d4e5f60718","formattedLocation":"Toronto, ON","salary":{"min":110000,"max":130000,"type":"YEARLY","currencyCode":"CAD"},"pubDate":1795000000000,"jobDescription":"Own the tax engine.","originalApplyUrl":"https://maplebank.example/careers/77","expired":false},
			 {"id":"a1b2c3d4e5f60718","title":"The same job again"},
			 {"id":"ffffffffffff0001","title":"Gone","expired":true},
			 {"id":"job-9","title":{"text":"Senior Tax Analyst"},"urls":{"indeed":"https://ca.indeed.com/viewjob?jk=0123456789abcdef","apply":"https://ca.indeed.com/applystart?jk=0123456789abcdef"},"company":{"name":"Cedar Works"},"location":{"city":"Ottawa","admin1Code":"ON"},"description":{"html":"<p>Prepare <b>returns</b>.</p>"},"workArrangement":{"isRemote":true}},
			 {"key":"00aa11bb22cc33dd","title":"Indirect Tax Lead","employer":{"name":"Harbour Freight Lines"},"location":{"city":"Halifax","admin1Code":"NS"},"baseSalary":{"min":45,"max":55,"unitOfWork":"HOUR","currencyCode":"CAD"},"datePublished":"2026-11-30","description":{"text":"Lead indirect tax."}},
			 {"title":"No key at all","url":"https://example.com/job"}
			]`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}), "apify")
	ctx := context.Background()
	posts, err := c.FindKeyed(ctx, "apifyindeed", Keys{ApifyIndeed: "apify-secret-2"}, Query{Keywords: "tax technology manager", Location: "Toronto", Country: "CA", Within: 5 * 24 * time.Hour, Max: 10})
	if err != nil {
		t.Fatal(err)
	}
	if actor != "curious_coder~indeed-scraper" {
		t.Fatalf("ran %q", actor)
	}
	if started["country"] != "ca" || started["query"] != "tax technology manager" || started["location"] != "Toronto" || started["postedWithinDays"] != "7" || started["count"] != float64(10) {
		t.Fatalf("asked for %v", started)
	}
	if len(posts) != 3 {
		t.Fatalf("posts = %+v", posts)
	}
	p := posts[0]
	if p.Source != "indeed" || p.Key != "alert:indeed:a1b2c3d4e5f60718" || p.URL != "https://ca.indeed.com/viewjob?jk=a1b2c3d4e5f60718" || p.Company != "Maple Bank" || p.Title != "Tax Technology Manager" ||
		p.Location != "Toronto, ON" || p.Description != "Own the tax engine." || p.ApplyURL != "https://maplebank.example/careers/77" || p.PostedAt.IsZero() || !strings.Contains(p.Pay, "110") || !strings.Contains(p.Pay, "130") {
		t.Fatalf("first posting = %+v", p)
	}
	p = posts[1]
	if p.Key != "alert:indeed:0123456789abcdef" || p.Title != "Senior Tax Analyst" || p.Company != "Cedar Works" || p.Location != "Ottawa, ON" || p.Description != "Prepare returns." || p.ApplyURL != "" || p.Workplace != "remote" {
		t.Fatalf("nested posting = %+v", p)
	}
	p = posts[2]
	if p.Key != "alert:indeed:00aa11bb22cc33dd" || p.Company != "Harbour Freight Lines" || p.Location != "Halifax, NS" || !strings.Contains(p.Pay, "45") || p.PostedAt.Format("2006-01-02") != "2026-11-30" {
		t.Fatalf("third posting = %+v", p)
	}

	// Another scraper, and one that wants the country in capitals.
	if _, err := c.FindKeyed(ctx, "apifyindeed", Keys{ApifyIndeed: "apify-secret-2", IndeedActor: "kaix/indeed-scraper"}, Query{Keywords: "tax", Country: "ca"}); err != nil {
		t.Fatal(err)
	}
	if actor != "kaix~indeed-scraper" || started["country"] != "CA" || started["keyword"] != "tax" {
		t.Fatalf("ran %q with %v", actor, started)
	}
	if _, has := started["fromDays"]; has {
		t.Fatalf("no window was asked for, yet %v was sent", started["fromDays"])
	}

	// A search the scraper will not take, and a scraper that is not there, say why.
	var se *ScraperError
	if _, err := c.FindKeyed(ctx, "apifyindeed", Keys{ApifyIndeed: "apify-secret-2", IndeedActor: "picky/indeed"}, Query{Keywords: "tax"}); !errors.As(err, &se) || !strings.Contains(se.Why, "input.country") {
		t.Fatalf("a refused search: %v", err)
	}
	if _, err := c.FindKeyed(ctx, "apifyindeed", Keys{ApifyIndeed: "apify-secret-2", IndeedActor: "nobody/nothing"}, Query{Keywords: "tax"}); !errors.As(err, &se) || !strings.Contains(se.Why, "no scraper named nobody/nothing") {
		t.Fatalf("a scraper that is not there: %v", err)
	}

	// The LinkedIn token is not this source's token.
	if (Keys{Apify: "x"}).Has("apifyindeed") || !(Keys{ApifyIndeed: "x"}).Has("apifyindeed") {
		t.Fatal("Has mixes the two Apify tokens up")
	}
	if _, err := c.FindKeyed(ctx, "apifyindeed", Keys{ApifyIndeed: "wrong"}, Query{Keywords: "x"}); err == nil || !strings.Contains(err.Error(), ErrKeyRefused.Error()) {
		t.Fatalf("refused token: %v", err)
	}
}
