package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"jobhunt/internal/store"
)

func ask(t *testing.T, srv *Server, method, path, body string, out any) int {
	t.Helper()
	res := do(srv.Handler(), call{method: method, path: path, body: body, marker: true})
	if out != nil {
		if err := json.Unmarshal(res.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body)
		}
	}
	return res.Code
}

// "Needs you 1" above an empty list: a doubtful message is of no kind, and the
// page left it out.
func TestWhatNeedsThePersonIsListed(t *testing.T) {
	srv, _ := newServer(t)
	srv.S.AddMail(store.Mail{MsgID: "a@x.example", Subject: "Your deposit", Kind: "other", State: "new", Doubts: []store.Doubt{{Level: "stop", Text: "x"}}})
	srv.S.AddMail(store.Mail{MsgID: "b@x.example", Subject: "News", Kind: "other", State: "done"})
	var got struct {
		Total, Waiting int
		Mail           []store.Mail
	}
	ask(t, srv, "GET", "/api/mail?state=new", "", &got)
	if got.Total != 1 || got.Waiting != 1 || len(got.Mail) != 1 {
		t.Errorf("%d waiting, %d listed", got.Waiting, got.Total)
	}
	ask(t, srv, "GET", "/api/mail", "", &got)
	if got.Total != 0 {
		t.Errorf("Everything lists %d that are about nothing", got.Total)
	}
}

func TestAConversationCanBeAtAPlace(t *testing.T) {
	srv, _ := newServer(t)
	at := srv.E.Now().AddDate(0, 5, 0).Unix()
	for link, want := range map[string]string{
		"307 Maple Street,  second floor": "307 Maple Street, second floor",
		"https://meet.example/abc":        "https://meet.example/abc",
		"javascript:alert(1)":             "",
		"ftp://files.example/x":           "",
		"":                                "",
	} {
		b, _ := json.Marshal(map[string]any{"kind": "chat", "title": "Coffee", "at": at, "minutes": 30, "link": link})
		var made struct{ ID int64 }
		ask(t, srv, "POST", "/api/talks", string(b), &made)
		if got, _ := srv.S.Talk(made.ID); got.Link != want {
			t.Errorf("%q is kept as %q, want %q", link, got.Link, want)
		}
	}
	// Five months ahead is coming up, and nothing behind is hidden without saying so.
	for i := range 9 {
		srv.S.AddTalk(store.Talk{Kind: "chat", Title: fmt.Sprint("Coffee ", i), At: srv.E.Now().AddDate(0, -i-1, 0).Unix(), Minutes: 30})
	}
	var got struct {
		Upcoming, Past []store.Talk
		Behind         int
	}
	ask(t, srv, "GET", "/api/talks", "", &got)
	if len(got.Upcoming) != 5 || len(got.Past) != 6 || got.Behind != 9 {
		t.Errorf("%d coming up, %d of %d behind", len(got.Upcoming), len(got.Past), got.Behind)
	}
	ask(t, srv, "GET", "/api/talks?past=all", "", &got)
	if len(got.Past) != 9 {
		t.Errorf("all of them are %d", len(got.Past))
	}
}

// The same job, whether its number is in the link's path, after the "?" or both;
// and several jobs under one number of the page's own are never mixed up.
func TestALinksNumberCanBeThereTwice(t *testing.T) {
	srv, _ := newServer(t)
	co, _, _ := srv.S.UpsertCompany(store.Company{Name: "Northwind Example Ltd"})
	for i, link := range []string{
		"https://careers.example.com/jobs/5550001?gh_jid=5550001",
		"https://careers.example.com/jobs/5550002",
		"https://page.example.com/careers?id=12",
		"https://page.example.com/careers?id=12",
		"https://emplois.example.com/offres/ing%C3%A9nieur-paie",
		"https://emplois.example.com/offres/régisseur-paie",
	} {
		if _, err := srv.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Title: fmt.Sprintf("Role %c", 'A'+i), Source: "x", Key: fmt.Sprint("x:", i), URL: link, Stage: "found"}); err != nil {
			t.Fatal(err)
		}
	}
	for page, want := range map[string]string{
		"https://careers.example.com/jobs/5550001":                       "Role A",
		"https://careers.example.com/jobs/5550001?gh_jid=5550001&src=x":  "Role A",
		"https://careers.example.com/jobs/5550002?gh_jid=5550002":        "Role B",
		"https://careers.example.com/jobs/5550002?gh_jid=5550001":        "",
		"https://page.example.com/careers?id=12":                         "",
		"https://emplois.example.com/offres/ing%C3%A9nieur-paie":         "Role E",
		"https://emplois.example.com/offres/ingénieur-paie?utm_source=x": "Role E",
		"https://emplois.example.com/offres/r%C3%A9gisseur-paie":         "Role F",
	} {
		r, ok := srv.roleByURL(page)
		if r.Title != want || ok != (want != "") {
			t.Errorf("%s: got %q, want %q", page, r.Title, want)
		}
	}
}

// A field that holds an address holds all of it: what comes after a space, a
// quote or the dot at the end of a host is sent along when it is opened.
func TestNothingRidesAlongOnAnAddress(t *testing.T) {
	known := "https://posting.example/a and posting.example/b"
	for v, bad := range map[string]bool{
		"https://posting.example/a":                 false,
		"posting.example/b":                         false,
		"https://posting.example/a Sam Rivera 0142": true,
		"https://posting.example/a'?n=Sam":          true,
		"evil.example/Sam Rivera 555 0142":          true,
		"evil.example./?n=sam":                      true,
		"https://evil.example./?n=sam":              true,
		"posting.example/b\nSam Rivera":             true,
		"12 King Street, Toronto":                   false,
	} {
		b, _ := json.Marshal(map[string]string{"url": v})
		if got := strangerIn(b, nil, known); (got != "") != bad {
			t.Errorf("%q: %q", v, got)
		}
	}
	// In a text, an address is followed by other words as a matter of course.
	if got := strangerIn([]byte(`{"text":"See https://posting.example/a for more"}`), nil, known); got != "" {
		t.Errorf("text: %q", strings.TrimSpace(got))
	}
}
