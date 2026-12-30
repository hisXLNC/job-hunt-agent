package brain

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"jobhunt/internal/cv"
	"jobhunt/internal/llm"
)

func reshapeCV() cv.CV {
	return cv.CV{
		Name:    "Sam Rivera",
		Summary: "Results-driven tax technology manager with ten years in indirect tax.",
		Sections: []cv.Section{
			{Title: "Experience", Kind: "experience", Items: []cv.Item{
				{Heading: "Tax Technology Manager", Org: "Northwind Group", Dates: "2019 - Present", Bullets: []string{"Managed a team of six analysts", "Led a Vertex rollout across 14 countries on SAP"}},
				{Heading: "Co-founder", Org: "Litware Tax Tools", Dates: "2016 - 2019", Bullets: []string{"Built a VAT rate lookup used by 40 small firms"}},
				{Heading: "Accounts Assistant", Org: "Tailspin Traders", Dates: "2011 - 2014", Bullets: []string{"Reconciled supplier accounts"}},
			}},
			{Title: "Core competencies", Kind: "skills", Items: []cv.Item{{Text: "Stakeholder management, Vertex, VAT, process automation, SAP, team leadership"}}},
		},
	}
}

// answers gives the task's answers in turn and counts the calls.
func answers(t *testing.T, calls *int, prompts *[]llm.Request, outs ...reshapeOut) *Brain {
	return &Brain{LLM: llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
		if req.Task != "reshape" {
			t.Fatalf("task %q", req.Task)
		}
		*prompts = append(*prompts, req)
		i := min(*calls, len(outs)-1)
		*calls++
		b, _ := json.Marshal(outs[i])
		return llm.Response{Text: string(b)}, nil
	})}
}

func good() reshapeOut {
	return reshapeOut{
		Summary: "Tax technology manager. Ten years in indirect tax.",
		Jobs: []reshapeJob{
			{ID: "s0.i0", Text: "Ran tax technology for the group with a team of six analysts.", Bullets: []string{"- Led a Vertex rollout across 14 countries on SAP"}, Why: "Says what the job was first."},
			{ID: "s0.i2", Text: "Should never be offered: this job is being left off.", Bullets: []string{"Reconciled supplier accounts"}},
			{ID: "s1.i0", Text: "Not a job."},
			{ID: "s0.i9", Text: "No such job."},
		},
		Skills: []reshapeSkills{{ID: "s1", Groups: []reshapeGroup{{Heading: "Systems", Text: "Vertex, SAP"}}, Why: "The rest are in the jobs."}},
		Questions: []reshapeQ{
			{ID: "s0.i0", Question: "A job that is still going has no ending to ask about."},
			{ID: "s0.i1", Question: "What became of Litware Tax Tools after 2019?"},
			{ID: "s0.i2", Question: "Left off, so not asked."},
		},
	}
}

func TestReshapeOffersOnlyWhatHolds(t *testing.T) {
	var calls int
	var reqs []llm.Request
	b := answers(t, &calls, &reqs, good())
	got, err := b.Reshape(context.Background(), Person{}, reshapeCV(), map[string]bool{"s0.i2": true})
	if err != nil || calls != 1 {
		t.Fatalf("err %v, calls %d", err, calls)
	}
	if len(got.Parts) != 3 || got.Parts[0].Kind != "summary" || got.Parts[1].ID != "s0.i0" || got.Parts[2].Kind != "skills" {
		t.Fatalf("parts: %+v", got.Parts)
	}
	job := got.Parts[1]
	if job.Title != "Tax Technology Manager, Northwind Group (2019 - Present)" || len(job.Before[0].Bullets) != 2 || job.After[0].Bullets[0] != "Led a Vertex rollout across 14 countries on SAP" {
		t.Errorf("job part: %+v", job)
	}
	if len(got.Questions) != 1 || got.Questions[0].ID != "s0.i1" || got.Questions[0].Title != "Co-founder, Litware Tax Tools (2016 - 2019)" {
		t.Errorf("questions: %+v", got.Questions)
	}
	// What Claude is told: how it must read, the jobs by address, and never
	// the job that is being left off.
	req := reqs[0]
	if !strings.Contains(req.System, "How it must read") || !strings.Contains(req.Prompt, "[s0.i1] Co-founder, Litware Tax Tools (2016 - 2019)") || !strings.Contains(req.Prompt, "[s1] Core competencies") {
		t.Errorf("prompt:\n%s", req.Prompt)
	}
	if strings.Contains(req.Prompt, "Tailspin") {
		t.Error("a job being left off was shown")
	}
}

func TestAJobSaidAgainKeepsEveryNumberAndAddsNone(t *testing.T) {
	bad := good()
	bad.Jobs[0].Bullets = []string{"Led a Vertex rollout across many countries on SAP, cutting the close by 30%"}
	bad.Summary = "Tax technology manager with 12 years in indirect tax."
	var calls int
	var reqs []llm.Request

	// Wrong both times: neither is offered. The rest of the answer still is.
	b := answers(t, &calls, &reqs, bad)
	got, _ := b.Reshape(context.Background(), Person{}, reshapeCV(), nil)
	if calls != 2 {
		t.Fatalf("calls %d: an answer with something wrong is sent back once", calls)
	}
	for _, p := range got.Parts {
		if p.ID == "s0.i0" || p.Kind == "summary" {
			t.Errorf("offered a part that lost or gained a fact: %+v", p)
		}
	}
	if !strings.Contains(reqs[1].Prompt, "lost: 14") || !strings.Contains(reqs[1].Prompt, "a number the CV does not: 12") {
		t.Errorf("the second go was not told what was wrong:\n%s", reqs[1].Prompt)
	}

	// Right the second time: the second answer is the one kept.
	calls, reqs = 0, nil
	b = answers(t, &calls, &reqs, bad, good())
	got, _ = b.Reshape(context.Background(), Person{}, reshapeCV(), nil)
	if calls != 2 || len(got.Parts) < 2 || got.Parts[1].ID != "s0.i0" {
		t.Fatalf("calls %d, parts %+v", calls, got.Parts)
	}
}

func TestAJobSaidAgainInStockWordsIsSentBackOnce(t *testing.T) {
	stock := good()
	stock.Jobs[0].Text = "Spearheaded tax technology for the group with a team of six analysts."
	var calls int
	var reqs []llm.Request
	b := answers(t, &calls, &reqs, stock, good())
	got, _ := b.Reshape(context.Background(), Person{}, reshapeCV(), nil)
	if calls != 2 || !strings.Contains(reqs[1].Prompt, `the word "spearheaded"`) {
		t.Fatalf("calls %d", calls)
	}
	if strings.Contains(got.Parts[1].After[0].Text, "Spearheaded") {
		t.Errorf("kept the first go: %q", got.Parts[1].After[0].Text)
	}
	// A second go that is no better leaves the first in place.
	calls = 0
	b = answers(t, &calls, &reqs, stock)
	got, _ = b.Reshape(context.Background(), Person{}, reshapeCV(), nil)
	if calls != 2 || !strings.Contains(got.Parts[1].After[0].Text, "Spearheaded") {
		t.Fatalf("calls %d, parts %+v", calls, got.Parts)
	}
}

func TestASummaryMayTakeItsFactsFromTheJobs(t *testing.T) {
	out := good()
	out.Summary = "Tax technology manager since 2019. Led a Vertex rollout across 14 countries on SAP."
	var calls int
	var reqs []llm.Request
	got, _ := answers(t, &calls, &reqs, out).Reshape(context.Background(), Person{}, reshapeCV(), nil)
	if calls != 1 || got.Parts[0].Kind != "summary" || got.Parts[0].After[0].Text != out.Summary {
		t.Fatalf("calls %d, parts %+v", calls, got.Parts)
	}
}

func TestASkillsBlockIsOnlyMadeShorter(t *testing.T) {
	long := good()
	long.Skills[0].Groups = []reshapeGroup{{Text: "Stakeholder management, Vertex, VAT, process automation, SAP, team leadership, synergy"}}
	var calls int
	var reqs []llm.Request
	got, _ := answers(t, &calls, &reqs, long).Reshape(context.Background(), Person{}, reshapeCV(), nil)
	for _, p := range got.Parts {
		if p.Kind == "skills" {
			t.Errorf("a longer skills block was offered: %+v", p)
		}
	}
	empty := good()
	empty.Skills[0].Groups = nil
	got, _ = answers(t, &calls, &reqs, empty).Reshape(context.Background(), Person{}, reshapeCV(), nil)
	for _, p := range got.Parts {
		if p.Kind == "skills" {
			t.Errorf("an emptied skills block was offered: %+v", p)
		}
	}
}

func TestTheSampleAnswerReshapes(t *testing.T) {
	b := &Brain{LLM: StandIn()}
	got, err := b.Reshape(context.Background(), Person{}, reshapeCV(), map[string]bool{"s0.i2": true})
	if err != nil {
		t.Fatal(err)
	}
	var job, skills *cv.Part
	for i := range got.Parts {
		switch got.Parts[i].Kind {
		case "job":
			job = &got.Parts[i]
		case "skills":
			skills = &got.Parts[i]
		}
	}
	if job == nil || job.After[0].Bullets[0] != "Led a Vertex rollout across 14 countries on SAP" {
		t.Fatalf("job: %+v", job)
	}
	if skills == nil || skills.After[0].Text != "Stakeholder management, process automation, team leadership" {
		t.Fatalf("skills: %+v", skills)
	}
	if len(got.Questions) != 1 || !strings.Contains(got.Questions[0].Question, "Litware Tax Tools") {
		t.Fatalf("questions: %+v", got.Questions)
	}
}
