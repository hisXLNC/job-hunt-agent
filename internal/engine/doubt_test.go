package engine

import (
	"context"
	"strings"
	"testing"

	"jobhunt/internal/store"
)

// free writes a free mail service's address, which stands as FREE here: the
// public code holds no address anybody could have.
func free(s string) string { return strings.ReplaceAll(s, "@FREE", "@"+freeMail[0]) }

func applied(t *testing.T, e *Engine, name, site string) (company, role int64) {
	t.Helper()
	c, _, err := e.S.UpsertCompany(store.Company{Name: name, Site: site})
	if err != nil {
		t.Fatal(err)
	}
	id, err := e.S.AddRole(store.Role{CompanyID: c.ID, Company: name, Key: name, Title: "Operations Manager", Stage: "applied", Fit: 80})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID, id
}

func TestDoubtsAboutWhoItIsFrom(t *testing.T) {
	e, _ := newEngine(t)
	co, _ := applied(t, e, "Harbourfront Bank", "https://www.harbourfrontbank.com/careers")
	applied(t, e, "Northlight Retail", "https://northlight-retail.co.uk")
	for _, c := range []struct {
		from, level, words string
		co                 int64
		proof              mailProof
	}{
		// Honest ones.
		{from: "dana@harbourfrontbank.com", co: co}, {from: "dana@mail.harbourfrontbank.com", co: co}, {from: "talent@eu.northlight-retail.co.uk"},
		{from: "no-reply@us.greenhouse-mail.io", co: co}, {from: "harbourfrontbank@myworkday.com", co: co, proof: mailProof{replyTo: "x@FREE"}},
		{from: "sam.lee@cedarpine-recruiting.example"}, {from: "dana@harbourfrontbank.ca", co: co}, {from: "friend@FREE"}, {from: ""},
		{from: "dana@harbourfrontbank.com", co: co, proof: mailProof{replyTo: "jobs@harbourfrontbank.com"}},
		{from: "dana@harbourfront.org"}, {from: "a@bank.example"},
		// Made to look like the employer.
		{"dana@harbourfr0ntbank.com", doubtStop, "looks like Harbourfront Bank's own site", co, mailProof{}},
		{"dana@harbourfrontbamk.com", doubtStop, "looks like", co, mailProof{}}, {"dana@harbourfrontban.com", doubtStop, "looks like", 0, mailProof{}},
		{"dana@habrourfrontbank.com", doubtStop, "looks like", co, mailProof{}}, {"dana@harbourfrontbank.top", doubtStop, "looks like", co, mailProof{}},
		{"hr@northllght-retail.co.uk", doubtStop, "Northlight Retail", 0, mailProof{}}, {"hr@mail.harbourfrontbamk.com", doubtStop, "harbourfrontbamk.com", co, mailProof{}},
		{"dana@xn--harbourfrntbank-9ib.com", doubtStop, "only look like", co, mailProof{}}, {"dana@harbоurfrontbank.com", doubtStop, "only look like", co, mailProof{}},
		{"hr@harbourfrontbank-careers.com", doubtCheck, "second address", co, mailProof{}}, {"harbourfront.hr@FREE", doubtCheck, "free address", co, mailProof{}},
		{"dana@harbourfrontbank.com", doubtStop, "could not confirm", co, mailProof{failed: true}},
		{"dana@harbourfrontbank.com", doubtStop, "would go to hbank.hr@FREE", co, mailProof{replyTo: "hbank.hr@FREE"}},
	} {
		c.from, c.words, c.proof.replyTo = free(c.from), free(c.words), free(c.proof.replyTo)
		got := e.doubts(store.Mail{FromName: "Dana", FromAddr: c.from, CompanyID: c.co, Subject: "Your application", Body: "Could we talk on Tuesday?"}, c.proof)
		switch {
		case c.level == "" && len(got) != 0:
			t.Errorf("%s: %+v", c.from, got)
		case c.level != "" && (len(got) == 0 || got[0].Level != c.level || !strings.Contains(got[0].Text, c.words)):
			t.Errorf("%s: want %s %q, got %+v", c.from, c.level, c.words, got)
		}
	}
}

func TestDoubtsAboutWhatItAsks(t *testing.T) {
	e, _ := newEngine(t)
	for _, c := range []struct{ kind, body, level, words string }{
		// What employers do write.
		{"interview", "We'd like to set up a video interview on Teams. Please bring photo ID to the office on the day.", "", ""},
		{"receipt", "Thank you for applying. We never ask for payment or your social insurance number. Beware of fraud: our recruiters don't use WhatsApp or Telegram to interview.", "", ""},
		{"question", "What salary are you looking for, and are you legally entitled to work in Canada? The deposits team reports to you.", "", ""},
		{"receipt", "Your verification code is 482913. Enter it on our careers site to finish your application.", "", ""},
		{"interview", "The role covers crypto custody and payment products, and the bank account opening journey.", "", ""},
		{"interview", "You'd need experience with credit card products, wire payments and crypto wallets, and you'd send reports to the board.", "", ""},
		{"interview", "There is no fee to apply. The training is free of charge and we reimburse travel.", "", ""},
		// What they don't.
		{"offer", "Congratulations! To start, pay a small registration fee of $75 for your training.", doubtStop, "asks you to pay"},
		{"person", "Kindly send the money by wire transfer today.", doubtStop, "asks you to pay"},
		{"person", "Please buy three gift cards and send me the numbers.", doubtStop, "gift cards"},
		{"offer", "We will mail you a check to purchase your home office equipment. Deposit the check and keep $300.", doubtStop, ""},
		{"question", "To go ahead we need your SIN and a copy of your passport.", doubtStop, "before there is an offer"},
		{"offer", "Attached is your offer. Please reply with your bank account details for payroll.", doubtCheck, "identity or bank details"},
		{"person", "Please send us the 6-digit code you just received.", doubtStop, "asks for a code"},
		{"interview", "The interview is on Telegram. Add the hiring manager @hr_dana.", doubtCheck, "chat app"},
		{"offer", "You have been hired immediately, no interview required.", doubtCheck, "very easily"},
	} {
		got := e.doubts(store.Mail{FromAddr: "dana@cedarpine.example", Kind: c.kind, Body: c.body}, mailProof{})
		switch {
		case c.level == "" && len(got) != 0:
			t.Errorf("%q: %+v", c.body, got)
		case c.level != "" && (len(got) == 0 || got[0].Level != c.level || !strings.Contains(got[0].Text, c.words)):
			t.Errorf("%q: want %s %q, got %+v", c.body, c.level, c.words, got)
		}
	}
}

func TestProofComesFromThePersonsOwnMailService(t *testing.T) {
	head := func(lines ...string) mailProof {
		return proofOf([]byte(strings.Join(append(lines, "From: a@example.com", "", "Hello"), "\r\n")))
	}
	if !head("Authentication-Results: mx.example.net; dkim=none; dmarc=fail (p=NONE) header.from=example.com").failed {
		t.Error("a failure was missed")
	}
	if head("Authentication-Results: mx.example.net; dmarc=pass", "Authentication-Results: far.example; dmarc=fail").failed {
		t.Error("the sender's own line was believed")
	}
	if got := head(free("Reply-To: Dana <Dana.HR@FREE>")).replyTo; got != free("dana.hr@FREE") {
		t.Error(got)
	}
}

// A message that isn't from whom it says moves nothing: the role stays where
// it was, nothing is booked, and the message waits for the person.
func TestAFakeOfferMovesNothing(t *testing.T) {
	e, _ := newEngine(t)
	setUp(t, e)
	co, role := applied(t, e, "Harbourfront Bank", "https://harbourfrontbank.com")
	fake := store.Mail{MsgID: "1", FromName: "Harbourfront Bank", FromAddr: "hr@harbourfrontbamk.com", CompanyID: co, Subject: "Your interview with Harbourfront Bank", Body: "We would like to invite you to an interview. Pay a registration fee of $50 first."}
	if err := e.takeMail(context.Background(), fake, mailProof{}); err != nil {
		t.Fatal(err)
	}
	r, _ := e.S.Role(role)
	list, _, _ := e.S.Mails(store.MailFilter{State: "new"})
	if r.Stage != "applied" || len(list) != 1 || len(list[0].Doubts) != 2 || list[0].Doubts[0].Level != doubtStop || list[0].Next != doubtNext {
		t.Fatalf("stage %s, %+v", r.Stage, list)
	}
	real := fake
	real.MsgID, real.FromAddr, real.Body = "2", "hr@harbourfrontbank.com", "We would like to invite you to an interview."
	if err := e.takeMail(context.Background(), real, mailProof{}); err != nil {
		t.Fatal(err)
	}
	if r, _ := e.S.Role(role); r.Stage != "interview" {
		t.Errorf("an honest one moved it to %s", r.Stage)
	}
}

func TestOldMessagesAreLookedAtOnce(t *testing.T) {
	e, _ := newEngine(t)
	id, _, _ := e.S.AddMail(store.Mail{MsgID: "1", FromAddr: "a@b.example", Body: "Please buy a gift card and send me the code.", Kind: "person"})
	e.doubtOld()
	if m, _ := e.S.Mail(id); !isStop(m.Doubts) || m.Next != doubtNext {
		t.Errorf("%+v", m.Doubts)
	}
	e.S.MailDoubts(id, nil)
	e.doubtOld()
	if m, _ := e.S.Mail(id); len(m.Doubts) != 0 {
		t.Error("looked twice")
	}
}
