package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

// Faults a review of the whole program found on 1 January 2027.

// offline is a computer without internet.
type offline struct{}

func (offline) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("no route to host")}
}

// A posting's site that can't be reached says nothing about the posting: a
// minute and a half without internet used to give up on every waiting role.
func TestWithoutInternetRolesWaitForTheirText(t *testing.T) {
	e, rd, now := readingEngine(t, 0)
	rd.answer = func(string) error { return nil }
	e.Src.HTTP = &http.Client{Transport: offline{}}
	co, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme Corp"})
	for i := range 10 {
		e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Title: fmt.Sprintf("Tax Technology Manager %d.", i), Source: "page", Key: fmt.Sprint("page:", i), URL: "https://jobs.example.com/x", Stage: "new"})
	}
	pass := func(d time.Duration) {
		for end := now.Add(d); now.Before(end); *now = now.Add(time.Minute) {
			if e.unreadCount() > 0 && !e.readResting() {
				e.ReadUnread(context.Background())
			}
		}
	}
	unread := func() int { return e.S.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new'`) }
	pass(24 * time.Hour)
	if n := unread(); n != 10 {
		t.Fatalf("%d roles still wait after a day offline, want all 10", n)
	}
	// It does come to an end.
	pass(4 * 24 * time.Hour)
	if n := unread(); n != 0 {
		t.Errorf("%d roles are still tried after five days", n)
	}
	if rd.count() != 0 || len(e.readFails()) != 0 {
		t.Errorf("asked Claude %d times, left behind %v", rd.count(), e.readFails())
	}
}

func TestTheTimeOfAnInterviewIsReadInItsOwnZone(t *testing.T) {
	toronto, _ := time.LoadLocation("America/Toronto")
	for name, c := range map[string]struct {
		when, zone string
		want       string // in Toronto; "" when nothing is booked
		says       string
	}{
		"Pacific":           {"2027-02-10T14:00", "America/Los_Angeles", "17:00", "The message says 14:00 in its own time zone, which is 17:00 for you"},
		"short name":        {"2027-02-10T14:00", "PT", "17:00", "17:00 for you"},
		"offset":            {"2027-02-10T14:00", "-08:00", "17:00", "17:00 for you"},
		"in the time":       {"2027-02-10T14:00:00-08:00", "", "17:00", "17:00 for you"},
		"the person's own":  {"2027-02-10T14:00", "America/Toronto", "14:00", "Check the time against the message"},
		"none named":        {"2027-02-10T14:00", "", "14:00", "names no time zone"},
		"one nobody knows":  {"2027-02-10T14:00", "Mars/Olympus", "14:00", "names no time zone"},
		"passed over there": {"2027-01-04T08:00", "Asia/Tokyo", "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			e, _ := newEngine(t)
			co := setUp(t, e)
			e.Now = func() time.Time { return time.Date(2027, 1, 4, 9, 0, 0, 0, toronto) }
			id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "z:1", Source: "manual", Title: "Tax Lead", Stage: "interview"})
			r, _ := e.S.Role(id)
			e.bookFromMail(r, c.when, c.zone, "")
			talks, _ := e.S.TalksForRole(id)
			if c.want == "" {
				if len(talks) != 0 {
					t.Errorf("booked in the past: %v", talks)
				}
				return
			}
			if len(talks) != 1 || time.Unix(talks[0].At, 0).In(toronto).Format("15:04") != c.want {
				t.Fatalf("got %+v, want %s", talks, c.want)
			}
			said, _ := e.Notices()
			b, _ := json.Marshal(said)
			if !strings.Contains(string(b), c.says) {
				t.Errorf("the notice doesn't say %q: %s", c.says, b)
			}
		})
	}
}

// Writing the pack takes minutes; the time corrected meanwhile stands.
func TestPreparingAnInterviewKeepsWhatChanged(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	at := e.Now().Add(48 * time.Hour).Unix()
	id, err := e.S.AddTalk(store.Talk{Kind: "interview", Title: "Interview", At: at, Minutes: 30})
	if err != nil {
		t.Fatal(err)
	}
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		x, _ := e.S.Talk(id)
		x.At, x.Notes = at+7200, "Bring the numbers"
		e.S.SaveTalk(x)
		return demo.Do(ctx, r)
	})
	if err := e.PrepTalk(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if x, _ := e.S.Talk(id); x.At != at+7200 || x.Notes == "" || len(x.Prep) < 10 {
		t.Errorf("what the person changed is gone, or the pack is: %+v", x)
	}
}

// A stage picked by mistake and put back keeps the day they applied.
func TestAStagePutBackKeepsTheDayApplied(t *testing.T) {
	e, _ := newEngine(t)
	co := setUp(t, e)
	id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "s:1", Source: "manual", Title: "Tax Lead", Stage: "found"})
	day := e.Now().AddDate(0, 0, -12).Unix()
	e.markApplied(id, "", day)
	if r, _ := e.S.Role(id); r.AppliedAt != day {
		t.Fatalf("applied at %d, want the day of the confirmation, %d", r.AppliedAt, day)
	}
	e.S.SetStage(id, "ready")
	if r, _ := e.S.Role(id); r.AppliedAt != 0 {
		t.Error("not applied to now")
	}
	e.S.SetStage(id, "interview")
	if r, _ := e.S.Role(id); r.AppliedAt != day {
		t.Errorf("applied at %d, want %d as before", r.AppliedAt, day)
	}
}

// Work Claude gives no usable answer for is not asked for without end.
func TestWeeklyWorkIsTriedAFewTimes(t *testing.T) {
	e, _ := newEngine(t)
	now := time.Now()
	e.Now = func() time.Time { return now }
	for range 10 {
		e.tried("career", &llm.LimitError{Msg: "out"})
		e.tried("career", &llm.AuthError{Msg: "signed out", SignedOut: true})
	}
	n := 0
	for ; n < 10 && e.triesLeft("career"); n++ {
		e.tried("career", errors.New("no routes"))
	}
	if n != weekTries {
		t.Errorf("tried %d times, want %d", n, weekTries)
	}
	now = now.AddDate(0, 0, 8)
	if !e.triesLeft("career") {
		t.Error("the next week starts afresh")
	}
}

func TestMeetingsThatRepeat(t *testing.T) {
	loc, _ := time.LoadLocation("America/Toronto")
	cal := func(events ...string) []OwnEvent {
		text := "BEGIN:VCALENDAR\r\n"
		for _, ev := range events {
			text += "BEGIN:VEVENT\r\n" + strings.ReplaceAll(ev, "\n", "\r\n") + "\r\nEND:VEVENT\r\n"
		}
		out, err := ParseCalendar([]byte(text+"END:VCALENDAR\r\n"), time.Date(2027, 1, 1, 0, 0, 0, 0, loc), time.Date(2027, 4, 1, 0, 0, 0, 0, loc), loc)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	days := func(list []OwnEvent) string {
		var s []string
		for _, ev := range list {
			s = append(s, time.Unix(ev.Start, 0).In(loc).Format("2 Jan 15:04"))
		}
		return strings.Join(s, ", ")
	}
	weekly := "UID:a\nDTSTART;TZID=America/Toronto:20270104T100000\nDTEND;TZID=America/Toronto:20270104T110000\nRRULE:FREQ=WEEKLY;COUNT=4\nSUMMARY:Team"
	for name, c := range map[string]struct {
		events []string
		want   string
	}{
		"one moved": {[]string{weekly, "UID:a\nRECURRENCE-ID;TZID=America/Toronto:20270111T100000\nDTSTART;TZID=America/Toronto:20270112T150000\nDTEND;TZID=America/Toronto:20270112T160000"},
			"4 Jan 10:00, 12 Jan 15:00, 18 Jan 10:00, 25 Jan 10:00"},
		"one cancelled": {[]string{weekly, "UID:a\nRECURRENCE-ID;TZID=America/Toronto:20270118T100000\nDTSTART;TZID=America/Toronto:20270118T100000\nSTATUS:CANCELLED"},
			"4 Jan 10:00, 11 Jan 10:00, 25 Jan 10:00"},
		"second Tuesday": {[]string{"UID:b\nDTSTART;TZID=America/Toronto:20270112T090000\nRRULE:FREQ=MONTHLY;BYDAY=2TU"}, "12 Jan 09:00, 9 Feb 09:00, 9 Mar 09:00"},
		"last Friday":    {[]string{"UID:c\nDTSTART;TZID=America/Toronto:20270129T090000\nRRULE:FREQ=MONTHLY;BYDAY=-1FR"}, "29 Jan 09:00, 26 Feb 09:00, 26 Mar 09:00"},
		"by position":    {[]string{"UID:d\nDTSTART;TZID=America/Toronto:20270112T090000\nRRULE:FREQ=MONTHLY;BYDAY=TU;BYSETPOS=2;COUNT=2"}, "12 Jan 09:00, 9 Feb 09:00"},
		"Outlook's zone": {[]string{"UID:e\nDTSTART;TZID=Pacific Standard Time:20270112T090000"}, "12 Jan 12:00"},
	} {
		if got := days(cal(c.events...)); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

func TestPayIsReadAsItIsMeant(t *testing.T) {
	for pay, want := range map[string]int{
		"$1,200 a week":                        62400,
		"CAD 2,500 bi-weekly":                  65000,
		"$2,600 every two weeks":               67600,
		"$3,000 semi-monthly":                  72000,
		"$300 a day":                           69000,
		"$450 daily":                           103500,
		"$22.50 an hour":                       46800,
		"$45 an hour, 40 hours a week":         93600,
		"$38 - $42, 5 days a week":             87360,
		"$95,000 annually, 40 hours per week":  95000,
		"$90\u00a0000 \u2013 $110\u202f000":    110000,
		"$6,000 a month":                       72000,
		"CAD 600 to 900 a year":                900,
		"$85,000 a year, paid weekly":          85000,
		"$120,000 per year, Monday to Friday.": 120000,
	} {
		if got := PayPerYear(pay); got != want {
			t.Errorf("%s: %d a year, want %d", pay, got, want)
		}
	}
	p := store.Profile{Country: "Canada", PayFloor: 100000}
	if payBelow(p, "CAD 600 to 900 a year") {
		t.Error("a slip in the posting is not a wage below the floor")
	}
	if !payBelow(p, "CAD 60,000 a year") || !payBelow(p, "$900 a week") {
		t.Error("pay under the floor is")
	}
	for text, want := range map[string]string{
		"Salary review on 2026-06-12, compensation to be agreed.": "",
		"Pay rate ref 06-12 for this role. Salary is good.":       "",
		"The salary is $90\u00a0000 a year.":                      "$90 000 a year",
		"Hourly rate: 40 - 55 for this post":                      "40 - 55",
	} {
		if got := PayFromText(text); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

// Roles the person applied to are rebuilt from the CV they went out with.
func TestACVRolesWentOutWithIsKept(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	ctx := context.Background()
	cvs, _ := e.S.CVs()
	first := cvs[0]
	co, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme Corp"})
	id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "cv:1", Source: "manual", Title: "Tax Lead", Stage: "found"})
	e.S.SetReading(id, 80, "level", brain.Reading{CVID: first.ID, Fit: 80})
	e.markApplied(id, "", 0)

	if _, err := e.ReplaceCV(ctx, first.ID, "new.txt", []byte(testCV+"\nCertified Public Accountant\n")); err != nil {
		t.Fatal(err)
	}
	if was, _ := e.S.CV(first.ID); was.Text != first.Text || was.Aside == 0 {
		t.Errorf("the CV the role went out with was changed: aside %d", was.Aside)
	}
	now := e.CVInUse(first.ID)
	in, err := e.S.CV(now)
	if err != nil || now == first.ID || in.Name != first.Name || !strings.Contains(in.Text, "Certified Public Accountant") {
		t.Fatalf("the new file is in use under the same name: %d %q %v", now, in.Name, err)
	}

	// Removed: kept aside too, and it can come back beside the others.
	r2, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "cv:2", Source: "manual", Title: "Tax Manager", Stage: "found"})
	e.S.SetReading(r2, 80, "level", brain.Reading{CVID: now, Fit: 80})
	e.markApplied(r2, "", 0)
	other, _, err := e.AddCV(ctx, "Second CV.txt", []byte(testCV))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.RemoveCV(now); err != nil {
		t.Fatal(err)
	}
	if _, err := e.CVModel(now); err != nil {
		t.Errorf("the role that went out with it can't be rebuilt: %v", err)
	}
	if list, _ := e.S.CVs(); len(list) != 1 || list[0].ID != other.ID {
		t.Errorf("in use after removing: %d", len(list))
	}
	if _, err := e.UseCVAgain(now); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.S.CVs(); len(list) != 2 {
		t.Errorf("putting it back set the other aside: %d in use", len(list))
	}
}

// A board is downloaded whole only when it changed, and one that asks for a
// rest gets it.
func TestBoardsAreAskedOnlyForWhatChanged(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	now := time.Date(2027, 1, 4, 10, 0, 0, 0, time.Local)
	e.Now = func() time.Time { return now }
	whole, same, status := 0, 0, 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != 200 {
			w.Header().Set("Retry-After", "7200")
			w.WriteHeader(status)
			return
		}
		w.Header().Set("ETag", `W/"one"`)
		if r.Header.Get("If-None-Match") == `W/"one"` {
			same++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		whole++
		fmt.Fprint(w, `{"jobs":[{"id":1,"title":"Tax Technology Manager","absolute_url":"https://example.com/1","location":{"name":"Toronto"},"content":"Lead."}]}`)
	}))
	defer srv.Close()
	e.Src.Base = map[string]string{"greenhouse": srv.URL}
	c := store.Company{Name: "Acme Corp", BoardKind: "greenhouse", BoardToken: "acme"}
	p := e.S.Profile()
	watch := sources.OnlyChanged(context.Background())
	if posts, err := e.listBoard(watch, c, p); err != nil || len(posts) != 1 {
		t.Fatalf("the first look: %v %v", posts, err)
	}
	for range 3 {
		if _, err := e.listBoard(watch, c, p); !errors.Is(err, sources.ErrUnchanged) {
			t.Fatalf("nothing changed: %v", err)
		}
	}
	// A full search goes through the board whatever it says.
	if posts, err := e.listBoard(context.Background(), c, p); err != nil || len(posts) != 1 {
		t.Fatalf("a full search: %v %v", posts, err)
	}
	if whole != 2 || same != 3 {
		t.Errorf("downloaded %d times and spared %d, want 2 and 3", whole, same)
	}
	status = 429
	if _, err := e.listBoard(watch, c, p); err == nil {
		t.Fatal("refused")
	}
	status, whole = 200, 0
	now = now.Add(110 * time.Minute)
	if _, err := e.listBoard(context.Background(), c, p); err == nil || whole != 0 {
		t.Error("asked again before the rest it wanted was over")
	}
	now = now.Add(15 * time.Minute)
	if _, err := e.listBoard(context.Background(), c, p); err != nil {
		t.Errorf("after the rest: %v", err)
	}
}

// The boards are watched in the hours chosen for the quick check.
func TestTheWatchKeepsTheQuickChecksHours(t *testing.T) {
	e, _ := newEngine(t)
	at := func(h int) time.Time { return time.Date(2027, 1, 4, h, 0, 0, 0, time.Local) }
	sc := e.Schedule()
	sc.FastMinutes, sc.From, sc.To = 20, 7, 22
	e.S.Set("schedule", sc)
	if e.watchDue(at(3)) {
		t.Error("at three in the morning")
	}
	if !e.watchDue(at(9)) || e.watchDue(at(9).Add(5*time.Minute)) || !e.watchDue(at(9).Add(11*time.Minute)) {
		t.Error("every ten minutes by day")
	}
	sc.FastMinutes = 0
	e.S.Set("schedule", sc)
	if e.watchDue(at(12)) {
		t.Error("the quick check is off")
	}
}

// A copy that couldn't be made is said, and is not counted as made.
func TestACopyThatFailsIsTriedAgain(t *testing.T) {
	dir := t.TempDir()
	e := fileEngine(t, dir)
	os.WriteFile(filepath.Join(dir, "backups"), []byte("in the way"), 0o600)
	e.keepCopy()
	if e.S.GetInt("chore:backup") != 0 {
		t.Error("counted as made")
	}
	if list, _ := e.Notices(); !slices.ContainsFunc(list, func(n Notice) bool { return strings.Contains(n.Title, "couldn't save a copy") }) {
		t.Errorf("not said: %+v", list)
	}
	os.Remove(filepath.Join(dir, "backups"))
	e.keepCopy()
	if e.S.GetInt("chore:backup") == 0 || len(e.Copies()) != 1 {
		t.Error("the next try works")
	}
}

// A saved copy is needed most when the data itself is broken.
func TestACopyGoesInPlaceOfDamagedData(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "jobhunt.db")
	e := fileEngine(t, dir)
	e.S.AddFact("Kept in the copy", "you")
	saved, err := e.Backup()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.StageRestore(filepath.Base(saved), ""); err != nil {
		t.Fatal(err)
	}
	e.S.Close()
	broken := []byte(strings.Repeat("this is not a database ", 400))
	if err := os.WriteFile(db, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	out := ApplyStagedRestore(dir, db, time.Now())
	if out == nil || out.Error != "" {
		t.Fatalf("refused: %+v", out)
	}
	if got, _ := os.ReadFile(out.Saved); string(got) != string(broken) {
		t.Error("the damaged file is kept as it was")
	}
	s, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if facts, _ := s.Facts(); len(facts) != 1 {
		t.Errorf("the copy isn't in place: %v", facts)
	}
}

// What only piles up is cleared: old and failed calls, folders nothing reads.
func TestOldRecordsAreCleared(t *testing.T) {
	dir := t.TempDir()
	e := fileEngine(t, dir)
	now := e.Now()
	log := func(days int, err string) {
		e.S.LogCall(store.Call{At: now.AddDate(0, 0, -days).Unix(), Task: "read_role", Error: err})
	}
	log(1, "")
	log(1, "signed out")
	log(30, "")
	log(30, "signed out")
	log(120, "")
	e.S.Set("readtries:7", 2)
	os.MkdirAll(filepath.Join(dir, "logos"), 0o700)
	os.MkdirAll(filepath.Join(dir, "logos3"), 0o700)
	e.tidyData()
	if n := e.S.Count(`SELECT COUNT(*) FROM llm_calls`); n != 3 {
		t.Errorf("%d calls left, want 3", n)
	}
	if e.S.GetInt("readtries:7") != 0 {
		t.Error("an old mark is left")
	}
	if _, err := os.Stat(filepath.Join(dir, "logos")); err == nil {
		t.Error("the unused pictures are left")
	}
	if _, err := os.Stat(filepath.Join(dir, "logos3")); err != nil {
		t.Error("the logos in use are gone")
	}
}

// An installer that can't do its work isn't fetched and run every half hour.
func TestAnUpdateThatDoesntGoInWaitsLongerEachTime(t *testing.T) {
	e, _ := newEngine(t)
	now := time.Now()
	e.Now = func() time.Time { return now }
	n := 0
	for end := now.Add(7 * 24 * time.Hour); now.Before(end); now = now.Add(30 * time.Minute) {
		if !e.updateHeld("99.1.0") {
			e.countUpdate("99.1.0")
			n++
		}
	}
	if n > 6 {
		t.Errorf("run %d times in a week", n)
	}
	if e.updateHeld("99.1.1") {
		t.Error("the next version is a new start")
	}
}

// Muted while its board was being looked for: it stays muted.
func TestLookingForABoardKeepsAMute(t *testing.T) {
	e, _ := newEngine(t)
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Initech", State: "following"})
	was, _ := e.S.Company(c.ID)
	if err := e.MuteEmployer(c.ID); err != nil {
		t.Fatal(err)
	}
	was.BoardKind, was.BoardToken = "lever", "initech"
	if err := e.saveBoard(was); err != nil {
		t.Fatal(err)
	}
	if now, _ := e.S.Company(c.ID); now.State != "muted" || now.BoardToken != "initech" {
		t.Errorf("%s %s", now.State, now.BoardToken)
	}
}

// The spreadsheet has every role, the oldest applications included.
func TestTheSpreadsheetHasEveryRole(t *testing.T) {
	e := fileEngine(t, t.TempDir())
	co, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme Corp"})
	const n = 20050
	db, err := sql.Open("sqlite", e.S.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < ?)
		INSERT INTO roles(company_id, key, title, stage, first_seen_at, last_seen_at, stage_at) SELECT ?, 'many:'||i, 'Tax Lead', 'found', i, i, i FROM c`, n, co.ID); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := e.WriteRolesCSV(&b); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(b.String(), "\n"); got != n+1 {
		t.Errorf("%d lines, want %d", got, n+1)
	}
}
