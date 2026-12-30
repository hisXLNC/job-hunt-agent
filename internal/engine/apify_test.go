package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Saving an Apify token only checks it (free); the person's Test runs the
// scraper for real, and a source that answered says Working.
func TestApifyTestRunsARealSearch(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	var mu sync.Mutex
	runs, checks := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer apify-token-1" {
			w.WriteHeader(401)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/v2/users/me":
			checks++
			io.WriteString(w, `{"data":{"id":"u1"}}`)
		case r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/v2/acts/"):
			runs++
			io.WriteString(w, `{"data":{"id":"run1","status":"RUNNING","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/actor-runs/run1":
			io.WriteString(w, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/datasets/ds1/items":
			io.WriteString(w, `[{"title":"Tax Technology Manager","link":"https://ca.linkedin.com/jobs/view/4012345678","companyName":"Maple Bank","location":"Toronto, Ontario, Canada","descriptionText":"Own the tax engine.","postedAt":"`+time.Now().AddDate(0, 0, -2).Format("2006-01-02")+`"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	e.Src.Base["apify"] = srv.URL
	ctx := context.Background()

	if _, err := e.SetSource(ctx, "apify", SourceKeyInput{Key: "apify-token-1", On: on(true)}); err != nil {
		t.Fatal(err)
	}
	if runs != 0 || checks != 1 {
		t.Fatalf("saving ran the scraper %d times and checked the token %d times", runs, checks)
	}
	n, err := e.TestSource(ctx, "apify")
	if err != nil || n != 1 || runs != 1 {
		t.Fatalf("Test: %d postings, %v, %d runs", n, err, runs)
	}
	for _, m := range e.MoreSources() {
		if m.ID == "apify" && m.State != "working" {
			t.Fatalf("after a Test that found postings, LinkedIn through Apify is %q (%s)", m.State, m.Note)
		}
	}
}

// Indeed through Apify uses the token saved for LinkedIn through Apify when
// none is typed, only once its own card is saved, and Remove takes only its own.
func TestApifyIndeedBorrowsTheToken(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	var mu sync.Mutex
	var ran []string
	var asked map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer apify-token-1" {
			w.WriteHeader(401)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/v2/users/me":
			io.WriteString(w, `{"data":{"id":"u1"}}`)
		case r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/v2/acts/"):
			ran = append(ran, r.URL.Path)
			b, _ := io.ReadAll(r.Body)
			json.Unmarshal(b, &asked)
			io.WriteString(w, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/actor-runs/run1":
			io.WriteString(w, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/datasets/ds1/items":
			io.WriteString(w, `[{"id":"a1b2c3d4e5f60718","title":"Tax Technology Manager","companyDetails":{"name":"Maple Bank"},"formattedLocation":"Toronto, ON","jobDescription":"Own the tax engine.","pubDate":`+fmt.Sprint(time.Now().AddDate(0, 0, -2).UnixMilli())+`}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	e.Src.Base["apify"] = srv.URL
	ctx := context.Background()
	row := func(id string) MoreSource {
		for _, m := range e.MoreSources() {
			if m.ID == id {
				return m
			}
		}
		t.Fatalf("no row for %s", id)
		return MoreSource{}
	}

	if _, err := e.SetSource(ctx, "apify", SourceKeyInput{Key: "apify-token-1", On: on(true)}); err != nil {
		t.Fatal(err)
	}
	if row("apifyindeed").HasKey {
		t.Fatal("saving LinkedIn's token switched Indeed through Apify on by itself")
	}
	if _, err := e.SetSource(ctx, "apifyindeed", SourceKeyInput{On: on(true)}); err != nil {
		t.Fatal(err)
	}
	if !row("apifyindeed").HasKey || len(ran) != 0 {
		t.Fatalf("after saving its card with no token typed: has key %v, %d runs", row("apifyindeed").HasKey, len(ran))
	}
	n, err := e.TestSource(ctx, "apifyindeed")
	if err != nil || n != 1 || len(ran) != 1 || ran[0] != "/v2/acts/curious_coder~indeed-scraper/runs" {
		t.Fatalf("Test: %d postings, %v, ran %v", n, err, ran)
	}
	// What the scraper is asked: the country as Indeed's sites name it, the town, ten postings.
	if c, _ := asked["country"].(string); len(c) != 2 || c != strings.ToLower(c) || asked["location"] == "" || asked["query"] == "" || asked["count"] != float64(10) {
		t.Fatalf("the scraper was asked %v", asked)
	}
	if m := row("apifyindeed"); m.State != "working" {
		t.Fatalf("after a Test that found a posting it is %q (%s)", m.State, m.Note)
	}
	if err := e.ForgetSource("apifyindeed"); err != nil {
		t.Fatal(err)
	}
	if row("apifyindeed").HasKey || !row("apify").HasKey {
		t.Fatal("Remove took the wrong token")
	}
}
