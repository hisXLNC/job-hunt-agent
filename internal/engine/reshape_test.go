package engine

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/cv"
	"jobhunt/internal/store"
)

// A longer CV than the usual one: a business that ended with no word on how,
// a job that ended long ago, and a list of competencies.
const longCV = `Sam Rivera
Dubai, United Arab Emirates | sam@example.com | +971 50 000 0000

Summary
Tax technology manager with ten years of experience implementing indirect tax engines and e-invoicing for multinational groups.

Experience

Tax Technology Manager
Northwind Group, Dubai
2019 - Present
- Managed finance stakeholders across the group
- Led the implementation of a Vertex indirect tax engine across 14 countries on SAP S/4HANA
- Automated VAT return preparation with Alteryx, cutting the monthly close by four days

Senior Tax Analyst
Contoso Advisory, Dubai
2015 - 2019
- Prepared VAT and GST returns for clients in retail and logistics
- Designed tax determination logic in SAP for a regional retailer

Co-founder
Litware Tax Labs, Dubai
2012 - 2014
- Built a VAT rate lookup used by 40 small firms

Accounts Assistant
Tailspin Traders, Amman
2009 - 2012
- Reconciled supplier accounts

Education
Bachelor of Commerce, Accounting
University of Jordan
2005 - 2009

Core Competencies
SAP S/4HANA, Vertex, Alteryx, VAT, GST, stakeholder management, process automation, team leadership
`

func reshapeEngine(t *testing.T) (*Engine, int64, int64, int64) {
	t.Helper()
	e, w := newEngine(t)
	ctx := context.Background()
	c, _, err := e.AddCV(ctx, "Sam Rivera CV.txt", []byte(longCV))
	if err != nil {
		t.Fatal(err)
	}
	p := e.S.Profile()
	p.City, p.Country, p.SetupDone = "Toronto", "Canada", true
	e.S.SaveProfile(p)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	e.Now = func() time.Time { return now }
	e.S.Now = func() time.Time { return now }
	if _, _, err := e.S.UpsertCompany(store.Company{Name: "Acme Corp", State: "following", BoardKind: "greenhouse", BoardToken: "acme"}); err != nil {
		t.Fatal(err)
	}
	if err := e.SetCVSet(c.ID, CVSet{Titles: []string{"Tax Technology Manager"}, Keywords: []string{"Vertex"}, LetterStyle: "formal"}); err != nil {
		t.Fatal(err)
	}
	w.jobs = []map[string]any{job(1, "Tax Technology Manager", "Toronto, ON", goodAd), job(2, "Indirect Tax Technology Lead", "Toronto, ON", goodAd)}
	if err := e.Search(ctx, "full"); err != nil {
		t.Fatal(err)
	}
	roles, _, _ := e.S.Roles(store.RoleFilter{Stages: []string{"ready"}, Limit: 10})
	if len(roles) != 2 {
		t.Fatalf("want two prepared roles, got %d", len(roles))
	}
	sent, waiting := roles[0].ID, roles[1].ID
	if err := e.MarkApplied(sent, "site"); err != nil {
		t.Fatal(err)
	}
	return e, c.ID, sent, waiting
}

func TestACVIsSaidAgainAndTheOneAlreadySentStaysAsItWas(t *testing.T) {
	e, first, sent, waiting := reshapeEngine(t)
	ctx := context.Background()
	was, _ := e.S.CV(first)
	name := was.Name
	names := func(cvs []store.CV) (out []string) {
		for _, c := range cvs {
			out = append(out, fmt.Sprintf("%d %s (aside for %d)", c.ID, c.Name, c.Aside))
		}
		return
	}
	_, sentBefore, _, err := e.RoleCV(sent)
	if err != nil {
		t.Fatal(err)
	}

	if err := e.BuildReshape(ctx, first); err != nil {
		t.Fatal(err)
	}
	doc, ok := e.Reshape(first)
	if !ok {
		t.Fatal("nothing proposed")
	}
	kinds := map[string][]int{}
	for i, p := range doc.Parts {
		kinds[p.Kind] = append(kinds[p.Kind], i)
	}
	if len(kinds["job"]) == 0 || len(kinds["old"]) != 2 || len(kinds["skills"]) != 1 {
		t.Fatalf("parts: %+v", doc.Parts)
	}
	if p := doc.Parts[kinds["old"][0]]; p.Title != "Co-founder, Litware Tax Labs, Dubai (2012 - 2014)" || !strings.Contains(p.Why, "Ended in 2014") {
		t.Errorf("old job: %+v", p)
	}
	// The business being left off is not asked about; nothing else ended
	// without saying how, so nothing is asked.
	if len(doc.Asked) != 0 {
		t.Errorf("asked %v", doc.Asked)
	}
	// Nothing has changed yet.
	if cvs, _ := e.S.CVs(); len(cvs) != 1 || cvs[0].ID != first {
		t.Fatalf("CVs before the press: %d", len(cvs))
	}

	// The person keeps the business on and makes the new form.
	if err := e.SetReshapePart(first, kinds["old"][0], true); err != nil {
		t.Fatal(err)
	}
	id, redoing, err := e.ApplyReshape(first)
	if err != nil || id == 0 || redoing != 1 {
		t.Fatalf("apply: %d %d %v", id, redoing, err)
	}
	waitJob(t, e, "cvredo")

	cvs, _ := e.S.CVs()
	aside, _ := e.S.CVsAside()
	if len(cvs) != 1 || cvs[0].ID != id || cvs[0].Name != name {
		t.Fatalf("in use: %v", names(cvs))
	}
	if len(aside) != 1 || aside[0].ID != first || aside[0].Aside != id || aside[0].Name != name+" (earlier form)" {
		t.Fatalf("set aside: %v", names(aside))
	}
	if set := e.CVSet(id); !reflect.DeepEqual(set.Titles, []string{"Tax Technology Manager"}) || set.LetterStyle != "formal" {
		t.Errorf("the new form takes what was set for the old one: %+v", set)
	}
	if p := e.Person(); len(p.CVs) != 1 || p.CVs[0].ID != id || strings.Contains(p.Block(), "Tailspin") {
		t.Errorf("Claude is shown only the form in use")
	}
	m, _ := e.CVModel(id)
	text := cv.Text(m)
	if strings.Contains(text, "Tailspin") || !strings.Contains(text, "Litware") {
		t.Errorf("the old job goes and the one kept on stays:\n%s", text)
	}
	if got := m.Sections[0].Items[0].Bullets[0]; !strings.HasPrefix(got, "Led the implementation") {
		t.Errorf("first line of the first job: %q", got)
	}
	// Nothing the competencies list held is lost.
	for _, term := range []string{"SAP S/4HANA", "Vertex", "Alteryx", "VAT", "GST", "stakeholder management", "process automation", "team leadership"} {
		if !strings.Contains(strings.ToLower(text), strings.ToLower(term)) {
			t.Errorf("%q is gone from the CV", term)
		}
	}

	// The role still waiting was written again from the new form; the one
	// already sent reads exactly as it did.
	_, _, wdoc, err := e.RoleCV(waiting)
	if err != nil || wdoc.CVID != id {
		t.Fatalf("the waiting role: cv %d, %v", wdoc.CVID, err)
	}
	_, sentAfter, sdoc, err := e.RoleCV(sent)
	if err != nil || sdoc.CVID != first || !reflect.DeepEqual(sentBefore, sentAfter) {
		t.Fatalf("the CV already sent changed (cv %d, %v)", sdoc.CVID, err)
	}

	// A role not yet sent that still names the earlier form (saved for later
	// when the new form was made, say) is written from the form in use the
	// next time it is prepared, and choosing the earlier form for it lands on
	// the form in use.
	wr, _ := e.S.Role(waiting)
	rd := readingOf(wr)
	rd.CVID = first
	e.S.SetReading(waiting, wr.Fit, wr.Band, rd)
	if err := e.Prepare(ctx, waiting); err != nil {
		t.Fatal(err)
	}
	if _, _, wdoc, _ = e.RoleCV(waiting); wdoc.CVID != id {
		t.Errorf("prepared from the earlier form: cv %d", wdoc.CVID)
	}
	if wr, _ = e.S.Role(waiting); readingOf(wr).CVID != id {
		t.Errorf("the role still names the earlier form")
	}
	if err := e.SwitchCV(ctx, waiting, first); err != nil {
		t.Fatal(err)
	}
	if _, _, wdoc, _ = e.RoleCV(waiting); wdoc.CVID != id {
		t.Errorf("switched to the earlier form: cv %d", wdoc.CVID)
	}

	// The earlier form is what the sent role is rebuilt from: it is neither
	// removed nor replaced.
	if _, err := e.RemoveCV(first); err == nil {
		t.Error("an earlier form was removed")
	}
	if _, err := e.ReplaceCV(ctx, first, "other.txt", []byte(longCV)); err == nil {
		t.Error("an earlier form was replaced")
	}
	// A form set aside is not said again or made from again.
	if err := e.StartReshape(first); err == nil {
		t.Error("an earlier form was said again")
	}
	if _, _, err := e.ApplyReshape(first); err == nil {
		t.Error("a second form was made from the earlier one")
	}

	// Going back: the earlier form is in use again under its own name, the
	// new one is kept aside, and the waiting role is written from it again.
	n, err := e.UseCVAgain(first)
	if err != nil || n != 1 {
		t.Fatalf("back: %d %v", n, err)
	}
	waitJob(t, e, "cvredo")
	cvs, _ = e.S.CVs()
	aside, _ = e.S.CVsAside()
	if len(cvs) != 1 || cvs[0].ID != first || cvs[0].Name != name || len(aside) != 1 || aside[0].ID != id || aside[0].Name != name+" (earlier form)" {
		t.Fatalf("after going back: in use %v, aside %v", names(cvs), names(aside))
	}
	if _, _, wdoc, _ = e.RoleCV(waiting); wdoc.CVID != first {
		t.Errorf("the waiting role is on cv %d", wdoc.CVID)
	}
	if _, sentAfter, _, _ = e.RoleCV(sent); !reflect.DeepEqual(sentBefore, sentAfter) {
		t.Error("the CV already sent changed on going back")
	}
}

func TestWhatOnlyThePersonKnowsIsAskedOnce(t *testing.T) {
	e, _ := newEngine(t)
	ctx := context.Background()
	// The business ended inside the last ten years, so it stays on and is asked about.
	c, _, err := e.AddCV(ctx, "Sam Rivera CV.txt", []byte(strings.Replace(longCV, "2012 - 2014", "2017 - 2019", 1)))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	e.Now = func() time.Time { return now }
	for i := 0; i < 2; i++ {
		if err := e.BuildReshape(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	doc, _ := e.Reshape(c.ID)
	qs, _ := e.S.OpenQuestions()
	var asked []store.Question
	for _, q := range qs {
		if strings.HasPrefix(q.Key, "cvend:") {
			asked = append(asked, q)
		}
	}
	if len(doc.Asked) != 1 || len(asked) != 1 || !strings.Contains(asked[0].Text, "Litware Tax Labs") {
		t.Fatalf("asked %v, open %+v", doc.Asked, asked)
	}
	// The answer is kept as a fact, for the CV and for letters.
	if err := e.Answer(asked[0].ID, "We closed it in 2019 when the two of us took full-time jobs."); err != nil {
		t.Fatal(err)
	}
	facts, _ := e.S.Facts()
	found := false
	for _, f := range facts {
		found = found || strings.Contains(f.Text, "We closed it in 2019")
	}
	if !found {
		t.Errorf("the answer was not kept: %+v", facts)
	}
}

func TestNothingToMakeWithEverythingSwitchedOff(t *testing.T) {
	e, first, _, _ := reshapeEngine(t)
	if err := e.BuildReshape(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	doc, _ := e.Reshape(first)
	for i := range doc.Parts {
		e.SetReshapePart(first, i, true)
	}
	if _, _, err := e.ApplyReshape(first); err == nil {
		t.Fatal("a new form was made with every change switched off")
	}
	if cvs, _ := e.S.CVs(); len(cvs) != 1 {
		t.Fatalf("CVs: %d", len(cvs))
	}
}
