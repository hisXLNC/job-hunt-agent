package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"jobhunt/internal/store"
)

func TestApifyPace(t *testing.T) {
	for _, tc := range []struct {
		spent, gone float64
		quick       time.Duration
		full        bool
	}{
		{0, 0, time.Hour, true}, {12, 0.69, time.Hour, true}, {15, 0.4, 2 * time.Hour, true}, {18, 0.4, 4 * time.Hour, true},
		{20, 0.3, 0, true}, {24.9, 1, time.Hour, true}, {25, 0.9, 0, false}, {30, 1, 0, false},
	} {
		if q, f := apifyPace(tc.spent, 25, tc.gone); q != tc.quick || f != tc.full {
			t.Errorf("$%v spent, %v of the month gone: every %v, full %v; want %v, %v", tc.spent, tc.gone, q, f, tc.quick, tc.full)
		}
	}
}

// apifyWorld is a stand-in for Apify: what was spent, and every run asked for.
type apifyWorld struct {
	mu    sync.Mutex
	spent float64
	mute  bool // it will not say what was spent
	runs  []apifyRunAsked
	from  time.Time // Apify's month; none = fifteen days either side of now
	cost  func(path string) float64
}

type apifyRunAsked struct {
	path string
	in   map[string]any
}

func (w *apifyWorld) take() []apifyRunAsked {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := w.runs
	w.runs = nil
	return out
}

func apifyStandIn(t *testing.T, e *Engine) *apifyWorld {
	t.Helper()
	w := &apifyWorld{}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		switch {
		case r.URL.Path == "/v2/users/me":
			io.WriteString(rw, `{"data":{"id":"u1"}}`)
		case r.URL.Path == "/v2/users/me/limits" && !w.mute:
			from := w.from
			if from.IsZero() {
				from = time.Now().AddDate(0, 0, -15)
			}
			fmt.Fprintf(rw, `{"data":{"monthlyUsageCycle":{"startAt":%q,"endAt":%q},"limits":{"maxMonthlyUsageUsd":300},"current":{"monthlyUsageUsd":%v}}}`,
				from.UTC().Format(time.RFC3339), from.AddDate(0, 0, 30).UTC().Format(time.RFC3339), w.spent)
		case r.Method == "POST":
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			w.runs = append(w.runs, apifyRunAsked{r.URL.Path, in})
			most, _ := strconv.ParseFloat(r.URL.Query().Get("maxTotalChargeUsd"), 64)
			if most <= 0 || most > 1 {
				t.Errorf("a run without a ceiling on its cost: %s", r.URL)
			}
			if w.cost != nil {
				w.spent += min(w.cost(r.URL.Path), most)
			}
			io.WriteString(rw, `{"data":{"id":"run1","status":"SUCCEEDED","defaultDatasetId":"ds1"}}`)
		case r.URL.Path == "/v2/datasets/ds1/items":
			io.WriteString(rw, `[]`)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)
	e.Src.Base["apify"] = srv.URL
	return w
}

// A quick check asks LinkedIn through Apify for every title in one run, each
// only since it was last asked for, and never past what the month allows.
func TestQuickChecksAskApify(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	w := apifyStandIn(t, e)
	ctx := context.Background()
	at := time.Now()
	e.Now = func() time.Time { return at }
	for _, id := range []string{"apify", "apifyindeed"} {
		if _, err := e.SetSource(ctx, id, SourceKeyInput{Key: "apify-token-1", On: on(true)}); err != nil {
			t.Fatal(err)
		}
	}
	p := e.S.Profile()
	titles := titlesAt(p.Titles.All(), searchedPlaces(p))
	check := func(kind string, within time.Duration) (linkedin, indeed []map[string]any, stats RunStats) {
		t.Helper()
		stats = RunStats{Kind: kind, ByPlace: map[string][2]int{}, ClearedBy: map[string]int{}}
		var fresh []int64
		e.searchKeyed(ctx, kind, p, within, &stats, &fresh, func(string, int, int) {})
		for _, r := range w.take() {
			if strings.Contains(r.path, "linkedin") {
				linkedin = append(linkedin, r.in)
			} else {
				indeed = append(indeed, r.in)
			}
		}
		return
	}
	// The very first one, as a search asks it: a few hours back, never a day
	// for every title at once.
	li, in, _ := check("fast", 26*time.Hour)
	for _, r := range li {
		for _, u := range r["urls"].([]any) {
			if !strings.Contains(u.(string), "f_TPR=r21600") {
				t.Fatalf("the first quick check looked back too far: %s", u)
			}
		}
	}
	if len(li) != 1 || len(li[0]["urls"].([]any)) != len(titles) || li[0]["limitPerSource"] != float64(100) {
		t.Fatalf("LinkedIn was not asked for all %d titles in one run: %v", len(titles), li)
	}
	if len(in) != min(3, len(titles)) {
		t.Fatalf("Indeed was asked for %d titles", len(in))
	}
	at = at.Add(20 * time.Minute)
	if li, in, _ := check("fast", 0); len(li)+len(in) != 0 {
		t.Fatal("asked again within the hour")
	}
	at = at.Add(50 * time.Minute)
	li, _, _ = check("fast", 0)
	if len(li) != 1 {
		t.Fatalf("not asked an hour later: %d runs", len(li))
	}
	// 70 minutes since the last time, and half an hour over.
	for _, u := range li[0]["urls"].([]any) {
		if !strings.Contains(u.(string), "f_TPR=r6000") {
			t.Fatalf("looked back too far or not far enough: %s", u)
		}
	}
	// The first full search looks as far back as it was told, one title at a
	// time; the next only since the quick check between them.
	at = at.Add(time.Hour)
	li, _, _ = check("full", 26*time.Hour)
	if len(li) == 0 || !strings.Contains(li[0]["urls"].([]any)[0].(string), "f_TPR=r93600") {
		t.Fatalf("first full search: %v", li)
	}
	for range 3 { // round to every title
		check("full", 26*time.Hour)
	}
	at = at.Add(3 * time.Hour)
	check("fast", 26*time.Hour)
	at = at.Add(time.Hour)
	li, _, _ = check("full", 26*time.Hour)
	if len(li) == 0 || len(li[0]["urls"].([]any)) != 1 || !strings.Contains(li[0]["urls"].([]any)[0].(string), "f_TPR=r10800") {
		t.Fatalf("full search: %v", li)
	}
	// Told to look a week back, it does.
	li, _, _ = check("full", 7*24*time.Hour)
	if len(li) == 0 || !strings.Contains(li[0]["urls"].([]any)[0].(string), "f_TPR=r604800") {
		t.Fatalf("a week back: %v", li)
	}

	// Well ahead of the month: quick checks stop, and full searches wait too.
	w.spent = 24
	at = at.Add(3 * time.Hour)
	if li, in, _ := check("fast", 0); len(li)+len(in) != 0 {
		t.Fatal("a quick check spent on though the month's money was nearly gone")
	}
	if li, in, stats := check("full", 26*time.Hour); len(li)+len(in) != 0 || !strings.Contains(fmt.Sprint(stats), "lasts until") {
		t.Fatalf("a full search spent on though the month's money was nearly gone, or didn't say why not: %+v", stats)
	}
	// A little room: fewer titles.
	w.spent = 15.05 // the clock is nine hours on by now
	if li, _, _ := check("full", 26*time.Hour); len(li) == 0 || len(li) > 3 {
		t.Fatalf("with room for two or three titles, %d were asked", len(li))
	}
	// At the limit nothing is asked, and the search says so.
	w.spent = 25
	li, in, stats := check("full", 26*time.Hour)
	if len(li)+len(in) != 0 {
		t.Fatal("went past the limit")
	}
	said, _ := json.Marshal(stats)
	if !strings.Contains(string(said), "$25 a month you allow") {
		t.Fatalf("nothing said about the limit: %s", said)
	}
	// A higher limit, set on either card, holds for both.
	month := 60.0
	if _, err := e.SetSource(ctx, "apifyindeed", SourceKeyInput{On: on(true), Month: &month}); err != nil {
		t.Fatal(err)
	}
	for _, m := range e.MoreSources() {
		if m.ID == "apify" && (m.Month != 60 || m.Spent != 25 || !strings.Contains(m.SpentS, "$25.00 used")) {
			t.Fatalf("the card: %+v", m)
		}
	}
	// Apify will not say what was spent: quick checks leave it alone.
	w.mute = true
	at = at.Add(24 * time.Hour)
	if li, in, _ := check("fast", 0); len(li)+len(in) != 0 {
		t.Fatal("a quick check spent without knowing what was spent")
	}
}

// Three full searches a day and quick checks between them stay inside the
// limit, and go on to the month's end, whatever the scrapers charge.
func TestApifyLastsTheMonth(t *testing.T) {
	for _, tc := range []struct {
		name             string
		linkedin, indeed float64
		feed             bool
	}{{"usual", 0.088, 0.0015, false}, {"free plan", 0.18, 0.003, false}, {"with the feed", 0.088, 0.0015, true}} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := newEngine(t)
			setUp(t, e)
			w := apifyStandIn(t, e)
			ctx := context.Background()
			at := time.Now()
			e.Now = func() time.Time { return at }
			w.from = at
			w.cost = func(path string) float64 {
				switch {
				case strings.Contains(path, "linkedin"):
					return tc.linkedin
				case strings.Contains(path, "career-site"):
					return 0.6
				}
				return tc.indeed
			}
			month := 19.0
			ids := []string{"apify", "apifyindeed"}
			if tc.feed {
				ids = append(ids, "careerfeed")
			}
			for _, id := range ids {
				if _, err := e.SetSource(ctx, id, SourceKeyInput{Key: "apify-token-1", On: on(true), Month: &month}); err != nil {
					t.Fatal(err)
				}
			}
			dry, feeds := 0, 0
			for day := range 30 {
				linkedin := 0
				for hour := range 24 {
					at = w.from.Add(time.Duration(day*24+hour) * time.Hour)
					kind := "fast"
					if hour == 7 || hour == 12 || hour == 17 {
						kind = "full"
					}
					stats := RunStats{Kind: kind, ByPlace: map[string][2]int{}, ClearedBy: map[string]int{}}
					var fresh []int64
					e.searchKeyed(ctx, kind, e.S.Profile(), 26*time.Hour, &stats, &fresh, func(string, int, int) {})
				}
				for _, r := range w.take() {
					if strings.Contains(r.path, "linkedin") {
						linkedin++
					} else if strings.Contains(r.path, "career-site") {
						feeds++
					}
				}
				if linkedin == 0 {
					dry++
				}
			}
			t.Logf("$%.2f spent, %d days without LinkedIn, the feed read %d times", w.spent, dry, feeds)
			if w.spent > month || w.spent < month*0.8 {
				t.Errorf("$%.2f of $%.0f spent", w.spent, month)
			}
			if dry > 12 || !tc.feed && dry > 6 {
				t.Errorf("%d days without LinkedIn", dry)
			}
			if tc.feed && feeds < 6 {
				t.Errorf("the feed was read %d times", feeds)
			}
		})
	}
}

// The feed of employers' career sites is off until saved, and asked once a day.
func TestCareerFeedOnceADay(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	w := apifyStandIn(t, e)
	ctx := context.Background()
	at := time.Now()
	e.Now = func() time.Time { return at }
	if _, err := e.SetSource(ctx, "apify", SourceKeyInput{Key: "apify-token-1", On: on(true)}); err != nil {
		t.Fatal(err)
	}
	search := func(kind string) (feed []map[string]any) {
		stats := RunStats{Kind: kind, ByPlace: map[string][2]int{}, ClearedBy: map[string]int{}}
		var fresh []int64
		e.searchKeyed(ctx, kind, e.S.Profile(), 26*time.Hour, &stats, &fresh, func(string, int, int) {})
		for _, r := range w.take() {
			if strings.Contains(r.path, "career-site") {
				feed = append(feed, r.in)
			}
		}
		return
	}
	if len(search("full")) != 0 {
		t.Fatal("the feed was asked before it was switched on")
	}
	if _, err := e.SetSource(ctx, "careerfeed", SourceKeyInput{On: on(true)}); err != nil {
		t.Fatal(err)
	}
	if len(search("fast")) != 0 {
		t.Fatal("a quick check asked the feed")
	}
	got := search("full")
	if len(got) != 1 || got[0]["limit"] != float64(50) || got[0]["timeRange"] != "7d" || len(got[0]["titleSearch"].([]any)) < 2 || len(got[0]["locationSearch"].([]any)) == 0 {
		t.Fatalf("the feed was asked %v", got)
	}
	at = at.Add(5 * time.Hour)
	if len(search("full")) != 0 {
		t.Fatal("asked twice in a day")
	}
	at = at.Add(19 * time.Hour)
	if got := search("full"); len(got) != 1 || got[0]["timeRange"] != "24h" {
		t.Fatalf("the next day: %v", got)
	}
}

// A quick check reads a few Workday boards and careers pages, longest unread first.
func TestSlowBoardsTakeTurns(t *testing.T) {
	e, _ := newEngine(t)
	now := time.Now()
	var all []store.Company
	for i := int64(1); i <= 9; i++ {
		all = append(all, store.Company{ID: i, BoardKind: map[bool]string{true: "workday", false: "page"}[i%2 == 0]})
	}
	all = append(all, store.Company{ID: 10, BoardKind: "greenhouse"})
	read := func(quick bool) map[int64]bool {
		m := e.slowBoards(all, quick, now)
		for id := range m {
			e.slowBoardRead(id, now)
		}
		return m
	}
	first := read(true)
	now = now.Add(20 * time.Minute)
	second := read(true)
	if len(first) != slowMost || len(second) != 3 {
		t.Fatalf("read %d, then %d", len(first), len(second))
	}
	for id := range second {
		if first[id] {
			t.Fatal("one was read twice within the hour")
		}
	}
	now = now.Add(20 * time.Minute)
	if n := len(read(true)); n != 0 {
		t.Fatalf("%d read again too soon", n)
	}
	if n := len(read(false)); n != 9 {
		t.Fatalf("a full search read %d of 9", n)
	}
}

// Progress says which sources led to applications and interviews.
func TestSourcesThatLedToInterviews(t *testing.T) {
	e, _ := newEngine(t)
	c := setUp(t, e)
	add := func(key, source, stage string) int64 {
		id, err := e.S.AddRole(store.Role{CompanyID: c.ID, Key: key, Source: source, Title: "Tax Manager " + key, Applicants: -1})
		if err != nil {
			t.Fatal(err)
		}
		e.S.SetStage(id, stage)
		return id
	}
	both := add("a", "linkedin", "interview")
	e.S.SeenThrough(both, "indeed")
	add("b", "linkedin", "applied")
	got := map[string][2]int{}
	for _, o := range e.Insights(30).Overlap {
		got[o.Label] = [2]int{o.Sent, o.Talks}
	}
	if got["LinkedIn"] != [2]int{2, 1} || got["Indeed"] != [2]int{1, 1} {
		t.Fatalf("applied and interviews: %v", got)
	}
}

// A quick check in the morning doesn't stand in for the night before it: the
// full search still looks all the way back.
func TestQuickCheckLeavesTheNightToTheFullSearch(t *testing.T) {
	now := time.Now()
	ti := titleAt{Title: "Tax Manager", At: where{Town: "Toronto"}}
	last := map[string]int64{lastKey(ti): now.Add(-14 * time.Hour).Unix()}
	if w := apifyWithin("fast", ti, last, now, 26*time.Hour); w != 6*time.Hour {
		t.Fatalf("the quick check looked back %v", w)
	}
	last[quickKey(ti)] = now.Unix()
	if w := apifyWithin("full", ti, last, now, 26*time.Hour).Round(time.Minute); w != 16*time.Hour {
		t.Fatalf("the full search looked back %v", w)
	}
}
