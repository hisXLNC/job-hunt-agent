package api

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"jobhunt/internal/brain"
	"jobhunt/internal/store"
)

// An address nobody gave waits for the person however it is written.
func TestAnAddressNobodyGaveIsFound(t *testing.T) {
	known := "Look at https://Jobs.Example.com/Tax/12 please\nacme.example"
	for body, bad := range map[string]bool{
		`{"url":"https://jobs.example.com/Tax/12"}`:            false,
		`{"url":"HTTPS://JOBS.EXAMPLE.COM/Tax/12"}`:            false,
		`{"url":"https://jobs.example.com/tAX/12"}`:            true, // letters after the host can carry a message
		`{"url":"https://evil.example/?a=1"}`:                  true,
		`{"url":"\u0068ttps:\/\/evil.example\/?a=1"}`:          true,
		`{"text":"see \u0068ttps://evil.example/x"}`:           true,
		`{"url":"HTTPS://evil.example/x"}`:                     true,
		`{"site":"evil.example/?name=sam"}`:                    true,
		`{"site":"//evil.example/x"}`:                          true,
		`{"sites":["acme.example","evil.example"]}`:            true,
		`{"site":"acme.example"}`:                              false,
		`{"address":"12 King Street, Toronto"}`:                false,
		`{"text":"I led Vertex 9.0 and S/4HANA at acme.corp"}`: false,
	} {
		if got := strangerIn([]byte(body), nil, known); (got != "") != bad {
			t.Errorf("%s: %q", body, got)
		}
	}
	if strangerIn(nil, url.Values{"url": {"https://evil.example/x"}}, known) == "" {
		t.Error("one in the question part of the call")
	}
}

// Field names in other letters did what the plain ones do, past the checks.
func TestFieldNamesAreTakenAsListedOnly(t *testing.T) {
	srv, _ := newServer(t)
	c, _, _ := srv.S.UpsertCompany(store.Company{Name: "Initech", State: "following"})
	for _, body := range []string{`{"State":"muted"}`, `{"STATE":"muted"}`, `{"\u017ftate":"muted"}`} {
		run := &assistRun{files: map[int64]bool{}}
		note := srv.assistCall(context.Background(), brain.AssistCall{Method: "PUT", Path: "/api/companies/" + fmt.Sprint(c.ID), Body: body}, run)
		if now, _ := srv.S.Company(c.ID); now.State != "following" || !strings.HasPrefix(note.Result, "Not made") {
			t.Errorf("%s: %s, %s", body, now.State, note.Result)
		}
	}
	// What a button would do is on the button.
	id, _ := srv.S.AddRole(store.Role{CompanyID: c.ID, Company: "Initech", Key: "m:1", Source: "manual", Title: "Tax Lead", Stage: "found"})
	run := &assistRun{files: map[int64]bool{}}
	srv.assistCall(context.Background(), brain.AssistCall{Method: "POST", Path: "/api/roles/" + fmt.Sprint(id) + "/no", Body: `{"why":"too far","mute":true}`}, run)
	if len(run.held) != 1 || !strings.Contains(run.held[0].Label, "Mute Initech") {
		t.Errorf("the button doesn't say it mutes: %+v", run.held)
	}
}
