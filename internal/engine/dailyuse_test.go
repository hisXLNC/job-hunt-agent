package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

// used puts n requests to Claude on record at a moment.
func used(e *Engine, at time.Time, n int, task, engine, errText string) {
	for range n {
		e.S.LogCall(store.Call{At: at.Unix(), Task: task, Engine: engine, Error: errText})
	}
}

func noon(t *testing.T, e *Engine) time.Time {
	t.Helper()
	n := time.Now()
	now := time.Date(n.Year(), n.Month(), n.Day(), 12, 0, 0, 0, time.Local)
	e.Now = func() time.Time { return now }
	return now
}

func toldAbout(e *Engine, title string) int {
	n := 0
	list, _ := e.Notices()
	for _, x := range list {
		if x.Title == title {
			n++
		}
	}
	return n
}

// At the day's limit, what Job Hunt starts by itself stops until midnight;
// what the person asks for goes on, up to twice the limit.
func TestTheDaysLimitStopsWhatRunsByItself(t *testing.T) {
	e, rd, _ := readingEngine(t, 30)
	rd.answer = func(string) error { return nil }
	now := noon(t, e)
	set := e.LLM()
	was := e.callsToday() // the setting up asked a few things
	set.DailyCalls = was + 10
	if err := e.SetLLM(set); err != nil {
		t.Fatal(err)
	}
	twice := fmt.Sprintf("%d times", 2*set.DailyCalls)
	e.S.Set("notices", noticeBook{})
	run := func(start func(string, string, func(context.Context) error) bool) {
		t.Helper()
		if !start("read", "Reading new roles", func(ctx context.Context) error { e.ReadUnread(ctx); return nil }) {
			t.Fatal("did not start")
		}
		for e.Busy("read") {
			time.Sleep(5 * time.Millisecond)
		}
	}
	run(e.goItself)
	if n := rd.count(); n < 10 || n > 12 { // up to three are under way when it is reached
		t.Fatalf("read %d roles with a limit of 10", n)
	}
	first := rd.count()
	run(e.goItself)
	if rd.count() != first {
		t.Fatal("went on by itself after the limit")
	}
	if !e.doneForToday() || !e.Claude().Done || !e.Claude().OK {
		t.Errorf("state: %+v", e.Claude())
	}
	if left := e.unreadCount(); left != 30-first {
		t.Errorf("%d roles left to read, want %d: none may be lost or marked failed", left, 30-first)
	}
	// The person is told once, not once for each job that stopped.
	e.watchUse(now)
	e.watchUse(now.Add(time.Hour))
	if list, _ := e.Notices(); len(list) != 1 || toldAbout(e, "Today's limit for Claude is reached") != 1 {
		t.Errorf("notices: %+v", list)
	}
	// Asked for by the person: goes on, but ends too.
	run(e.Go)
	if n := rd.count(); n < was+20 || n > was+22 {
		t.Errorf("read %d roles; what is asked for ends at twice the limit", n)
	}
	_, _, err := e.ReadRole(context.Background(), e.unreadDue(1)[0])
	var lim *llm.LimitError
	if !errors.As(err, &lim) || lim.Quiet || !strings.Contains(lim.Msg, twice) {
		t.Errorf("got %v", err)
	}
	if rest, _, _ := e.meter.Resting(); rest {
		t.Error("a limit of the person's own must not count as Claude being out of usage")
	}
	// A new day.
	e.Now = func() time.Time { return now.Add(13 * time.Hour) }
	if e.doneForToday() {
		t.Error("still at the limit after midnight")
	}
	// No limit.
	e.Now = func() time.Time { return now }
	set.DailyCalls = -1
	e.SetLLM(set)
	if e.doneForToday() || e.Claude().DailyCalls != 0 {
		t.Error("no limit still limits")
	}
}

func TestTheUsualLimit(t *testing.T) {
	for _, c := range []struct {
		set         LLMSettings
		limit, show int
	}{
		{LLMSettings{Engine: "claude-code"}, usualCalls, usualCalls},
		{LLMSettings{Engine: "api", DailyCalls: 50}, 50, 50},
		{LLMSettings{Engine: "claude-code", DailyCalls: -1}, 0, 0},
		{LLMSettings{Engine: "demo"}, 0, usualCalls},
	} {
		if c.set.callsLimit() != c.limit || c.set.callsSetting() != c.show {
			t.Errorf("%+v: %d, shown %d", c.set, c.set.callsLimit(), c.set.callsSetting())
		}
	}
}

// Far more requests than on an ordinary day are remarked on once; another
// AI's don't count, and one runaway day doesn't make the next look ordinary.
func TestAJumpInRequestsIsTold(t *testing.T) {
	const jump, failing = "Claude is asked far more than usual today", "Many requests to Claude fail today"
	e, _ := newEngine(t)
	set := e.LLM()
	set.Engine, set.DailyCalls = "demo", 5000
	e.SetLLM(set)
	now := noon(t, e)
	day := func(n int) time.Time { return now.AddDate(0, 0, -n) }
	used(e, day(1), 40, "read_role", "claude-code", "")
	used(e, day(2), 50, "read_role", "claude-code", "")
	used(e, now, 300, "read_role", "other-ai", "")
	used(e, now.Add(-time.Minute), 130, "read_role", "claude-code", "")
	e.watchUse(now)
	if toldAbout(e, jump) != 0 {
		t.Fatal("two days are too few to know what is ordinary")
	}
	used(e, day(5), 2000, "read_role", "claude-code", "")
	e.watchUse(now)
	if toldAbout(e, jump) != 0 {
		t.Fatal("130 is not three times the ordinary 50")
	}
	used(e, now, 40, "mail", "claude-code", "")
	e.watchUse(now)
	e.watchUse(now)
	if toldAbout(e, jump) != 1 {
		t.Fatalf("told %d times", toldAbout(e, jump))
	}
	list, _ := e.Notices()
	if want := "170 requests so far, 130 of them for reading roles. An ordinary day is about 50."; !strings.HasPrefix(list[0].Text, want) {
		t.Errorf("said %q", list[0].Text)
	}
	if toldAbout(e, failing) != 0 {
		t.Error("nothing failed")
	}
	used(e, now, 200, "mail", "claude-code", "Claude Code: odd")
	e.watchUse(now)
	e.watchUse(now)
	if toldAbout(e, failing) != 1 {
		t.Errorf("failing requests told %d times", toldAbout(e, failing))
	}
}

// The websites the free ways could not find are asked about once a day at
// most, after the free ways have had their turn, and not at the day's limit.
func TestWebsitesAreAskedAboutOnceADay(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	now := noon(t, e)
	for _, k := range []string{"boards", "backup", "mail", "results", "leads", "career", "cvredo", "update"} {
		e.S.Set("chore:"+k, now.AddDate(0, 0, 3).Unix()) // the other chores are not the matter here
	}
	stand := brain.StandIn()
	var asked atomic.Int32
	e.Sample = llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		if req.Task == "employer_sites" {
			asked.Add(1)
			if !byItself(ctx) {
				t.Error("counted as asked for by the person")
			}
		}
		return stand.Do(ctx, req)
	})
	lost := func(name string) {
		c, _, _ := e.S.UpsertCompany(store.Company{Name: name, State: "following"})
		os.MkdirAll(filepath.Join(e.Dir, "logos3"), 0o700)
		os.WriteFile(filepath.Join(e.Dir, "logos3", fmt.Sprint(c.ID)), nil, 0o600)
	}
	run := func(at time.Time) int {
		e.Now = func() time.Time { return at }
		e.chores(at)
		for e.Busy("sites") {
			time.Sleep(5 * time.Millisecond)
		}
		return int(asked.Load())
	}
	lost("Quietwater Holdings")
	e.FetchLogos = true
	e.logosFrom.Store(now.Unix())
	if n := run(now.Add(time.Minute)); n != 0 {
		t.Fatal("asked before the free ways had their turn")
	}
	set := e.LLM()
	set.DailyCalls = 1
	e.SetLLM(set)
	if n := run(now.Add(time.Hour)); n != 0 {
		t.Fatal("asked at the day's limit")
	}
	set.DailyCalls = -1
	e.SetLLM(set)
	if n := run(now.Add(time.Hour)); n != 1 {
		t.Fatalf("asked %d times", n)
	}
	lost("Zyxwv Quarterly Partners")
	if n := run(now.Add(2 * time.Hour)); n != 1 {
		t.Fatalf("asked %d times in a day", n)
	}
	if n := run(now.Add(26 * time.Hour)); n != 2 {
		t.Fatalf("asked %d times in two days", n)
	}
	if n := run(now.Add(52 * time.Hour)); n != 2 {
		t.Fatal("asked with nobody left to ask about")
	}
}
