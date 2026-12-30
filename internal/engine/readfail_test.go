package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

// reader is an engine whose reading of roles goes through answer; everything
// else is answered by the stand-in. asked lists the titles read, in order.
type reader struct {
	mu     sync.Mutex
	asked  []string
	answer func(title string) error // nil error: read as usual
}

func (r *reader) count() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.asked) }

func readingEngine(t *testing.T, roles int) (*Engine, *reader, *time.Time) {
	t.Helper()
	e, _ := newEngine(t)
	co := setUp(t, e)
	now := time.Now()
	e.Now = func() time.Time { return now }
	p := e.S.Profile()
	p.MayPrepare = "ask" // only the reading matters here
	e.S.SaveProfile(p)
	addUnread(t, e, co, 0, roles)
	rd := &reader{}
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task != "read_role" {
			return demo.Do(ctx, r)
		}
		title := ""
		for i := range 100 {
			if t := fmt.Sprintf("Tax Technology Manager %d.", i); strings.Contains(r.Prompt, t) {
				title = t
			}
		}
		rd.mu.Lock()
		rd.asked = append(rd.asked, title)
		answer := rd.answer
		rd.mu.Unlock()
		if err := answer(title); err != nil {
			return llm.Response{}, err
		}
		return demo.Do(ctx, r)
	})
	return e, rd, &now
}

func addUnread(t *testing.T, e *Engine, co store.Company, from, n int) {
	t.Helper()
	for i := from; i < from+n; i++ {
		if _, err := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Title: fmt.Sprintf("Tax Technology Manager %d.", i), Location: "Toronto, ON",
			Source: "greenhouse", Key: fmt.Sprint("k", i), URL: fmt.Sprint("https://example.com/", i), Stage: "new", Description: goodAd + goodAd}); err != nil {
			t.Fatal(err)
		}
	}
}

var errOdd = errors.New("Claude Code stopped: error_max_structured_output_retries")

// A role Claude cannot answer about used to be sent again every half minute,
// for good: thousands of requests a day for nothing. It is left alone longer
// each time and then handed to the person, while the others are read.
func TestAFailingRoleIsNotReadForEver(t *testing.T) {
	e, rd, now := readingEngine(t, 3)
	bad := "Tax Technology Manager 1."
	rd.answer = func(title string) error {
		if title == bad {
			return errOdd
		}
		return nil
	}
	pass := func() {
		if e.unreadCount() > 0 && !e.readResting() {
			e.ReadUnread(context.Background())
		}
	}
	// Four days of the program looking every half minute.
	for end := now.Add(4 * 24 * time.Hour); now.Before(end); *now = now.Add(30 * time.Second) {
		pass()
	}
	tries := 0
	for _, a := range rd.asked {
		if a == bad {
			tries++
		}
	}
	if want := len(readWaits) + 1; tries != want {
		t.Errorf("the failing role was read %d times in four days, want %d", tries, want)
	}
	if len(rd.asked) != tries+2 {
		t.Errorf("the other two are read once each: %v", rd.asked)
	}
	roles, _, _ := e.S.Roles(store.RoleFilter{Sort: "age"})
	for _, r := range roles {
		if r.Title == bad && (r.Stage != "found" || r.Fit >= 0 || r.Closed != "") {
			t.Errorf("a role that can't be read is kept, unscored: %s, fit %d, closed %q", r.Stage, r.Fit, r.Closed)
		}
		if r.Title != bad && r.Fit < 0 {
			t.Errorf("%s was not read", r.Title)
		}
	}
	if m := e.readFails(); len(m) != 0 {
		t.Errorf("nothing left to remember: %v", m)
	}
}

// When every reading fails, the first few are enough to know: the rest are
// not sent, and all of it waits. The moment one works, the others follow.
func TestReadingRestsWhenEverythingFails(t *testing.T) {
	e, rd, now := readingEngine(t, 40)
	rd.answer = func(string) error { return errOdd }
	e.ReadUnread(context.Background())
	if n := rd.count(); n < readInRow || n > readInRow+4 { // the other readers finish what they had taken
		t.Fatalf("read %d roles when each one fails, want about %d", n, readInRow)
	}
	if !e.readResting() {
		t.Fatal("reading should rest")
	}
	before := rd.count()
	e.ReadUnread(context.Background())
	if rd.count() != before {
		t.Fatal("read while resting")
	}
	// A day of it all failing, looked at every half minute.
	for end := now.Add(24 * time.Hour); now.Before(end); *now = now.Add(30 * time.Second) {
		if e.unreadCount() > 0 && !e.readResting() {
			e.ReadUnread(context.Background())
		}
	}
	if n := rd.count(); n > 200 {
		t.Errorf("%d requests in a day when nothing works", n)
	}
	if n := e.S.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new' AND closed = ''`); n != 40 {
		t.Errorf("only %d of 40 roles still wait to be read: a day without Claude is not their fault", n)
	}
	// Claude is back: once the rest is over everything is read.
	rd.mu.Lock()
	rd.answer = func(string) error { return nil }
	rd.mu.Unlock()
	*now = now.Add(2 * time.Hour)
	for range 3 {
		e.ReadUnread(context.Background())
	}
	if n := e.S.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new' AND closed = ''`); n != 0 {
		t.Errorf("%d roles still unread after Claude came back", n)
	}
	if e.readResting() {
		t.Error("still resting after a role was read")
	}
}

// Asking for it, or connecting Claude another way, ends the wait.
func TestReadingStartsAgainWhenAsked(t *testing.T) {
	for name, ask := range map[string]func(e *Engine){
		"resume":  func(e *Engine) { e.Resume("") },
		"search":  func(e *Engine) { e.Resume("search") },
		"another": func(e *Engine) { e.SetLLM(LLMSettings{Engine: "demo"}) },
	} {
		e, rd, _ := readingEngine(t, 8)
		rd.answer = func(string) error { return errOdd }
		e.ReadUnread(context.Background())
		if !e.readResting() || e.unreadCount() == 8 {
			t.Fatalf("%s: should be waiting", name)
		}
		ask(e)
		if e.readResting() || e.unreadCount() != 8 {
			t.Errorf("%s: still waiting: resting %v, %d to read", name, e.readResting(), e.unreadCount())
		}
	}
}

// Out of usage with more roles than readers: the pass ends. It used to wait
// for a reader that had already left, and nothing was searched or read again
// until Job Hunt was restarted.
func TestReadingEndsWhenThePlanRunsOut(t *testing.T) {
	for name, stop := range map[string]error{
		"limit":  &llm.LimitError{Msg: "out of usage"},
		"signin": &llm.AuthError{Msg: "not signed in"},
	} {
		e, rd, _ := readingEngine(t, 30)
		// All three readers are told at the same moment.
		var gate sync.WaitGroup
		gate.Add(3)
		rd.answer = func(string) error { gate.Done(); gate.Wait(); return stop }
		done := make(chan struct{})
		go func() { e.ReadUnread(context.Background()); close(done) }()
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			t.Fatalf("%s: reading never ended", name)
		}
		if n := e.unreadCount(); n != 30 {
			t.Errorf("%s: %d roles wait for the next pass, want all 30: running out is not the roles' fault", name, n)
		}
	}
}

// A posting whose text could not be fetched says nothing about Claude.
func TestNoTextIsNoSignOfClaude(t *testing.T) {
	e, rd, _ := readingEngine(t, 0)
	rd.answer = func(string) error { return nil }
	co, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme Corp"})
	id, err := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Title: "Tax Technology Manager 1.", Source: "page", Key: "x", Stage: "new", Description: "short"})
	if err != nil {
		t.Fatal(err)
	}
	e.S.Set(readRestKey, readRest{N: 2})
	e.ReadUnread(context.Background())
	var r readRest
	e.S.Get(readRestKey, &r)
	if r.N != 2 {
		t.Error("a posting without text must not end the wait")
	}
	if role, _ := e.S.Role(id); role.Stage != "new" {
		t.Errorf("it is tried again: %s", role.Stage)
	}
}

// Without a CV there is nothing to read against: nothing is fetched or asked.
func TestNoReadingWithoutACV(t *testing.T) {
	e, rd, _ := readingEngine(t, 5)
	rd.answer = func(string) error { return nil }
	cvs, _ := e.S.CVs()
	for _, c := range cvs {
		e.S.DeleteCV(c.ID)
	}
	e.ReadUnread(context.Background())
	if rd.count() != 0 || len(e.readFails()) != 0 {
		t.Errorf("asked %d times, %d roles blamed", rd.count(), len(e.readFails()))
	}
	if !stopsWork(errNoCV) {
		t.Error("a missing CV is missing for every role")
	}
}

// Budget mode keeps the reading for the night. A computer that slept through
// it reads all of it on waking, not the first sixty and the rest a night later.
func TestBudgetModeReadsAllThatWaited(t *testing.T) {
	e, rd, _ := readingEngine(t, 90)
	rd.answer = func(string) error { return nil }
	e.readDown(context.Background())
	if n := e.unreadCount(); n != 0 {
		t.Errorf("%d left for another night", n)
	}
}
