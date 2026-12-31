package llm

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAnExpiredSignInIsRecognised(t *testing.T) {
	for _, msg := range []string{
		"Failed to authenticate: OAuth session expired and could not be refreshed",
		"Not logged in · Please run /login",
		"Invalid API key · Fix external API key",
		"API Error: 401 OAuth token has expired",
		"OAuth token revoked · Please run /login",
	} {
		var auth *AuthError
		if err := classifyCLI(msg); !errors.As(err, &auth) || !auth.SignedOut {
			t.Errorf("%q is a sign-in that ran out, not %T", msg, err)
		}
	}
	for _, msg := range []string{"Claude Code stopped: error_max_structured_output_retries", "You've hit your limit · resets 6am", "Overloaded",
		"There's an issue with the selected model (x). It may not exist or you may not have access to it."} {
		var auth *AuthError
		if err := classifyCLI(msg); errors.As(err, &auth) && auth.SignedOut {
			t.Errorf("%q says nothing about the sign-in", msg)
		}
	}
}

// Once the sign-in ran out, the program's own requests stop being sent; the
// person's go through, and the first that works ends the pause.
func TestAnExpiredSignInPausesOwnWork(t *testing.T) {
	type own struct{}
	asked, working, told, back := 0, false, 0, 0
	m := &Metered{
		Pick: func() (Engine, error) {
			return Func(func(context.Context, Request) (Response, error) {
				asked++
				if !working {
					return Response{}, &AuthError{Msg: "signed out", SignedOut: true}
				}
				return Response{Text: "{}"}, nil
			}), nil
		},
		Own:       func(ctx context.Context) bool { return ctx.Value(own{}) != nil },
		SignedOut: func(string) { told++ },
		Back:      func() { back++ },
	}
	mine, theirs := context.WithValue(context.Background(), own{}, true), context.Background()
	for range 50 {
		_, err := m.Do(mine, Request{Task: "read_role"})
		var auth *AuthError
		if !errors.As(err, &auth) {
			t.Fatalf("got %v", err)
		}
	}
	if asked != 1 || told != 1 {
		t.Fatalf("asked %d times and told %d times, want once each", asked, told)
	}
	if out, _ := m.SignInNeeded(); !out {
		t.Error("the sign-in is needed")
	}
	m.Do(theirs, Request{Task: "letter"})
	if asked != 2 {
		t.Error("what the person asks for is tried")
	}
	m.WakeSoon(0)
	time.Sleep(5 * time.Millisecond)
	m.Do(mine, Request{Task: "read_role"})
	if asked != 3 {
		t.Error("tried again after the wait")
	}
	working = true
	if _, err := m.Do(theirs, Request{Task: "test"}); err != nil || back != 1 {
		t.Errorf("it works again: %v, told %d times", err, back)
	}
	if _, err := m.Do(mine, Request{Task: "read_role"}); err != nil {
		t.Errorf("own work goes on: %v", err)
	}
	if out, _ := m.SignInNeeded(); out || back != 1 {
		t.Error("nothing is needed any more")
	}
}
