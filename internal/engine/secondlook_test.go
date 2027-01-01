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
	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

// What a second look through the program found. Each of these went wrong once.

// A role that only waited for its text, and then failed while all reading was
// resting, took the whole program down, at every start.
func TestARoleThatWaitedForItsTextCanFail(t *testing.T) {
	e, rd, now := readingEngine(t, 1)
	rd.answer = func(string) error { return errOdd }
	id := e.unreadDue(5)[0]
	e.noText(id, false)
	e.S.Set(readRestKey, readRest{N: 1})
	*now = now.Add(11 * time.Minute)
	e.ReadUnread(context.Background())
	if rd.count() != 1 {
		t.Fatalf("asked %d times, want once", rd.count())
	}
	if f := e.readFails()[id]; f.Until <= now.Unix() {
		t.Errorf("it is left alone for a while: %+v", f)
	}
}

// A fault while one role is read stops that reading, not the program.
func TestAFaultWhileReadingStaysThere(t *testing.T) {
	e, rd, _ := readingEngine(t, 3)
	rd.answer = func(title string) error {
		if strings.HasSuffix(title, " 1.") {
			panic("made up")
		}
		return nil
	}
	e.ReadUnread(context.Background())
	if left := e.unreadDue(5); len(left) != 0 || rd.count() != 3 {
		t.Errorf("asked %d times, %d due", rd.count(), len(left))
	}
	if n := len(e.readFails()); n != 1 {
		t.Errorf("%d in the book of failures, want the one", n)
	}
}

func oldMail(days int) (int, string, time.Time) {
	return 1, mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks), time.Now().AddDate(0, 0, -days)
}

// A message older than two days that could not be read the first time was never
// listed again. So was all that a stopped look back had not come to.
func TestAnOldMessageIsTriedAgain(t *testing.T) {
	uid, text, sent := oldMail(10)
	e, im, _, roleID := mailEngine(t, map[int]string{uid: text})
	im.sent = map[int]time.Time{uid: sent}
	mailReader(e, func(s string, try int) error {
		if try == 1 {
			return errors.New("odd")
		}
		return nil
	})
	e.S.Set("mail", gmailSet())
	for range 2 {
		if err := e.CheckMail(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if r, _ := e.S.Role(roleID); r.Stage != "interview" {
		t.Errorf("the interview request was lost: the role is at %s", r.Stage)
	}
	if e.MailSet().LastAt == 0 {
		t.Error("the next check starts from today")
	}
}

func TestAStoppedLookBackIsNotDone(t *testing.T) {
	msgs := map[int]string{}
	sent := map[int]time.Time{}
	for uid := 1; uid <= 60; uid++ {
		msgs[uid] = mailWith(fmt.Sprint("n", uid, "@shoes.example"), `"Shoes" <deals@shoes.example>`, "Sale", "x")
		sent[uid] = time.Now().AddDate(0, 0, -9)
	}
	_, msgs[59], sent[59] = oldMail(8)
	e, im, _, roleID := mailEngine(t, msgs)
	im.sent = sent
	e.S.Set("mail", gmailSet())
	ctx, stop := context.WithCancel(context.Background())
	dial := e.mailDial
	e.mailDial = dial
	go func() {
		for { // stopped once the first fifty have been gone through
			im.mu.Lock()
			n := strings.Count(strings.Join(im.log, "\n"), "HEADER.FIELDS")
			im.mu.Unlock()
			if n > 0 {
				stop()
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	e.CheckMail(ctx)
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r, _ := e.S.Role(roleID); r.Stage != "interview" {
		t.Errorf("what came later in the look back was never seen: the role is at %s", r.Stage)
	}
}

// "X sent you a message", from before the person's own note, is no answer to it.
func TestAnEarlierMessageIsNoAnswerToALaterNote(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	p, _, _ := e.S.AddPerson(store.Person{Name: "Dana Hill", Kind: "contact"})
	n, _ := e.S.AddNote(store.Note{PersonID: p, Channel: "linkedin", Purpose: "intro", Body: "Hi"})
	if err := e.NoteSent(n); err != nil {
		t.Fatal(err)
	}
	e.matchMail("LinkedIn", "messages@linkedin.com", "Dana Hill sent you a message", e.Now().AddDate(0, 0, -10).Unix())
	if got, _ := e.S.Note(n); got.State != "sent" {
		t.Errorf("a message from ten days before made it %s", got.State)
	}
	e.matchMail("LinkedIn", "messages@linkedin.com", "Dana Hill sent you a message", e.Now().Unix())
	if got, _ := e.S.Note(n); got.State != "replied" {
		t.Errorf("one that came after it leaves it %s", got.State)
	}
}

// Claude is told the day a message was sent: "Thursday" counts from there.
func TestClaudeIsToldWhenAMessageCame(t *testing.T) {
	e, _, _, _ := mailEngine(t, map[int]string{
		1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
	})
	prompt := ""
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task == "mail" {
			prompt = r.Prompt
		}
		return demo.Do(ctx, r)
	})
	e.S.Set("mail", gmailSet())
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC).In(e.Now().Location()).Format("Sent: Monday 2 January 2006, 15:04"); !strings.Contains(prompt, want) {
		t.Errorf("not told %q:\n%s", want, prompt)
	}
}

// One whose text never came is shown: it may be anything.
func TestAMessageWithoutItsTextIsShown(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	m := store.Mail{MsgID: "n@acme.example", FromName: "Acme Corp", FromAddr: "no-reply@acme.example", Subject: "Acme Corp: next steps", At: e.Now().Unix()}
	for range mailTries {
		e.mailUnread(m, errors.New("the mail service didn't give its text"))
	}
	if _, total, _ := e.S.Mails(store.MailFilter{State: "new"}); total != 1 {
		t.Errorf("%d under Replies, want it there", total)
	}
}

func TestAPastedMessageCanBePastedAgain(t *testing.T) {
	e, _, _, roleID := mailEngine(t, nil)
	paste := func() (int64, error) {
		return e.PasteMail(context.Background(), "Dana <dana@acme.example>", interviewSubject, danaAsks, roleID)
	}
	id, err := paste()
	if err != nil || id == 0 {
		t.Fatal(id, err)
	}
	if _, err := paste(); err == nil {
		t.Error("the same one twice")
	}
	e.S.DeleteMail(id)
	if _, err := paste(); err != nil {
		t.Errorf("removed, and pasted again: %v", err)
	}
}

// Filed while Claude was away, read later, labelled at the check after that.
// And what the person marked as done while it was being read stays done.
func TestAMessageReadLaterGetsItsLabel(t *testing.T) {
	e, im, _, _ := mailEngine(t, map[int]string{
		1: mailWith("b@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, "Acme Corp: your application", "Thank you for applying to Acme Corp."),
		2: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
	})
	away := true
	var second int64
	mailReader(e, func(s string, _ int) error {
		if away {
			return &llm.LimitError{Msg: "out of usage"}
		}
		if s == interviewSubject {
			m, _ := e.S.Mail(second)
			m.State = "done"
			e.S.SaveMail(m)
		}
		return nil
	})
	set := gmailSet()
	set.Labels = true
	e.S.Set("mail", set)
	check := func() {
		t.Helper()
		if err := e.CheckMail(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	check()
	for _, m := range func() []store.Mail { l, _, _ := e.S.Mails(store.MailFilter{}); return l }() {
		if m.Subject == interviewSubject {
			second = m.ID
		}
	}
	if len(im.copied) != 0 {
		t.Fatalf("labelled before it was read: %v", im.copied)
	}
	away = false
	e.meter.Wake()
	check()
	im.mu.Lock()
	got := fmt.Sprint(im.copied[labelApplied])
	im.mu.Unlock()
	if got != "[1 2]" && got != "[2 1]" {
		t.Errorf("labelled %s, want both", got)
	}
	if m, _ := e.S.Mail(second); m.State != "done" || m.Kind != "interview" {
		t.Errorf("%s, %s", m.State, m.Kind)
	}
	check()
	im.mu.Lock()
	defer im.mu.Unlock()
	if n := len(im.copied[labelApplied]); n != 2 {
		t.Errorf("labelled %d times, want once each", n)
	}
}

// The wrong file, then the right one while the first is still being read.
func TestTheCVPickedLastIsTheOneInUse(t *testing.T) {
	for _, slowFirst := range []bool{true, false} {
		e, _ := newEngine(t)
		co := setUp(t, e)
		cvs, _ := e.S.CVs()
		first := cvs[0].ID
		r, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "cv:1", Source: "manual", Title: "Tax Lead", Stage: "found"})
		e.S.SetReading(r, 80, "level", brain.Reading{CVID: first, Fit: 80})
		e.markApplied(r, "", 0)

		demo := brain.StandIn()
		wrongIn, goOn := make(chan bool), make(chan bool)
		e.Sample = llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
			if strings.Contains(req.Prompt, "Wrong File Ltd") {
				wrongIn <- true
				<-goOn
			}
			return demo.Do(ctx, req)
		})
		var wg sync.WaitGroup
		var wrongErr, rightErr error
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, wrongErr = e.ReplaceCV(context.Background(), first, "wrong.txt", []byte(testCV+"\nWrong File Ltd\n"))
		}()
		<-wrongIn
		if slowFirst {
			_, rightErr = e.ReplaceCV(context.Background(), first, "right.txt", []byte(testCV+"\nRight File Ltd\n"))
			goOn <- true
			wg.Wait()
		} else {
			e.cvMu.Lock()
			e.cvPicked[first]++ // the second file was picked, and is still being read
			e.cvMu.Unlock()
			goOn <- true
			wg.Wait()
			_, rightErr = e.ReplaceCV(context.Background(), first, "right.txt", []byte(testCV+"\nRight File Ltd\n"))
		}
		if wrongErr == nil || rightErr != nil {
			t.Errorf("slow first %v: wrong %v, right %v", slowFirst, wrongErr, rightErr)
		}
		cvs, _ = e.S.CVs()
		if len(cvs) != 1 || cvs[0].Filename != "right.txt" {
			t.Errorf("slow first %v: in use %+v", slowFirst, cvs)
		}
	}
}

// Nothing new is written from a CV the person removed.
func TestARemovedCVIsNotWrittenFrom(t *testing.T) {
	e, _ := newEngine(t)
	co := setUp(t, e)
	ctx := context.Background()
	cvs, _ := e.S.CVs()
	first := cvs[0].ID
	add := func(key, title string) int64 {
		id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: key, Source: "manual", Title: title, Stage: "found", Description: goodAd})
		e.S.SetReading(id, 80, "level", brain.Reading{CVID: first, Fit: 80})
		return id
	}
	sent, waiting := add("cv:1", "Tax Lead"), add("cv:2", "Payroll Director")
	e.markApplied(sent, "", 0)
	other, _, err := e.AddCV(ctx, "Second CV.txt", []byte(testCV))
	if err != nil {
		t.Fatal(err)
	}
	e.S.CloseRole(waiting, "expired", "")
	if _, err := e.RemoveCV(first); err != nil {
		t.Fatal(err)
	}
	e.S.Reopen(waiting)
	if err := e.Prepare(ctx, waiting); err != nil {
		t.Fatal(err)
	}
	var doc TailoredCV
	if ok, _ := e.S.Doc(waiting, "cv", &doc); !ok || doc.CVID != other.ID {
		t.Errorf("written from CV %d, want %d, the one in use", doc.CVID, other.ID)
	}
}

func TestPayGoesByTheWordNextToIt(t *testing.T) {
	for pay, want := range map[string]int{
		"€3,200 per month (40 hours a week)":          38400,
		"$5,000 a month, paid biweekly":               60000,
		"Monthly salary $5,000, paid biweekly":        60000,
		"$2,500 paid biweekly":                        65000,
		"$3,000 per month plus daily allowance":       36000,
		"$52,000 a year ($2,000 biweekly)":            52000,
		"$25 an hour ($52,000 annually)":              52000,
		"$45 - $50 per hour, paid weekly":             104000,
		"Pay per hour: $45, annual bonus":             93600,
		"$28, 40 hours per week":                      58240,
		"Weekly pay: $1,200 for 37.5 hours per week":  62400,
		"$110,000 a year, 4 weeks of annual vacation": 110000,
	} {
		if got := PayPerYear(pay); got != want {
			t.Errorf("%s: %d a year, want %d", pay, got, want)
		}
	}
}

// The model chosen is refused: as with the sign-in, asking again doesn't help.
func TestARefusedModelIsNotAskedForEver(t *testing.T) {
	e, rd, now := readingEngine(t, 3)
	rd.answer = func(string) error { return &llm.AuthError{Msg: "can't use the model you chose"} }
	for range 60 {
		e.ReadUnread(context.WithValue(context.Background(), byItselfKey{}, true))
		*now = now.Add(time.Minute)
	}
	if n := rd.count(); n > 3 {
		t.Errorf("asked %d times in an hour", n)
	}
	if st := e.Claude(); st.SignIn || st.OK || !strings.Contains(st.Note, "model") {
		t.Errorf("the person is told what it is: %+v", st)
	}
	rd.answer = func(string) error { return nil }
	set := e.LLM()
	set.Model = "another-model"
	e.SetLLM(set)
	e.ReadUnread(context.WithValue(context.Background(), byItselfKey{}, true))
	if left := e.unreadDue(5); len(left) != 0 {
		t.Errorf("another model chosen, and %d still wait", len(left))
	}
}

// Signed in again, or on to an API key: "Sign in to Claude" goes.
func TestTheSignInNoteGoesWithTheReason(t *testing.T) {
	out := func(e *Engine) {
		e.Sample = llm.Func(func(context.Context, llm.Request) (llm.Response, error) {
			return llm.Response{}, &llm.AuthError{Msg: "signed out", SignedOut: true}
		})
		e.TestClaude(context.Background())
		if !e.Claude().SignIn {
			t.Fatal("it is signed out")
		}
	}
	e, _ := newEngine(t)
	setUp(t, e)
	out(e)
	set := e.LLM()
	set.DailyCalls = 50
	e.SetLLM(set)
	if !e.Claude().SignIn {
		t.Error("another daily limit is no sign-in")
	}
	set.Engine, set.Key = "api", "made-up-key"
	e.SetLLM(set)
	if e.Claude().SignIn {
		t.Error("it asks for the sign-in with an API key in use")
	}
	set.Engine = "demo"
	e.SetLLM(set)
	out(e)
	set.Engine = "claude-code"
	e.S.Set("llm", set)
	e.SignedIn()
	if e.Claude().SignIn {
		t.Error("it asks for the sign-in after it was done")
	}
}

// "Applied" picked by mistake today is not the day of an application made later.
func TestAppliedByMistakeIsForgotten(t *testing.T) {
	e, _ := newEngine(t)
	co := setUp(t, e)
	id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "s:1", Source: "manual", Title: "Tax Lead", Stage: "found"})
	now := time.Now()
	e.S.Now = func() time.Time { return now }
	e.S.SetStage(id, "applied")
	now = now.Add(time.Minute)
	e.S.SetStage(id, "found")
	now = now.AddDate(0, 0, 20)
	e.S.SetStage(id, "applied")
	if r, _ := e.S.Role(id); r.AppliedAt != now.Unix() {
		t.Errorf("applied %d days ago, want today", (now.Unix()-r.AppliedAt)/86400)
	}
}

// The day the clocks go forward has 23 hours.
func TestADayShorterThanOthersIsADay(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip(err)
	}
	e, _ := newEngine(t)
	co := setUp(t, e)
	e.Now = func() time.Time { return time.Date(2027, 3, 13, 9, 0, 0, 0, loc) } // a Saturday
	e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: "s:1", Source: "manual", Title: "Tax Lead", Stage: "found", Fit: 80, Description: "Closing date: March 15, 2027"})
	e.remind(e.Now())
	said := ""
	list, _ := e.Notices()
	for _, n := range list {
		said += n.Title + "\n"
	}
	if !strings.Contains(said, "Closes on Monday") {
		t.Errorf("said: %s", said)
	}
}

// "EST" in a calendar is five hours behind all year.
func TestACalendarsPlainZonesHaveNoSummer(t *testing.T) {
	from := time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC)
	for zone, hour := range map[string]int{"EST": 15, "GMT": 10, "MST": 17, "America/New_York": 14, "Eastern Standard Time": 14} {
		got, err := ParseCalendar([]byte("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:1\r\nDTSTART;TZID="+zone+":20270705T100000\r\nSUMMARY:x\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"), from, from.AddDate(0, 1, 0), time.UTC)
		if err != nil || len(got) != 1 {
			t.Fatal(zone, got, err)
		}
		if h := time.Unix(got[0].Start, 0).UTC().Hour(); h != hour {
			t.Errorf("10:00 %s in July is %d:00 UTC, want %d:00", zone, h, hour)
		}
	}
}

// A Workday board that refuses is left alone: the other words are not asked for.
func TestABoardThatRefusesRests(t *testing.T) {
	for _, err := range []error{&sources.HTTPError{Status: 429, Wait: 30 * time.Minute}, &sources.HTTPError{Status: 403}, fmt.Errorf("x: %w", sources.ErrNeedsBrowser)} {
		e, _ := newEngine(t)
		b := sources.Board{Kind: "workday", Token: "acme"}
		if !e.restBoard(b, err) || e.boardRest(b) <= e.Now().Unix() {
			t.Errorf("%v: it goes on", err)
		}
	}
	e, _ := newEngine(t)
	for _, err := range []error{nil, &sources.HTTPError{Status: 500}, errors.New("odd")} {
		if e.restBoard(sources.Board{Kind: "workday", Token: "acme"}, err) {
			t.Errorf("%v is no refusal", err)
		}
	}
}

// "Write it again" on a follow-up wrote a first note, to somebody the person
// had written to before. And Today asked for the follow-up it had just written.
func TestAFollowUpWrittenAgainIsAFollowUp(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	ctx := context.Background()
	p, _, _ := e.S.AddPerson(store.Person{Name: "Dana Hill", Kind: "contact"})
	earlier := ""
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task == "note" {
			earlier = r.Prompt
		}
		return demo.Do(ctx, r)
	})
	write := func(purpose string) store.Note {
		t.Helper()
		n, err := e.DraftNote(ctx, p, purpose, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	first := write("")
	if again := write(""); first.Purpose != brain.PurposeIntro || again.Purpose != brain.PurposeIntro {
		t.Errorf("first %s, again %s", first.Purpose, again.Purpose)
	}
	n, _ := e.S.LatestNote(p)
	n.Body = "The very first words I wrote to you"
	e.S.SaveNoteText(n.ID, n.Subject, n.Body)
	e.NoteSent(n.ID)
	now := e.Now().AddDate(0, 0, 9)
	e.Now = func() time.Time { return now }
	kinds := func() (out []string) {
		for _, c := range e.Today().Cards {
			if c.PersonID == p {
				out = append(out, c.Kind)
			}
		}
		return out
	}
	if got := fmt.Sprint(kinds()); got != "[nudge]" {
		t.Errorf("Today says %s, want the follow-up that is due", got)
	}
	write(brain.PurposeNudge)
	if got := fmt.Sprint(kinds()); got != "[send]" {
		t.Errorf("Today says %s, want the note to send", got)
	}
	if again := write(""); again.Purpose != brain.PurposeNudge || !strings.Contains(earlier, "The very first words") {
		t.Errorf("written again it is %q, with the note before it: %v", again.Purpose, strings.Contains(earlier, "The very first words"))
	}
	n, _ = e.S.LatestNote(p)
	e.NoteSent(n.ID)
	if again := write(""); again.Purpose != brain.PurposeNudge {
		t.Errorf("to somebody written to before it is %q", again.Purpose)
	}
}

// What is saved for later is not ready to send today.
func TestSavedForLaterIsNotReadyToSend(t *testing.T) {
	e, _ := newEngine(t)
	co := setUp(t, e)
	for i := range 3 {
		id, _ := e.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Key: fmt.Sprint("r", i), Source: "manual", Title: fmt.Sprint("Tax Lead ", i), Stage: "ready", Fit: 80})
		e.S.SetLater(id, e.Now().AddDate(0, 0, 3).Unix())
	}
	b := e.Today()
	if strings.Contains(b.Headline, "ready to send") || b.Numbers[0].Value != "0" {
		t.Errorf("%q, %s ready", b.Headline, b.Numbers[0].Value)
	}
}
