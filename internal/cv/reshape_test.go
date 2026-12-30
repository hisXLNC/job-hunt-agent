package cv

import (
	"reflect"
	"testing"
)

func sample() CV {
	return CV{
		Name:    "Sam Rivera",
		Summary: "Tax technology manager with ten years in indirect tax.",
		Sections: []Section{
			{Title: "Experience", Kind: "experience", Items: []Item{
				{Heading: "Tax Technology Manager", Org: "Northwind Group", Dates: "2019 - Present", Bullets: []string{"Managed a team of six analysts", "Led a Vertex rollout across 14 countries on SAP"}},
				{Heading: "Senior Tax Analyst", Org: "Contoso Advisory", Dates: "2015 - 2019", Bullets: []string{"Prepared VAT and GST returns"}},
				{Heading: "Co-founder", Org: "Litware Tax Tools", Dates: "2013 - 2015", Bullets: []string{"Built a VAT rate lookup used by 40 small firms"}},
				{Heading: "Accounts Assistant", Org: "Tailspin Traders", Dates: "Jun 2011 to Aug 2013", Bullets: []string{"Reconciled supplier accounts"}},
			}},
			{Title: "Education", Kind: "education", Items: []Item{{Heading: "Bachelor of Commerce", Org: "University of Jordan", Dates: "2007 - 2011"}}},
			{Title: "Core competencies", Kind: "skills", Items: []Item{{Text: "Stakeholder management, Vertex, VAT, process automation, private clients"}}},
		},
	}
}

func TestEnded(t *testing.T) {
	for dates, want := range map[string]int{
		"2015 - 2019": 2019, "Jun 2011 to Aug 2013": 2013, "2014": 2014, "03/2012 – 11/2016": 2016,
		"2019 - Present": 0, "2019 – present": 0, "2021 -": 0, "Since 2020 (current)": 0, "": 0, "three years": 0,
	} {
		y, ok := Ended(dates)
		if y != want || ok != (want != 0) {
			t.Errorf("Ended(%q) = %d, %v; want %d", dates, y, ok, want)
		}
	}
}

func TestOldJobsKeepTheTwoNewest(t *testing.T) {
	c := sample()
	if got := OldJobs(c, 2026, 10); !reflect.DeepEqual(got, []string{"s0.i2", "s0.i3"}) {
		t.Fatalf("old jobs: %v", got)
	}
	// Ten years exactly is not more than ten.
	if got := OldJobs(c, 2025, 10); !reflect.DeepEqual(got, []string{"s0.i3"}) {
		t.Fatalf("old jobs a year earlier: %v", got)
	}
	// Someone whose every job is old keeps the two most recent.
	if got := OldJobs(c, 2040, 10); !reflect.DeepEqual(got, []string{"s0.i2", "s0.i3"}) {
		t.Fatalf("all old: %v", got)
	}
}

func TestTidyPutsAJobBackInOnePiece(t *testing.T) {
	c := CV{Sections: []Section{{Kind: "experience", Items: []Item{
		{Heading: "Analyst", Org: "Contoso", Bullets: []string{"One"}},
		{Dates: "2015 - 2019", Bullets: []string{"Two"}},
		{Heading: "Clerk", Org: "Tailspin", Dates: "2011 - 2015"},
	}}}}
	got := Tidy(c).Sections[0].Items
	if len(got) != 2 || got[0].Dates != "2015 - 2019" || !reflect.DeepEqual(got[0].Bullets, []string{"One", "Two"}) {
		t.Fatalf("tidied: %+v", got)
	}
	if len(c.Sections[0].Items) != 3 {
		t.Fatal("Tidy changed the CV it was given")
	}
}

func parts(c CV) []Part {
	job := c.Sections[0].Items[0]
	return []Part{
		{ID: "summary", Kind: "summary", Before: []Lines{{Text: c.Summary}}, After: []Lines{{Text: "Tax technology manager. Ten years in indirect tax."}}},
		{ID: "s0.i0", Kind: "job", Title: NameOf(job), Before: []Lines{LinesOf(job)}, After: []Lines{{
			Text:    "Ran tax technology for the group, with a team of six analysts.",
			Bullets: []string{"Led a Vertex rollout across 14 countries on SAP, with stakeholder management across finance and IT"},
		}}},
		{ID: "s0.i2", Kind: "old", Title: NameOf(c.Sections[0].Items[2])},
		{ID: "s0.i3", Kind: "old", Title: NameOf(c.Sections[0].Items[3])},
		{ID: "s2", Kind: "skills", Before: SkillLines(c.Sections[2]), After: []Lines{{Heading: "Tools", Text: "Vertex, SAP"}}},
	}
}

func TestReshape(t *testing.T) {
	c := sample()
	out, skipped := Reshape(c, parts(c))
	if len(skipped) != 0 {
		t.Fatalf("skipped: %+v", skipped)
	}
	if out.Summary != "Tax technology manager. Ten years in indirect tax." {
		t.Errorf("summary: %q", out.Summary)
	}
	jobs := out.Sections[0].Items
	if len(jobs) != 2 || jobs[1].Org != "Contoso Advisory" {
		t.Fatalf("jobs left: %+v", jobs)
	}
	if jobs[0].Text == "" || len(jobs[0].Bullets) != 1 || jobs[0].Dates != "2019 - Present" {
		t.Errorf("first job: %+v", jobs[0])
	}
	// Nothing the skills list held is lost. "Vertex" and "Stakeholder
	// management" are in a job now and "VAT" in another; "process automation"
	// is nowhere else, and "private clients" must not be taken as found
	// because "VAT" is inside "private".
	skills := out.Sections[2].Items
	if len(skills) != 2 || skills[0].Heading != "Tools" || skills[0].Text != "Vertex, SAP" {
		t.Fatalf("skills: %+v", skills)
	}
	if skills[1].Heading != "" || skills[1].Text != "process automation, private clients" {
		t.Errorf("what was lost goes in a line of its own, not under Tools: %+v", skills[1])
	}
	if len(c.Sections[0].Items) != 4 || c.Summary == out.Summary {
		t.Error("Reshape changed the CV it was given")
	}
}

func TestReshapeLeavesAloneWhatIsSwitchedOffOrNoLongerFits(t *testing.T) {
	c := sample()
	ps := parts(c)
	ps[1].Off, ps[2].Off = true, true
	c.Summary = "A summary the person rewrote since."
	out, skipped := Reshape(c, ps)
	if len(skipped) != 1 || skipped[0].Kind != "summary" || out.Summary != c.Summary {
		t.Fatalf("skipped %+v, summary %q", skipped, out.Summary)
	}
	jobs := out.Sections[0].Items
	if len(jobs) != 3 || jobs[2].Org != "Litware Tax Tools" || len(jobs[0].Bullets) != 2 {
		t.Fatalf("jobs: %+v", jobs)
	}
	// With the first job as it was, "Stakeholder management" is nowhere
	// else, so it stays in the block too. "VAT" is still in two jobs.
	if got := out.Sections[2].Items[1].Text; got != "Stakeholder management, process automation, private clients" {
		t.Errorf("skills block: %q", got)
	}
}

func TestASkillsSectionFoldedAwayGoesUnlessSomethingWouldBeLost(t *testing.T) {
	// Everything the list held is said in a job: the section goes.
	c := sample()
	c.Sections[2].Items = []Item{{Text: "Vertex, VAT, GST"}}
	c.Sections = append(c.Sections, Section{Title: "Languages", Kind: "skills", Items: []Item{{Text: "English, Arabic"}}})
	out, skipped := Reshape(c, []Part{{ID: "s2", Kind: "skills", Before: SkillLines(c.Sections[2]), After: nil}})
	if len(skipped) != 0 || len(out.Sections) != 3 || out.Sections[2].Title != "Languages" || out.Sections[2].Items[0].Text != "English, Arabic" {
		t.Fatalf("skipped %+v, sections %+v", skipped, out.Sections)
	}
	// Something no job says: it stays where it was, and not under Languages.
	c = sample()
	c.Sections = append(c.Sections, Section{Title: "Languages", Kind: "skills", Items: []Item{{Text: "English, Arabic"}}})
	out, _ = Reshape(c, []Part{{ID: "s2", Kind: "skills", Before: SkillLines(c.Sections[2]), After: nil}})
	if len(out.Sections) != 4 || out.Sections[2].Items[0].Text != "Stakeholder management, process automation, private clients" || out.Sections[3].Items[0].Text != "English, Arabic" {
		t.Fatalf("skills: %+v", out.Sections[2:])
	}
}

func TestLostAndAdded(t *testing.T) {
	before := "Led a Vertex rollout across 14 countries on SAP S/4HANA, handling 2,000,000 invoices and a USD 1.2 million budget"
	if got := Lost(before, "Led the Vertex rollout on SAP S/4HANA in 14 countries: 2000000 invoices, USD 1.2 million budget"); len(got) != 0 {
		t.Errorf("nothing was lost, got %v", got)
	}
	if got := Lost(before, "Led a rollout in many countries on SAP"); !reflect.DeepEqual(got, []string{"1.2", "14", "2000000", "4", "USD"}) {
		t.Errorf("lost: %v", got)
	}
	if got := Added(before, "Cut the close by 30% across 14 countries since 2019", "2019 - Present"); !reflect.DeepEqual(got, []string{"30"}) {
		t.Errorf("added: %v", got)
	}
}

func TestTerms(t *testing.T) {
	got := Terms([]Lines{{Heading: "Tools", Text: "SAP S/4HANA, Vertex; Power BI | SQL"}, {Bullets: []string{"VAT / GST", "vertex"}}})
	if want := []string{"SAP S/4HANA", "Vertex", "Power BI", "SQL", "VAT", "GST"}; !reflect.DeepEqual(got, want) {
		t.Errorf("terms: %v", got)
	}
}
