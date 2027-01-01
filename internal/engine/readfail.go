package engine

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// ---- roles Claude could not read --------------------------------------------------------
//
// A role whose reading failed stays unread, and the program looks for unread
// roles every half minute. Asked again each time, one posting Claude cannot
// answer about would be sent to it thousands of times a day. So a failed role
// waits, longer each time, and after a few days is handed to the person
// unscored. When everything is failing, reading as a whole waits instead.

const (
	readFailKey = "readfails"
	readRestKey = "readrest"
	// readInRow is how many readings may fail one after the other before
	// Job Hunt takes it that the next would too.
	readInRow = 5
)

// readWaits is how long a role is left alone after each failed reading. One
// more failure after the last of them and it is kept unscored.
var readWaits = []time.Duration{10 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour, 24 * time.Hour}

// readRests is how long all reading waits after readInRow failures in a row,
// and after each time that happens again with nothing read in between.
var readRests = []time.Duration{5 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour}

// While nothing can be read, a role is hardly to blame for its own failure:
// one counts against it at most this often.
const readBlame = 10 * time.Hour

var errNoCV = errors.New("add a CV first")

// readFail is a role whose reading failed: how often, and until when it waits.
type readFail struct {
	N     int   `json:"n"`
	Until int64 `json:"until"`
	At    int64 `json:"at"` // when it last counted
	// How often its posting gave no text to read, and since when.
	NoText  int   `json:"no_text,omitempty"`
	NoTextS int64 `json:"no_text_since,omitempty"`
}

type readRest struct {
	N     int   `json:"n"`
	Until int64 `json:"until"`
}

// noTextWaits is how long a role is left alone each time its posting's text
// could not be fetched.
var noTextWaits = []time.Duration{10 * time.Minute, 2 * time.Hour, 8 * time.Hour, 12 * time.Hour}

// noTextMost is how long a role waits for its text when nobody answers at
// all: the computer may be offline, which says nothing about the posting.
const noTextMost = 3 * 24 * time.Hour

// noText notes that a role's posting gave no text, and says whether to give
// up on it. heard is whether its site answered.
func (e *Engine) noText(id int64, heard bool) (giveUp bool) {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	m, now := e.readFails(), e.Now()
	f := m[id]
	if f.NoTextS == 0 {
		f.NoTextS = now.Unix()
	}
	f.NoText++
	if f.NoText >= 3 && (heard || now.Unix()-f.NoTextS >= int64(noTextMost/time.Second)) {
		delete(m, id)
		e.S.Set(readFailKey, m)
		return true
	}
	if f.At == 0 {
		f.At = now.Unix()
	}
	f.Until = now.Add(noTextWaits[min(f.NoText, len(noTextWaits))-1]).Unix()
	m[id] = f
	e.S.Set(readFailKey, m)
	return false
}

func (e *Engine) readFails() map[int64]readFail {
	m := map[int64]readFail{}
	e.S.Get(readFailKey, &m)
	return m
}

// readResting says whether all reading waits because nothing could be read.
func (e *Engine) readResting() bool {
	var r readRest
	e.S.Get(readRestKey, &r)
	return e.Now().Unix() < r.Until
}

// readFresh forgets every wait, for when the person changes how Claude is
// reached or asks for the reading themselves.
func (e *Engine) readFresh() {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	e.S.Set(readRestKey, readRest{})
	if m := e.readFails(); len(m) > 0 {
		for id, f := range m {
			f.Until = 0
			m[id] = f
		}
		e.S.Set(readFailKey, m)
	}
}

// readFailed notes that a role could not be read. After the last try it is
// kept, unscored, for the person to open.
func (e *Engine) readFailed(id int64, why error) {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	m, now := e.readFails(), e.Now()
	f := m[id]
	var all readRest
	e.S.Get(readRestKey, &all)
	if all.N == 0 || now.Unix()-f.At >= int64(readBlame/time.Second) {
		f.N, f.At = f.N+1, now.Unix()
	}
	if f.N <= len(readWaits) {
		// None is counted yet for a role that only waited for its text until now.
		f.Until = now.Add(readWaits[max(f.N, 1)-1]).Unix()
		if all.N > 0 {
			f.Until = now.Add(readWaits[0]).Unix() // the rest of all reading is the wait
		}
		m[id] = f
		trace.Log("search", "role %d could not be read, try %d of %d: %v", id, f.N, len(readWaits)+1, why)
	} else {
		delete(m, id)
		if r, err := e.S.Role(id); err == nil && r.Stage == "new" && r.Closed == "" {
			e.S.SetReading(id, -1, r.Band, brain.Reading{Summary: "Claude couldn't read this posting after several tries, so it has no score. Open the posting to read it yourself."})
			e.S.Advance(id, "found")
			trace.Log("search", "role %d is kept unscored after %d tries: %v", id, f.N, why)
		}
	}
	// Roles closed or read some other way since are not kept in the book.
	for id, f := range m {
		if now.Unix()-f.At > 14*86400 {
			delete(m, id)
		}
	}
	e.S.Set(readFailKey, m)
}

// readWorked notes that a role was read: Claude is answering, so what waited
// because nothing worked need not wait any longer.
func (e *Engine) readWorked(id int64) {
	e.failMu.Lock()
	defer e.failMu.Unlock()
	m := e.readFails()
	_, was := m[id]
	delete(m, id)
	var r readRest
	if e.S.Get(readRestKey, &r); r.N > 0 {
		e.S.Set(readRestKey, readRest{})
		for id, f := range m {
			f.Until = 0
			m[id] = f
		}
		was = true
	}
	if was {
		e.S.Set(readFailKey, m)
	}
}

// restReading makes all reading wait: the last few roles all failed.
func (e *Engine) restReading(last error) {
	e.failMu.Lock()
	var r readRest
	e.S.Get(readRestKey, &r)
	wait := readRests[min(r.N, len(readRests)-1)]
	e.S.Set(readRestKey, readRest{N: r.N + 1, Until: e.Now().Add(wait).Unix()})
	e.failMu.Unlock()
	trace.Log("search", "reading rests for %s after %d failures in a row", wait, readInRow)
	e.problem("Reading new roles", fmt.Errorf("several in a row failed (%s). Job Hunt waits a while before it tries again", strings.TrimSpace(clipText(last.Error(), 200))))
}

// unreadDue lists the roles waiting to be read that are not being left alone
// after a failure, freshest first; at most most of them, 0 for all.
func (e *Engine) unreadDue(most int) []int64 {
	fails, now := e.readFails(), e.Now().Unix()
	limit := 0
	if most > 0 {
		limit = most + len(fails) // however many wait, they do not crowd out the others
	}
	roles, _, _ := e.S.Roles(store.RoleFilter{Stages: []string{"new"}, Sort: "age", Limit: limit})
	var ids []int64
	for _, r := range roles {
		if fails[r.ID].Until > now {
			continue
		}
		if ids = append(ids, r.ID); len(ids) == most {
			break
		}
	}
	return ids
}

// unreadCount is how many roles could be read right now.
func (e *Engine) unreadCount() int {
	n := e.S.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new' AND closed = ''`)
	if n == 0 {
		return 0
	}
	now := e.Now().Unix()
	var waiting []string
	for id, f := range e.readFails() {
		if f.Until > now {
			waiting = append(waiting, strconv.FormatInt(id, 10))
		}
	}
	if len(waiting) == 0 {
		return n
	}
	return n - e.S.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new' AND closed = '' AND id IN (`+strings.Join(waiting, ",")+`)`)
}

// readDown reads what is unread until nothing more can be read now.
func (e *Engine) readDown(ctx context.Context) {
	for n := e.unreadCount(); ctx.Err() == nil && n > 0 && !e.readResting(); {
		e.ReadUnread(ctx)
		left := e.unreadCount()
		if left >= n {
			return
		}
		n = left
	}
}
