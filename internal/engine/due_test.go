package engine

import (
	"testing"
	"time"
)

// The clock moves on while the loop works. A full search that is due has to
// start even when a second passes between one look at the clock and the next.
func TestFullSearchDueAcrossASecond(t *testing.T) {
	e, _ := newEngine(t)
	clock := time.Date(2026, 12, 22, 12, 33, 23, 990e6, time.Local)
	e.Now = func() time.Time {
		at := clock
		clock = clock.Add(20 * time.Millisecond)
		return at
	}
	morning := time.Date(2026, 12, 22, 7, 0, 14, 0, time.Local).Unix()
	e.S.Set("search", SearchState{LastFull: morning, LastFast: clock.Add(-30 * time.Minute).Unix()})
	if got := e.dueSearch(e.Now()); got != "full" {
		t.Fatalf("the 12:30 search is due, got %q", got)
	}
	e.S.Set("search", SearchState{LastFull: clock.Unix(), LastFast: clock.Add(-30 * time.Minute).Unix()})
	if got := e.dueSearch(e.Now()); got != "fast" {
		t.Errorf("after the full search a quick check is due, got %q", got)
	}
	e.S.Set("search", SearchState{LastFull: clock.Unix(), LastFast: clock.Unix()})
	if got := e.dueSearch(e.Now()); got != "" {
		t.Errorf("nothing is due straight after a search, got %q", got)
	}
}
