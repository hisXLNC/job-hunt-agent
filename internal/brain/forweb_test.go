package brain

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"jobhunt/internal/cv"
	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

// Whenever Claude may use the web and is told about the person, it is told
// what they do and not who they are, and it may only search.
func TestTheWebNeverGetsWhoThePersonIs(t *testing.T) {
	var m cv.CV
	m.Name = "Sam Rivera"
	m.Contact.Email, m.Contact.Phone, m.Contact.Links = "sam.rivera@example.com", "416 555 0142", []string{"linkedin.com/in/samrivera"}
	model, _ := json.Marshal(m)
	p := Person{
		Profile: store.Profile{Name: "Sam Rivera", Headline: "Tax technology manager", Summary: "Sam Rivera runs tax systems."},
		CVs: []store.CV{{ID: 1, Name: "Sam Rivera tax CV", Model: model,
			Text: "SAM RIVERA\nsam.rivera@example.com | 416 555 0142 | +1 (416) 555-0199 | https://www.linkedin.com/in/samrivera\nNorthwind Tax, Manager, 2019 - 2023\nLed a Vertex rollout in 14 countries"}},
		Facts: []store.Fact{{Text: "Home e-mail is sam@home.example"}, {Text: "Speaks French"}},
	}
	var got []llm.Request
	b := &Brain{LLM: llm.Func(func(ctx context.Context, r llm.Request) (llm.Response, error) {
		got = append(got, r)
		return llm.Response{Text: "{}"}, nil
	})}
	ctx, post := context.Background(), &Posting{Company: "Acme", Title: "Manager", Description: "We need someone."}
	b.Doors(ctx, p, []string{"Acme"}, true)
	b.Prepare(ctx, p, "interview", "Dana", post, nil)
	b.FindNews(ctx, NewsInput{Person: p, Field: "tax", Place: "Toronto"})
	b.Career(ctx, CareerInput{Person: p, Web: true})
	b.Reviews(ctx, "Acme", "", "")
	b.FindPosting(ctx, "Acme", "", "Manager", "")
	b.FindLeadEmail(ctx, LeadEmailInput{Name: "Dana", Company: "Acme"})
	if len(got) != 7 {
		t.Fatalf("%d requests", len(got))
	}
	for _, r := range got {
		if !r.Web {
			t.Errorf("%s: the test expects a request that may use the web", r.Task)
		}
		text := r.System + r.Prompt
		if told := strings.Contains(text, "# The person"); told != r.Own {
			t.Errorf("%s: told about the person %v, marked %v", r.Task, told, r.Own)
		}
		for _, who := range []string{"rivera", "555", "samrivera", "@home.example"} {
			if strings.Contains(strings.ToLower(text), who) {
				t.Errorf("%s: %q went along", r.Task, who)
			}
		}
		if r.Own && (!strings.Contains(text, "Vertex rollout in 14 countries") || !strings.Contains(text, "2019 - 2023") || !strings.Contains(text, "Speaks French")) {
			t.Errorf("%s: what they do went missing", r.Task)
		}
	}
	if p.Profile.Name != "Sam Rivera" || !strings.Contains(p.CVs[0].Text, "SAM RIVERA") || len(p.Facts) != 2 {
		t.Error("the person as other tasks see them was changed")
	}
}
