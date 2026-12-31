package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

// What happens when something fails part-way: nothing is lost, nothing is
// done twice, and what the person changed meanwhile stands.

func gmailSet() MailSet {
	return MailSet{On: true, Host: "imap.gmail.com:993", User: "me@example.com", Pass: "app-pass"}
}

// mailReader answers the reading of messages with fail, or as usual when it
// says nothing; asked counts how often each subject was read.
func mailReader(e *Engine, fail func(subject string, try int) error) func(subject string) int {
	var mu sync.Mutex
	asked := map[string]int{}
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task != "mail" {
			return demo.Do(ctx, r)
		}
		subject := ""
		for _, l := range strings.Split(r.Prompt, "\n") {
			if _, s, ok := strings.Cut(l, "Subject: "); ok {
				subject = strings.TrimSpace(s)
				break
			}
		}
		mu.Lock()
		asked[subject]++
		n := asked[subject]
		mu.Unlock()
		if err := fail(subject, n); err != nil {
			return llm.Response{}, err
		}
		return demo.Do(ctx, r)
	})
	return func(s string) int { mu.Lock(); defer mu.Unlock(); return asked[s] }
}

const interviewSubject = "Interview for Tax Technology Manager"

// An interview request Claude stumbled over once used to be passed over for
// good: the next check began after it. It is read again.
func TestAMessageThatFailedOnceIsReadTheNextTime(t *testing.T) {
	e, _, _, roleID := mailEngine(t, map[int]string{
		1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
		2: mailWith("b@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, "Acme Corp: your application", "Thank you for applying to Acme Corp."),
	})
	asked := mailReader(e, func(s string, try int) error {
		if s == interviewSubject && try == 1 {
			return errors.New("Claude Code stopped: error_during_execution")
		}
		return nil
	})
	e.S.Set("mail", gmailSet())
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := e.MailSet().LastUID; n != 0 {
		t.Errorf("the next check starts after message %d, past the one that failed", n)
	}
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r, _ := e.S.Role(roleID); r.Stage != "interview" {
		t.Errorf("the interview request was lost: the role is at %s", r.Stage)
	}
	if n := e.MailSet().LastUID; n != 2 {
		t.Errorf("done up to message %d, want 2", n)
	}
	if n := asked("Acme Corp: your application"); n != 1 {
		t.Errorf("the message that was read is read again: %d times", n)
	}
	var tries map[string]int
	if e.S.Get(mailTriesKey, &tries); len(tries) != 0 {
		t.Errorf("left behind: %v", tries)
	}
}

// One that keeps failing is handed to the person, once, and the checks go on.
func TestAMessageThatKeepsFailingIsHandedOver(t *testing.T) {
	e, _, _, _ := mailEngine(t, map[int]string{
		1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
	})
	asked := mailReader(e, func(string, int) error { return errors.New("odd") })
	e.S.Set("mail", gmailSet())
	for range 6 {
		if err := e.CheckMail(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n := asked(interviewSubject); n != mailTries {
		t.Errorf("read %d times, want %d", n, mailTries)
	}
	mails, total, _ := e.S.Mails(store.MailFilter{State: "new"})
	if total != 1 || mails[0].Subject != interviewSubject {
		t.Fatalf("it should wait under Replies: %+v", mails)
	}
	if m, _ := e.S.Mail(mails[0].ID); !strings.Contains(m.Body, "schedule a call") {
		t.Error("its text is there to read")
	}
	if e.MailSet().LastUID != 1 {
		t.Error("the checks go on after it")
	}
}

// Out of usage, or signed out: the message is there for the person to open, it
// is asked about once, and it is read when Claude is back.
func TestMailIsShownWhileClaudeIsAwayAndReadAfterwards(t *testing.T) {
	for name, why := range map[string]error{
		"usage":   &llm.LimitError{Msg: "out of usage"},
		"sign-in": &llm.AuthError{Msg: "signed out", SignedOut: true},
	} {
		t.Run(name, func(t *testing.T) {
			e, _, _, roleID := mailEngine(t, map[int]string{
				1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
				2: mailWith("b@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, "Acme Corp: one more thing", "Do you need parking?"),
			})
			away := true
			asked := mailReader(e, func(string, int) error {
				if away {
					return why
				}
				return nil
			})
			e.S.Set("mail", gmailSet())
			for range 5 {
				if err := e.CheckMail(unasked(context.Background())); err != nil {
					t.Fatal(err)
				}
			}
			mails, total, _ := e.S.Mails(store.MailFilter{State: "new"})
			if total != 2 || mails[0].Summary != mailAwaySummary {
				t.Fatalf("both wait under Replies: %+v", mails)
			}
			if m, _ := e.S.Mail(mails[1].ID); !strings.Contains(m.Body, "schedule a call") {
				t.Error("the text is there to read")
			}
			if n := asked(interviewSubject) + asked("Acme Corp: one more thing"); n != 1 {
				t.Errorf("Claude was asked %d times, want once", n)
			}
			if e.MailSet().LastUID != 2 {
				t.Error("the checks go on after them")
			}
			if r, _ := e.S.Role(roleID); r.Stage == "interview" {
				t.Fatal("nothing is known about it yet")
			}
			away = false
			e.meter.Wake()
			if err := e.CheckMail(unasked(context.Background())); err != nil {
				t.Fatal(err)
			}
			mails, total, _ = e.S.Mails(store.MailFilter{})
			if total != 2 || mails[1].Kind != "interview" || mails[1].Summary == mailAwaySummary {
				t.Errorf("read once Claude is back: %+v", mails)
			}
			if r, _ := e.S.Role(roleID); r.Stage != "interview" {
				t.Errorf("the role moves along: %s", r.Stage)
			}
			if later := e.mailLater(); len(later) != 0 {
				t.Errorf("left behind: %v", later)
			}
		})
	}
}

// Earlier versions passed over what Claude couldn't read. It is looked for
// once more, and what is on file is not read twice.
func TestMessagesPassedOverBeforeAreFound(t *testing.T) {
	e, _, _, _ := mailEngine(t, map[int]string{
		1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
		2: mailWith("b@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, "Acme Corp: your application", "Thank you for applying to Acme Corp."),
	})
	asked := mailReader(e, func(string, int) error { return nil })
	set := gmailSet()
	set.LastUID, set.LastAt = 2, e.Now().Unix()
	e.S.Set("mail", set)
	id, _, _ := e.S.AddMail(store.Mail{MsgID: "b@acme.example", FromName: "Dana at Acme Corp", FromAddr: "dana@acme.example", Subject: "Acme Corp: your application",
		Body: "Thank you for applying to Acme Corp.", Kind: "person", State: "new", Summary: mailUnreadSummary})
	for range 3 {
		if err := e.CheckMail(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n := asked(interviewSubject); n != 1 {
		t.Errorf("the one passed over was read %d times, want once", n)
	}
	if m, _ := e.S.Mail(id); m.Kind != "receipt" {
		t.Errorf("the one filed unread is read after all: %s", m.Kind)
	}
	if _, total, _ := e.S.Mails(store.MailFilter{}); total != 2 {
		t.Errorf("%d on file, want 2", total)
	}
	// One the person removed stays away when the inbox is looked through again.
	e.S.DeleteMail(id)
	set = e.MailSet()
	set.LastUID, set.LastAt = 0, 0
	e.S.Set("mail", set)
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, total, _ := e.S.Mails(store.MailFilter{}); total != 1 {
		t.Errorf("%d on file after removing one, want 1", total)
	}
}

// The person turned the inbox off while it was being read: it stays off.
func TestInboxSettingsChangedDuringACheckStand(t *testing.T) {
	e, _, _, _ := mailEngine(t, map[int]string{
		1: mailWith("a@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks),
	})
	mailReader(e, func(string, int) error {
		set := e.MailSet()
		set.On, set.Every = false, 60
		return e.S.Set("mail", set)
	})
	e.S.Set("mail", gmailSet())
	if err := e.CheckMail(context.Background()); err != nil {
		t.Fatal(err)
	}
	if set := e.MailSet(); set.On || set.Every != 60 || set.LastUID != 1 {
		t.Errorf("the check put the old settings back: %+v", set)
	}
	// Another address: how far the old inbox was read means nothing there.
	e.S.Set("mail", MailSet{On: true, Host: "imap.gmail.com:993", User: "me@example.com", Pass: "app-pass"})
	mailReader(e, func(string, int) error {
		return e.S.Set("mail", MailSet{On: true, Host: "imap.gmail.com:993", User: "other@example.com", Pass: "x"})
	})
	e.mailDial = func(ctx context.Context, host string) (net.Conn, error) {
		a, b := net.Pipe()
		go newWriteIMAP(map[int]string{7: mailWith("c@acme.example", `"Dana at Acme Corp" <dana@acme.example>`, interviewSubject, danaAsks)}).serve(b)
		return a, nil
	}
	e.CheckMail(context.Background())
	if set := e.MailSet(); set.User != "other@example.com" || set.LastUID != 0 {
		t.Errorf("the new inbox starts at the old one's place: %+v", set)
	}
}

// Two quick presses on Send are one message.
func TestTwoPressesSendOneMessage(t *testing.T) {
	e, _, sm, roleID := mailEngine(t, map[int]string{})
	set := gmailSet()
	set.Send = true
	e.S.Set("mail", set)
	dial := e.smtpDial
	e.S.SaveDoc(roleID, "noreply", NoReply{Subject: "Thank you", Body: "Thank you."})
	first := make(chan struct{})
	var once sync.Once
	e.smtpDial = func(ctx context.Context, host string) (net.Conn, error) {
		once.Do(func() { close(first) })
		time.Sleep(200 * time.Millisecond) // a slow mail server
		return dial(ctx, host)
	}
	o := Outgoing{Kind: "noreply", ID: roleID, To: "dana@acme.example", Subject: "Thank you", Body: "Thank you for letting me know."}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); errs[0] = e.SendMail(context.Background(), o) }()
	go func() {
		defer wg.Done()
		select {
		case <-first:
		case <-time.After(5 * time.Second):
		}
		errs[1] = e.SendMail(context.Background(), o)
	}()
	wg.Wait()
	if errs[0] != nil || errs[1] == nil {
		t.Errorf("the first goes and the second is refused: %v, %v", errs[0], errs[1])
	}
	if len(sm.datas) != 1 {
		t.Errorf("%d messages went out", len(sm.datas))
	}
}

// The mail server refuses the new draft: the one saved before is still there.
func TestAnOldDraftStaysWhenTheNewOneIsRefused(t *testing.T) {
	e, im, _, roleID := mailEngine(t, map[int]string{})
	set := gmailSet()
	set.Drafts = true
	e.S.Set("mail", set)
	ctx := context.Background()
	e.S.SaveDoc(roleID, "noreply", NoReply{Subject: "Thank you", Body: "Thank you."})
	o := Outgoing{Kind: "noreply", ID: roleID, To: "dana@acme.example", Subject: "Thank you", Body: "First wording."}
	if err := e.SaveDraft(ctx, o); err != nil {
		t.Fatal(err)
	}
	dial := e.mailDial
	e.mailDial = func(ctx context.Context, host string) (net.Conn, error) {
		c, err := dial(ctx, host)
		return refuseAppend{c}, err
	}
	o.Body = "Second wording."
	if err := e.SaveDraft(ctx, o); err == nil {
		t.Fatal("the server refused it")
	}
	if len(im.drafts) != 1 {
		t.Fatalf("%d drafts left, want the first one", len(im.drafts))
	}
	e.mailDial = dial
	if err := e.SaveDraft(ctx, o); err != nil {
		t.Fatal(err)
	}
	if len(im.drafts) != 1 {
		t.Fatalf("%d drafts, want only the newest", len(im.drafts))
	}
	for _, d := range im.drafts {
		if !strings.Contains(d, "Second wording.") {
			t.Error("the wrong draft was kept")
		}
	}
}

// refuseAppend turns every APPEND into a command the server does not know.
type refuseAppend struct{ net.Conn }

func (c refuseAppend) Write(p []byte) (int, error) {
	if i := strings.Index(string(p), "APPEND "); i >= 0 {
		q := append([]byte(nil), p...)
		copy(q[i:], "REFUSE ")
		_, err := c.Conn.Write(q)
		return len(p), err
	}
	return c.Conn.Write(p)
}

// Notices without details name no employer, and neither does the address
// they open: also when phone access is there but switched off.
func TestAPrivateNoticeCarriesNoAddress(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	got := make(chan map[string]any, 4)
	ntfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		json.Unmarshal(b, &m)
		got <- m
	}))
	defer ntfy.Close()
	r := store.Role{ID: 7, Company: "Acme Corp", Title: "Tax Manager", URL: "https://boards.greenhouse.io/acme/jobs/1", Applicants: 3, PostedAt: e.Now().Unix(), FirstSeenAt: e.Now().Unix()}
	push := func(detail bool, link func(string) string) string {
		t.Helper()
		if err := e.SetPhone(PhoneSet{On: true, Server: ntfy.URL, Topic: "a-long-private-topic", MinFit: 75, Detail: detail}); err != nil {
			t.Fatal(err)
		}
		e.PhoneLink = link
		e.maybePush(r, 90, 90)
		select {
		case m := <-got:
			b, _ := json.Marshal(m)
			if !detail && strings.Contains(strings.ToLower(string(b)), "acme") {
				t.Errorf("a private notice names the employer: %s", b)
			}
			s, _ := m["click"].(string)
			return s
		case <-time.After(5 * time.Second):
			t.Fatal("no notice")
		}
		return ""
	}
	off := func(string) string { return "" }
	on := func(p string) string { return "http://192.168.1.5:47701/" + p }
	if s := push(false, nil); s != "" {
		t.Errorf("no phone access: opens %q", s)
	}
	if s := push(false, off); s != "" {
		t.Errorf("phone access off: opens %q", s)
	}
	if s := push(false, on); s != on("#role/7") {
		t.Errorf("phone access on: opens %q", s)
	}
	if s := push(true, off); s != r.URL {
		t.Errorf("with details: opens %q", s)
	}
}

// The CV changed and Claude is out of usage: the roles to score again keep
// their place in the queue. They used to be crossed off one by one.
func TestScoringAgainWaitsForClaude(t *testing.T) {
	e, w := newEngine(t)
	setUp(t, e)
	w.jobs = []map[string]any{job(1, "Tax Technology Manager", "Toronto, ON", goodAd), job(2, "Tax Technology Lead", "Toronto, ON", goodAd)}
	if err := e.Search(context.Background(), "full"); err != nil {
		t.Fatal(err)
	}
	roles, _, _ := e.S.Roles(store.RoleFilter{Limit: 10})
	var ids []int64
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	if len(ids) < 2 {
		t.Fatalf("%d roles", len(ids))
	}
	away := true
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if away {
			return llm.Response{}, &llm.LimitError{Msg: "out of usage", Until: time.Now().Add(time.Hour)}
		}
		return demo.Do(ctx, r)
	})
	queue := func() (q []int64) { e.S.Get(redoKey, &q); return }
	e.redo(ids)
	idle(t, e, "cvredo")
	if q := queue(); !slices.Equal(q, ids) {
		t.Fatalf("waiting: %v, want %v", q, ids)
	}
	e.RunRedo() // while Claude rests nothing is started
	if e.Busy("cvredo") {
		t.Error("started while Claude rests")
	}
	away = false
	e.meter.Wake()
	e.RunRedo()
	idle(t, e, "cvredo")
	if q := queue(); len(q) != 0 {
		t.Errorf("still waiting: %v", q)
	}
}

func idle(t *testing.T, e *Engine, job string) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); e.Busy(job); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%s never ended", job)
		}
	}
}

// One lead Claude can't size up does not keep the later ones waiting, and is
// not asked about for ever.
func TestOneFailingLeadHoldsUpNoOther(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	now := time.Now()
	e.Now = func() time.Time { return now }
	asked := map[string]int{}
	var mu sync.Mutex
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task != "lead" {
			return demo.Do(ctx, r)
		}
		mu.Lock()
		defer mu.Unlock()
		for i := range 4 {
			if s := fmt.Sprintf("Lead number %d", i); strings.Contains(r.Prompt, s) {
				asked[s]++
				if i == 0 {
					return llm.Response{}, errors.New("odd")
				}
			}
		}
		return demo.Do(ctx, r)
	})
	var first int64
	for i := range 4 {
		id, _, err := e.S.AddLead(store.Lead{Key: fmt.Sprint("k", i), Kind: "post", Source: "page", Author: "Hannah Morales", Text: fmt.Sprintf("Lead number %d: we're hiring a Tax Technology Lead.", i)})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = id
		}
	}
	for range 2 * 24 * 5 { // five days, a look every half hour
		if err := e.ReadLeads(context.Background()); err != nil {
			t.Fatal(err)
		}
		now = now.Add(30 * time.Minute)
	}
	if asked["Lead number 0"] != len(leadWaits)+1 {
		t.Errorf("the failing lead was asked about %d times", asked["Lead number 0"])
	}
	for i := 1; i < 4; i++ {
		if n := asked[fmt.Sprintf("Lead number %d", i)]; n != 1 {
			t.Errorf("lead %d was sized up %d times, want once", i, n)
		}
	}
	if due, _ := e.leadsDue(10); len(due) != 0 {
		t.Errorf("%d still due", len(due))
	}
	// The person can ask again.
	if err := e.ReadLeadAgain(first); err != nil {
		t.Fatal(err)
	}
	idle(t, e, "leads-read")
	if asked["Lead number 0"] != len(leadWaits)+2 {
		t.Error("asked for by hand, it is tried again")
	}
}

// A pause for a week pressed while a search runs stays a pause for a week.
func TestAPausePressedDuringASearchStands(t *testing.T) {
	e, w := newEngine(t)
	setUp(t, e)
	w.jobs = []map[string]any{job(1, "Tax Technology Manager", "Toronto, ON", goodAd)}
	list := e.Src.HTTP
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/v1/boards/acme/jobs") {
			e.PauseFor(7)
		}
		return http.DefaultTransport.RoundTrip(r)
	})}
	if list != nil {
		t.Fatal("the test sources use the usual client")
	}
	e.Src.HTTP = client
	if err := e.Search(context.Background(), "full"); err != nil {
		t.Fatal(err)
	}
	if !e.Paused() || e.PausedUntil() == 0 {
		t.Errorf("paused %v until %d: the end of the pause was lost", e.Paused(), e.PausedUntil())
	}
	if e.searchState().LastFull == 0 {
		t.Error("the search is on record")
	}
}

// LinkedIn asked to slow down and the person stopped the search: it is left
// alone all the same.
func TestLinkedInsRestOutlivesAStoppedSearch(t *testing.T) {
	e, w := newEngine(t)
	setUp(t, e)
	w.li = 429
	ctx, stop := context.WithCancel(context.Background())
	e.Src.HTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if li := strings.Contains(r.URL.Path, "seeMoreJobPostings"); !li && !strings.Contains(r.URL.Path, "/v1/boards/") {
			stop() // it was asked before the other places are
		}
		return http.DefaultTransport.RoundTrip(r)
	})}
	e.S.Set(placesKey, placeSet{})
	e.Search(ctx, "full")
	if ctx.Err() == nil {
		t.Fatal("the search ended before it was stopped")
	}
	st := e.searchState()
	if st.LinkedInUntil <= e.Now().Unix() || st.LinkedInStrikes == 0 {
		t.Errorf("LinkedIn would be asked again at once: %+v", st)
	}
	if st.LastFull != 0 {
		t.Error("a stopped search does not count as a full one")
	}
}

// Numbers that belong to a question stay in it.
func TestPastedQuestionsKeepTheirNumbers(t *testing.T) {
	for in, want := range map[string]string{
		"1. What is your notice period?":           "What is your notice period?",
		"2) Are you authorized to work in Canada?": "Are you authorized to work in Canada?",
		"(3) Why us?":                 "Why us?",
		"4.Why this role?":            "Why this role?",
		"- Your salary expectation?":  "Your salary expectation?",
		"• Your salary expectation?":  "Your salary expectation?",
		"5+ years of SAP experience?": "5+ years of SAP experience?",
		"10 or more years in tax?":    "10 or more years in tax?",
		"3.5 GPA or higher?":          "3.5 GPA or higher?",
		"2026 salary expectation?":    "2026 salary expectation?",
	} {
		if got := listMark.ReplaceAllString(in, "$1"); got != want {
			t.Errorf("%q became %q", in, got)
		}
	}
}

// A letter the person worded themselves is still theirs after "Put it back":
// a later change of CV does not write over it.
func TestPuttingBackYourOwnLetterKeepsItYours(t *testing.T) {
	e, id, _ := prepared(t)
	ctx := context.Background()
	if err := e.SaveLetter(id, "My own words."); err != nil {
		t.Fatal(err)
	}
	if err := e.RewriteLetter(ctx, id, "", "Make it shorter"); err != nil {
		t.Fatal(err)
	}
	if err := e.UndoLetter(id); err != nil {
		t.Fatal(err)
	}
	var doc LetterDoc
	if e.S.Doc(id, "letter", &doc); doc.Text != "My own words." || !doc.Own {
		t.Errorf("put back as %+v", doc)
	}
}

// What the person does while Claude is writing stands: an edit of the letter
// is what "Put it back" brings back.
func TestAnEditMadeWhileALetterIsWrittenIsKept(t *testing.T) {
	e, id, _ := prepared(t)
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task == "letter" {
			e.SaveLetter(id, "Edited meanwhile.")
		}
		return demo.Do(ctx, r)
	})
	if err := e.RewriteLetter(context.Background(), id, "", "Make it shorter"); err != nil {
		t.Fatal(err)
	}
	if err := e.UndoLetter(id); err != nil {
		t.Fatal(err)
	}
	var doc LetterDoc
	if e.S.Doc(id, "letter", &doc); doc.Text != "Edited meanwhile." || !doc.Own {
		t.Errorf("the edit was lost: %+v", doc)
	}
}

// A board leaves a posting out for one search and lists it again: the role is
// open again. One the person closed, for whatever reason, is not touched.
func TestAPostingThatComesBackIsOpenAgain(t *testing.T) {
	e, w := newEngine(t)
	setUp(t, e)
	ctx := context.Background()
	one, two, three := job(1, "Tax Technology Manager", "Toronto, ON", goodAd), job(2, "Tax Technology Lead", "Toronto, ON", goodAd), job(3, "Indirect Tax Technology Manager", "Toronto, ON", goodAd)
	p := e.S.Profile()
	p.MayPrepare = "ask"
	e.S.SaveProfile(p)
	search := func(jobs ...map[string]any) {
		t.Helper()
		w.mu.Lock()
		w.jobs = jobs
		w.mu.Unlock()
		if err := e.Search(ctx, "full"); err != nil {
			t.Fatal(err)
		}
	}
	search(one, two, three)
	roles, _, _ := e.S.Roles(store.RoleFilter{Limit: 10})
	id := map[string]int64{}
	for _, r := range roles {
		id[r.Title] = r.ID
	}
	if len(id) != 3 {
		t.Fatalf("roles: %v", id)
	}
	no, gave := id["Tax Technology Lead"], id["Indirect Tax Technology Manager"]
	e.NotInterested(no, "")
	e.S.CloseRole(gave, "expired", "I heard it was filled")
	search(job(4, "Payroll Clerk", "Toronto, ON", goodAd))
	if r, _ := e.S.Role(id["Tax Technology Manager"]); r.Closed != "expired" || r.GoneAt == 0 {
		t.Fatalf("not listed: closed %q, gone %d", r.Closed, r.GoneAt)
	}
	search(one, two, three)
	if r, _ := e.S.Role(id["Tax Technology Manager"]); r.Closed != "" || r.GoneAt != 0 || r.Fit < 0 {
		t.Errorf("listed again but still closed as %q (%s)", r.Closed, r.ClosedWhy)
	}
	if r, _ := e.S.Role(no); r.Closed != "no" {
		t.Error("a role the person said no to came back")
	}
	if r, _ := e.S.Role(gave); r.Closed != "expired" {
		t.Error("a role the person closed came back")
	}
}

// Senders Claude could not judge are looked at again, a few times, rather
// than passed over for good: the two years of mail are gone through once.
func TestSendersThatCouldNotBeJudgedAreTriedAgain(t *testing.T) {
	msgs := map[int]string{1: mailWith("r1@co.example", `"Rec Ruiter" <rec@co1.example>`, "A role at Co1", "Hello, I am recruiting.\r\n\r\nRec Ruiter\r\nTalent Partner, Co1\r\n")}
	e, _, _, _ := mailEngine(t, msgs)
	e.Src = quietSources()
	set := gmailSet()
	set.Recruiters = true
	e.S.Set("mail", set)
	tries, fails := 0, 1
	demo := brain.StandIn()
	e.Sample = llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if r.Task == "senders" {
			if tries++; tries <= fails {
				return llm.Response{}, errors.New("odd")
			}
		}
		return demo.Do(ctx, r)
	})
	e.ScanRecruiters(context.Background())
	if s := e.RecruiterScan(); !s.More || s.At != 0 {
		t.Fatalf("the look counts as whole though a sender was not judged: %+v", s)
	}
	e.ScanRecruiters(context.Background())
	if s := e.RecruiterScan(); s.More || s.At == 0 || s.Found != 1 {
		t.Errorf("the second look: %+v", s)
	}
	// Not for ever.
	e.S.Set(judgedKey, map[string]int64{})
	e.S.Set(recruiterScanKey, RecruiterScan{})
	people, _ := e.S.People(store.PeopleFilter{Kind: "recruiter"})
	for _, p := range people {
		e.S.DeletePerson(p.ID)
	}
	tries, fails = 0, 1000
	for range 10 {
		if e.RecruiterScan().At == 0 {
			e.ScanRecruiters(context.Background())
		}
	}
	if tries != 4 {
		t.Errorf("asked %d times about a sender it can't judge, want 4", tries)
	}
}

// A yearly salary that also names the hours of the week is still a yearly
// salary. Read as pay by the hour it came to $197 million a year: first in
// any list sorted by pay, and never under the pay floor.
func TestHoursOfTheWeekAreNotPayByTheHour(t *testing.T) {
	for pay, want := range map[string]int{
		"$95,000 annually, 40 hours per week":               95000,
		"$85,000.00 - $105,000.00 / year (37.5 hours/week)": 105000,
		"$45.00 HOUR hourly / 40 hours per week":            45 * 2080,
		"$45 to $55/hr":                                     55 * 2080,
		"$1,200 per hour":                                   1200 * 2080,
		"CAD 110K - 130K":                                   130000,
		"$8,000 a month":                                    96000,
		"$450 a day":                                        450 * 230,
		"110 000 $ - 130 000 $":                             130000,
		"€70.000 - €80.000":                                 80000,
		"$42.50":                                            88400,
		"$85000":                                            85000,
		"Competitive":                                       0,
	} {
		if got := PayPerYear(pay); got != want {
			t.Errorf("%q: %d, want %d", pay, got, want)
		}
	}
}
