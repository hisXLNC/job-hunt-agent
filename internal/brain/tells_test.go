package brain

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/llm"
	"jobhunt/internal/store"
)

func TestTells(t *testing.T) {
	for text, want := range map[string]string{
		"I ran the warehouse move and finished a month early.":                              "",
		"Pay is $95,000 – $105,000 a year, 2019 – 2023.":                                    "",
		"I leveraged teams to deliver it.":                                                  `the word "leveraged"`,
		"It is not just a spreadsheet.":                                                     `"not just"`,
		"We opened on time, ensuring every store had stock.":                                `a clause tacked on with ", ensuring ..."`,
		"I built it — and ran it.":                                                          "a dash used as a pause",
		"I built it – and ran it.":                                                          "a dash used as a pause",
		"I would love to talk!":                                                             "an exclamation mark",
		"Dear [Your Name], hello.":                                                          "a blank left in square brackets",
		"- **Payments:** ran two supplier contracts.":                                       "bold type",
		`The posting asks for someone to "leverage robust, seamless platforms". I ran two.`: "",
		"I am writing to express my interest in the role.":                                  `"i am writing to"; "express my interest"`,
		"A results-driven leader with a proven track record.":                               `the word "results-driven"; "proven track record"`,
		"I know I am not the typical applicant.":                                            `"typical applicant"`,
		"Leveraged twice: leverage and leveraged.":                                          `the word "leveraged"; the word "leverage"`,
	} {
		if got := strings.Join(Tells(text, false), "; "); got != want {
			t.Errorf("%q\n  got  %s\n  want %s", text, got, want)
		}
	}
	// The standard letter's bullets open with a bold label; that is its layout, not a tell.
	if got := Tells("- **Payments:** ran two supplier contracts.", true); len(got) != 0 {
		t.Errorf("bold where the layout asks for it: %v", got)
	}
	if !strings.Contains(plainer("x", []string{"an exclamation mark"}), "- an exclamation mark") {
		t.Error("what gives it away is not handed back")
	}
	// What Job Hunt is told about how to write must not itself be something it would write.
	if strings.Contains(briefLetter, "Hiring Team") {
		t.Error("the short letter's task names a greeting")
	}
}

// A letter that gives itself away is sent back once, with what gave it away,
// and the second go is kept only when it is plainer. It is never asked for a
// third time, and a failed second go costs nothing.
func TestALetterWithATellIsSentBackOnce(t *testing.T) {
	const stock, plain, worse = "I leveraged a team to open the store.", "I ran the team that opened the store.", "I leveraged and spearheaded the store!"
	person := Person{Today: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), Profile: store.Profile{Name: "Sam Rivera", City: "Toronto", Home: "Dubai", ArriveOn: "2026-09-14", WithFamily: true}}
	for name, c := range map[string]struct {
		answers []string
		want    string
		calls   int
	}{
		"clean at once":       {[]string{plain}, plain, 1},
		"plainer second time": {[]string{stock, plain}, plain, 2},
		"worse second time":   {[]string{stock, worse}, stock, 2},
		"second go fails":     {[]string{stock}, stock, 2},
	} {
		calls := 0
		var prompts []string
		b := &Brain{LLM: llm.Func(func(ctx context.Context, req llm.Request) (llm.Response, error) {
			calls++
			prompts = append(prompts, req.Prompt)
			if calls > len(c.answers) {
				return llm.Response{}, errors.New("no answer")
			}
			out, _ := json.Marshal(map[string]string{"letter": c.answers[calls-1]})
			return llm.Response{Text: string(out)}, nil
		})}
		got, err := b.Letter(context.Background(), person, Posting{Company: "Maple Ledger", Title: "Store Manager"}, Reading{}, "brief", nil)
		if err != nil || got != c.want || calls != c.calls {
			t.Errorf("%s: %q after %d calls (%v), want %q after %d", name, got, calls, err, c.want, c.calls)
		}
		if calls == 2 && (!strings.Contains(prompts[1], `the word "leveraged"`) || !strings.Contains(prompts[1], stock)) {
			t.Errorf("%s: the second go was not told what to take out: %s", name, prompts[1])
		}
	}
	// Someone who has arrived lives where they moved to, and the block says so once.
	block := person.Block()
	if strings.Contains(block, "Lives now in: Dubai") || !strings.Contains(block, "Lives now in: Toronto") || !strings.Contains(block, "arrived in September 2026, from Dubai") || !strings.Contains(block, "with my family") {
		t.Errorf("the person, once arrived:\n%s", block)
	}
	person.Profile.ArriveOn, person.Profile.WithFamily = "2027-02-01", false
	if block = person.Block(); !strings.Contains(block, "Lives now in: Dubai") || strings.Contains(block, "Moved there") || strings.Contains(block, "family") {
		t.Errorf("the person, before arriving:\n%s", block)
	}
}
