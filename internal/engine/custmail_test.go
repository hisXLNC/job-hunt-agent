package engine

import (
	"context"
	"testing"

	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

func TestMailToACustomerIsToldFromMailAboutAJob(t *testing.T) {
	for _, c := range []struct {
		name, addr, subject string
		customer            bool
	}{
		{"Sam Okoro via TestFlight", "testflight_no_reply@email.acme.example", "Word Garden 1.0 (20) for iOS is now available to test.", true},
		{"Sam Okoro via TestFlight", "testflight_no_reply@email.acme.example", "Job Finder 1.0 (3) for iOS is now available to test.", true},
		{"App Store Connect", "no_reply@email.acme.example", "App Store Connect API Access Request Approved", true},
		{"Acme", "appleid@id.acme.example", "Your Acme\u00a0Account information has been updated", true},
		{"Acme Store", "your_order_ca@orders.acme.example", "Your order is being processed W100", true},
		{"Acme", "no-reply@accounts.acme.example", "Security alert", true},
		{"Acme.example", "auto-confirm@acme.example", "Ordered 8 items: Electronics and more", true},
		{"Acme", "do-not-reply@acme.example", "Your Gift Cards were sent!", true},
		{"Maple Ltd", "receipts+acct_1@acme.example", "Your Maple Ltd receipt #17", true},
		{"Acme", "acme@acme.example", "A new device is using your account", true},

		{"Acme", "acme@acme.example", "Can we talk on Tuesday?", false},
		{"Dana Hill", "dana@acme.example", "Your account of our talk", false},
		{"Dana Hill", "dana.hill@email.acme.example", "Your order of preference for a talk", false},
		{"Acme", "no-reply@acme.example", "Your application for Account Manager", false},
		{"Acme", "no-reply@acme.example", "Security code for your candidate account", false},
		{"Acme", "no-reply@acme.example", "Next steps", false},
		{"Acme HR", "hr.notifications@acme.example", "Acme - Senior Project Manager (Payments) - R1700", false},
		{"Acme-WorkdayActionRequired", "mailbox.acme-workdayactionrequired@acme.example", "Your order of business", false},
		{"Human Resources", "communication@talentacquisition.acme.example", "Product Owner", false},
		{"Acme", "acme@myworkday.com", "Your account has been updated", false},
	} {
		if got := customerMail(c.name, c.addr, c.subject); got != c.customer {
			t.Errorf("%s <%s> %q: customer %v, want %v", c.name, c.addr, c.subject, got, c.customer)
		}
	}
}

// A shop that also hires: its notices are not opened, not shown and not sent
// to Claude. One nobody can tell from its envelope waits without being shown,
// and is read when Claude is back.
func TestAnEmployersNoticesToItsCustomersStayOutOfReplies(t *testing.T) {
	e, _, _, _ := mailEngine(t, map[int]string{
		1: mailWith("t@acme.example", `"Sam Okoro via TestFlight" <testflight_no_reply@email.acme.example>`, "Acme Corp: Word Garden 1.0 is now available to test.", "Open TestFlight to install it."),
		2: mailWith("s@acme.example", `"Acme Corp" <no-reply@acme.example>`, "Acme Corp: a note for you", "The new colours are here."),
		3: mailWith("n@acme.example", `"Acme Corp" <no-reply@acme.example>`, "Acme Corp: next steps", "We would like to invite you to an interview."),
	})
	away := true
	asked := mailReader(e, func(string, int) error {
		if away {
			return &llm.AuthError{Msg: "signed out", SignedOut: true}
		}
		return nil
	})
	// What an earlier version had put under Replies.
	old := store.Mail{MsgID: "o@acme.example", FromName: "Sam Okoro via TestFlight", FromAddr: "testflight_no_reply@email.acme.example", Subject: "Word Garden 0.9 is now available to test.", Body: "Open it.", Kind: "person", State: "new", Summary: mailUnreadSummary}
	id, _, err := e.S.AddMail(old)
	if err != nil {
		t.Fatal(err)
	}
	e.Keep("mail", mailNoticeTitle(old), old.Subject, "#/replies")
	e.S.Set("mail", gmailSet())
	if err := e.CheckMail(unasked(context.Background())); err != nil {
		t.Fatal(err)
	}
	if m, _ := e.S.Mail(id); m.State != "done" || m.Kind != "other" || m.Body != "" {
		t.Errorf("the old one leaves Replies: %+v", m)
	}
	mails, total, _ := e.S.Mails(store.MailFilter{State: "new"})
	if total != 1 || mails[0].MsgID != "n@acme.example" {
		t.Errorf("only the one about a job is shown: %+v", mails)
	}
	notices, _ := e.Notices()
	for _, n := range notices {
		if n.Text == old.Subject || n.Text == "Acme Corp: a note for you" {
			t.Errorf("still under the bell: %+v", n)
		}
	}
	if e.S.MailSeen("t@acme.example") {
		t.Error("the app's notice isn't taken in at all")
	}
	away = false
	e.meter.Wake()
	if err := e.CheckMail(unasked(context.Background())); err != nil {
		t.Fatal(err)
	}
	if asked("Acme Corp: a note for you") == 0 {
		t.Error("the one nobody could tell is read in the end")
	}
	if asked("Acme Corp: Word Garden 1.0 is now available to test.") != 0 {
		t.Error("Claude is not asked about an app's notice")
	}
	if later := e.mailLater(); len(later) != 0 {
		t.Errorf("left behind: %v", later)
	}
}
