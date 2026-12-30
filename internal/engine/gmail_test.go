package engine

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// One Google sign-in for the inbox and the calendar. Nothing here leaves
// this computer: Google and its mail server are stood in for, and every
// name and address is made up.

const bothBoxes = "openid https://www.googleapis.com/auth/userinfo.email " + GoogleScope + " " + GoogleMailScope

// builtIn makes this a copy of Job Hunt that came with a sign-in key.
func builtIn(t *testing.T) {
	t.Helper()
	was := BuiltinGoogle
	BuiltinGoogle = base64.StdEncoding.EncodeToString([]byte(`{"installed":{"client_id":"` + fakeClient + `","client_secret":"` + fakeSecret + `","project_id":"made-up"}}`))
	t.Cleanup(func() { BuiltinGoogle = was })
}

// The release build runs this one test with the key it is about to put in,
// to know the key is one Job Hunt can sign in with. Nothing is printed.
func TestTheSignInKeyThisBuildComesWith(t *testing.T) {
	if BuiltinGoogle == "" {
		t.Skip("this build comes with no Google sign-in key")
	}
	if id, secret := builtinKey(); id == "" || secret == "" {
		t.Fatal("the Google sign-in key given to this build is not a Desktop app client file")
	}
}

// googleFor is an engine beside a stand-in Google where the person ticks
// the boxes in grant, and a stand-in mail server that takes that sign-in.
func googleFor(t *testing.T, grant, who string) (*Engine, *fakeGoogle, *fakeIMAP) {
	t.Helper()
	e, _ := newEngine(t)
	setUp(t, e)
	g := &fakeGoogle{events: map[string]map[string]any{}, grant: grant, who: who}
	srv := httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(srv.Close)
	e.GoogleHosts = GoogleHosts{Auth: srv.URL + "/auth", Token: srv.URL + "/token", API: srv.URL + "/calendar/v3", Revoke: srv.URL + "/revoke"}
	f := &fakeIMAP{msgs: map[int]string{}, token: xoauth2("sam@example.com", fakeAccess)}
	e.mailDial = func(ctx context.Context, host string) (net.Conn, error) {
		a, b := net.Pipe()
		go f.serve(b)
		return a, nil
	}
	return e, g, f
}

// signIn presses the button and comes back from Google's page; it returns
// what the last page told the person.
func signIn(t *testing.T, e *Engine, g *fakeGoogle) string {
	t.Helper()
	addr, err := e.GoogleSignIn()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(addr)
	q := u.Query()
	if q.Get("client_id") != fakeClient || !strings.Contains(" "+q.Get("scope")+" ", " "+GoogleMailScope+" ") || !strings.Contains(" "+q.Get("scope")+" ", " "+GoogleScope+" ") || strings.Contains(addr, fakeSecret) {
		t.Fatalf("the sign-in address: %s", addr)
	}
	g.mu.Lock()
	g.challenge, g.redirect = q.Get("code_challenge"), q.Get("redirect_uri")
	grant := firstOf(g.grant, GoogleScope)
	g.mu.Unlock()
	resp, err := http.Get(q.Get("redirect_uri") + "?state=" + q.Get("state") + "&code=" + url.QueryEscape(fakeCode) + "&scope=" + url.QueryEscape(grant))
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for i := 0; i < 500 && (e.Busy("google") || e.Busy("mail")); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	return html.UnescapeString(string(page))
}

func TestOneGoogleSignInReadsTheInboxAndKeepsTheCalendar(t *testing.T) {
	builtIn(t)
	e, g, f := googleFor(t, bothBoxes, "sam@example.com")
	ctx := context.Background()
	if v := e.Google(); !v.HasClient || !v.Builtin || v.OwnKey || v.SignedIn {
		t.Fatalf("before signing in, with a key built in: %+v", v)
	}
	// As the bring-over leaves it: the address, switched off.
	e.S.Set("mail", MailSet{User: "sam@example.com", Every: 45, Pass: "an-old-app-pass"})

	page := signIn(t, e, g)
	if !strings.Contains(page, "Signed in") || !strings.Contains(page, "inbox") || !strings.Contains(page, "Google Calendar") {
		t.Fatalf("the last page: %s", page)
	}
	if v := e.Google(); !v.SignedIn || !v.Mail || !v.Cal || !e.GoogleOn() {
		t.Fatalf("signed in: %+v", v)
	}
	m := e.MailSet()
	if !m.On || !m.Google || m.User != "sam@example.com" || m.Host != "imap.gmail.com:993" || m.Pass != "" || m.Every != 45 || m.Note != "" {
		t.Fatalf("the inbox after signing in: %+v", m)
	}
	if err := e.CheckMail(ctx); err != nil {
		t.Fatal(err)
	}
	sent := strings.Join(f.lines(), "\n")
	if !strings.Contains(sent, "AUTHENTICATE XOAUTH2 "+xoauth2("sam@example.com", fakeAccess)) || strings.Contains(sent, "LOGIN") {
		t.Errorf("the mail server was not signed in to with the Google sign-in: %s", sent)
	}
	if !strings.Contains(sent, "EXAMINE") || strings.Contains(sent, " SELECT ") {
		t.Errorf("the inbox was not opened read-only: %s", sent)
	}

	// Sending, when the person switched that on, signs in the same way.
	s := &fakeSMTP{}
	e.smtpDial = func(ctx context.Context, host string) (net.Conn, error) {
		a, b := net.Pipe()
		go s.serve(b)
		return a, nil
	}
	if err := e.smtpSend(ctx, e.MailSet(), "dana@acme.example", []byte("Subject: hello\r\n\r\nhi\r\n")); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	auth := strings.Join(s.auth, "\n")
	s.mu.Unlock()
	if !strings.Contains(auth, "AUTH XOAUTH2 "+xoauth2("sam@example.com", fakeAccess)) {
		t.Errorf("sending did not sign in with the Google sign-in: %s", auth)
	}

	// The page may change how often and the switches; whose inbox it is stays Google's answer.
	if err := e.SetMail(ctx, MailSet{On: true, User: "someone@else.example", Host: "imap.else.example", Every: 20, Drafts: true}); err != nil {
		t.Fatal(err)
	}
	if m = e.MailSet(); !m.Google || m.User != "sam@example.com" || m.Host != "imap.gmail.com:993" || m.Every != 20 || !m.Drafts {
		t.Errorf("saving the switches: %+v", m)
	}

	// Nothing that works as a key is told to the pages, kept in a notice or the activity list, or written to the debugging record.
	view, _ := json.Marshal(e.Google())
	notes, _ := e.Notices()
	kept, _ := json.Marshal(notes)
	acts, _ := e.S.ActivityList(store.ActivityFilter{Limit: 200})
	said, _ := json.Marshal(acts)
	all := string(view) + string(kept) + string(said) + strings.Join(trace.Tail(2000), "\n") + page
	for _, secret := range []string{fakeAccess, fakeRefresh, fakeSecret, fakeCode, xoauth2("sam@example.com", fakeAccess)} {
		if strings.Contains(all, secret) {
			t.Errorf("%q is said somewhere it should not be", secret)
		}
	}
	if strings.Contains(string(view)+string(kept)+string(said)+strings.Join(trace.Tail(2000), "\n")+page, "sam@example.com") {
		t.Error("the address is said outside the inbox's own setting")
	}

	// Signing out stops both. The address and switches stay for the next sign-in.
	if err := e.GoogleSignOut(ctx); err != nil {
		t.Fatal(err)
	}
	if m = e.MailSet(); m.On || !m.Google || m.User != "sam@example.com" || !m.Drafts || e.GoogleOn() || e.Google().Mail {
		t.Errorf("after signing out: %+v", m)
	}
	if err := e.SetMail(ctx, MailSet{On: true}); err == nil || !strings.Contains(err.Error(), "Sign in with Google") {
		t.Errorf("the inbox was switched on with no sign-in: %v", err)
	}
	// An app password typed in takes over from the sign-in.
	if err := e.SetMail(ctx, MailSet{On: true, User: "me@example.com", Pass: "app-pass"}); err != nil {
		t.Fatal(err)
	}
	if m = e.MailSet(); m.Google || m.User != "me@example.com" || !m.On {
		t.Errorf("an app password did not take over: %+v", m)
	}
	if last := f.lines(); !strings.Contains(strings.Join(last, "\n"), `LOGIN "me@example.com" "app-pass"`) {
		t.Errorf("the app password was not used: %v", last)
	}
}

// Google's page has a box each for mail and for the calendar. What was
// ticked is switched on, and the last page says what wasn't.
func TestOnlyWhatWasTickedOnGooglesPageIsSwitchedOn(t *testing.T) {
	builtIn(t)
	mailOnly := "openid https://www.googleapis.com/auth/userinfo.email " + GoogleMailScope
	e, g, _ := googleFor(t, mailOnly, "sam@example.com")
	page := signIn(t, e, g)
	if e.GoogleOn() || !e.MailSet().On || !e.Google().Mail || e.Google().Cal || !strings.Contains(page, "calendar wasn't ticked") {
		t.Errorf("mail only: calendar %v, inbox %+v, page %s", e.GoogleOn(), e.MailSet(), page)
	}
	if err := e.SyncGoogle(context.Background()); err == nil && len(g.events) > 0 {
		t.Error("the calendar was written to without its box ticked")
	}

	e, g, _ = googleFor(t, "openid "+GoogleScope, "sam@example.com")
	page = signIn(t, e, g)
	if !e.GoogleOn() || e.MailSet().On || e.MailSet().Google || e.Google().Mail || !strings.Contains(page, "mail wasn't ticked") {
		t.Errorf("calendar only: calendar %v, inbox %+v, page %s", e.GoogleOn(), e.MailSet(), page)
	}

	e, g, _ = googleFor(t, "openid https://www.googleapis.com/auth/userinfo.email", "sam@example.com")
	page = signIn(t, e, g)
	if e.GoogleSignedIn() || e.MailSet().On || !strings.Contains(page, "Not signed in") || !strings.Contains(page, "Neither box") {
		t.Errorf("neither box: signed in %v, page %s", e.GoogleSignedIn(), page)
	}
}

// Someone who signed in for the calendar with a key of their own, before
// the inbox could be read this way, goes on as they were.
func TestACalendarOnlySignInWithTheirOwnKeyGoesOn(t *testing.T) {
	e, _ := signedInToFakeGoogle(t) // their own key, the calendar's box
	if v := e.Google(); !v.OwnKey || v.Builtin || !v.Cal || v.Mail || !e.GoogleOn() {
		t.Fatalf("their own sign-in: %+v", v)
	}
	// A key built in later doesn't take over from theirs, or end their sign-in.
	builtIn(t)
	if v := e.Google(); !v.OwnKey || v.Builtin || !v.SignedIn {
		t.Errorf("a built-in key took over: %+v", v)
	}
	if _, err := e.googleAccess(context.Background()); err != nil {
		t.Errorf("their sign-in stopped working: %v", err)
	}
	if e.MailSet().On {
		t.Error("the inbox was switched on by a sign-in that never asked for it")
	}
}

// An inbox already read with an app password, perhaps at another mail
// service, is not moved to Gmail by signing in for the calendar.
func TestAnInboxOnAnAppPasswordIsLeftAlone(t *testing.T) {
	builtIn(t)
	e, g, _ := googleFor(t, bothBoxes, "sam@example.com")
	was := MailSet{On: true, User: "sam@fastmail.example", Host: "imap.fastmail.example:993", Pass: "app-pass", LastUID: 7, Validity: 3}
	e.S.Set("mail", was)
	page := signIn(t, e, g)
	if got := e.MailSet(); got != was || !e.GoogleOn() || !strings.Contains(page, "app password") {
		t.Errorf("the inbox was changed: %+v (page %s)", got, page)
	}
}

// A sign-in Google's mail server refuses is answered at once, not waited on.
func TestAMailSignInGoogleRefusesReturnsAtOnce(t *testing.T) {
	builtIn(t)
	e, g, f := googleFor(t, bothBoxes, "sam@example.com")
	signIn(t, e, g)
	f.token = "something-else"
	began := time.Now()
	err := e.CheckMail(context.Background())
	if err == nil || time.Since(began) > 5*time.Second || !strings.Contains(err.Error(), "Sign in with Google") {
		t.Fatalf("a refused sign-in: %v after %v", err, time.Since(began))
	}
	if strings.Contains(err.Error(), fakeAccess) {
		t.Error("the refusal names the token")
	}
}

// Google ends a sign-in by itself now and then. The inbox then says so, and
// a notice goes under the bell, rather than replies quietly going unnoticed.
func TestWhenGoogleEndsTheSignInTheInboxSaysSo(t *testing.T) {
	builtIn(t)
	e, g, _ := googleFor(t, bothBoxes, "sam@example.com")
	signIn(t, e, g)
	g.mu.Lock()
	g.refuse = true
	g.mu.Unlock()
	st := e.gstate()
	st.mu.Lock()
	st.access, st.expires = "", time.Time{}
	st.mu.Unlock()
	if err := e.CheckMail(context.Background()); err == nil {
		t.Fatal("the inbox was read with a sign-in Google had ended")
	}
	m := e.MailSet()
	if !m.On || m.Note == "" || !strings.Contains(m.Note, "Sign in with Google") {
		t.Errorf("the inbox doesn't say what happened: %+v", m)
	}
	notes, unread := e.Notices()
	found := false
	for _, n := range notes {
		found = found || strings.Contains(n.Title, "Google ended") && n.Page == "#/settings/connections"
	}
	if !found || unread == 0 {
		t.Errorf("no notice under the bell: %+v", notes)
	}
	if v := e.Google(); v.SignedIn || v.Note == "" {
		t.Errorf("the Google card: %+v", v)
	}
	// Said once, not every time the inbox is tried.
	before := len(notes)
	e.CheckMail(context.Background())
	e.CheckMail(context.Background())
	if after, _ := e.Notices(); len(after) != before {
		t.Errorf("the notice was repeated: %d, then %d", before, len(after))
	}
}

// The one-time word to someone the bring-over left with an address and no
// way in: only where there is a key to sign in with, and only once.
func TestTheWordThatOneSignInNowDoesIt(t *testing.T) {
	e, _ := newEngine(t)
	e.S.Set("mail", MailSet{User: "sam@example.com"})
	e.googleNudgeOnce()
	if n, _ := e.Notices(); len(n) != 0 {
		t.Fatalf("said in a copy with no key to sign in with: %+v", n)
	}
	builtIn(t)
	e.googleNudgeOnce()
	e.googleNudgeOnce()
	n, _ := e.Notices()
	if len(n) != 1 || !strings.Contains(n[0].Text, "Sign in with Google") || n[0].Page != "#/settings/connections" || strings.Contains(n[0].Title+n[0].Text, "sam@example.com") {
		t.Fatalf("the word: %+v", n)
	}
	// Not to someone who never gave an address, or whose inbox is read already.
	for _, m := range []MailSet{{}, {On: true, User: "sam@example.com", Pass: "app-pass"}} {
		e2, _ := newEngine(t)
		e2.S.Set("mail", m)
		e2.googleNudgeOnce()
		if n, _ := e2.Notices(); len(n) != 0 {
			t.Errorf("said to someone it isn't for (%+v): %+v", m, n)
		}
	}
}

func TestABuiltInKeyThatIsNotAKeyIsNone(t *testing.T) {
	t.Cleanup(func() { BuiltinGoogle = "" })
	for _, raw := range []string{"", "not base64 !", base64.StdEncoding.EncodeToString([]byte(`{"web":{"client_id":"` + fakeClient + `","client_secret":"s"}}`)), base64.StdEncoding.EncodeToString([]byte(`{"installed":{"client_id":"nope","client_secret":"s"}}`))} {
		BuiltinGoogle = raw
		if id, secret := builtinKey(); id != "" || secret != "" {
			t.Errorf("%q was taken for a key", raw)
		}
	}
	e, _ := newEngine(t)
	if _, err := e.GoogleSignIn(); err == nil {
		t.Error("signing in started with no key")
	}
}
