package engine

import (
	"testing"
	"time"
)

// Under "While Job Hunt is working", only the long jobs the person waits on
// keep the computer awake: the quick checks every few minutes would otherwise
// stop it from ever sleeping.
func TestOnlyLongWorkKeepsTheComputerAwake(t *testing.T) {
	e, _ := newEngine(t)
	now := time.Now()
	add := func(name, doing string, started time.Time) {
		e.mu.Lock()
		e.jobs[name] = &task{name: name, doing: doing, started: started}
		e.mu.Unlock()
	}
	clear := func() {
		e.mu.Lock()
		e.jobs = map[string]*task{}
		e.mu.Unlock()
	}
	for _, c := range []struct {
		name, doing string
		started     time.Time
		awake       bool
	}{
		{"search", "Checking for postings under an hour old", now, false},
		{"mail", "Checking your inbox", now, false},
		{"watch", "Checking the employers you follow for new postings", now, false},
		{"mail", "", now, false},
		{"search", "Searching every source", now, true},
		{"prepare:12", "Preparing your documents", now, true},
		{"chases", "Writing your follow-ups", now, true},
		{"thanks:3", "Writing a thank-you", now, true},
		{"prep:3", "Preparing you for a conversation", now, true},
		{"update", "Installing version 1", now, true},
		{"search", "Searching every source", now.Add(-3 * time.Hour), false},
	} {
		clear()
		add(c.name, c.doing, c.started)
		if got := e.holdsAwake(now); got != c.awake {
			t.Errorf("%s (%q, started %s ago): awake %v, want %v", c.name, c.doing, now.Sub(c.started).Round(time.Minute), got, c.awake)
		}
	}
	clear()
	add("search", "Checking for postings under an hour old", now)
	e.mu.Lock()
	e.preps[7] = true
	e.mu.Unlock()
	if !e.holdsAwake(now) {
		t.Error("a quick check that is writing documents lets the computer sleep")
	}
	clear()
	add("read", "Reading new roles", now)
	if !e.holdsAwake(now) {
		t.Error("reading new roles lets the computer sleep while it writes documents")
	}
}
