package brain

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"jobhunt/internal/cv"
	"jobhunt/internal/llm"
)

// A CV that lists duties and competencies reads like a specification of the
// person. Reshape says it again, job by job: what the job was, what they
// built or fixed there, and what came of it. What happened never changes, and
// the code below checks that rather than trusting it: a job said again with a
// number the CV does not have, or without one it does, is not offered.

// Reshaping is a CV said again, part by part, and what only the person can say.
type Reshaping struct {
	Parts     []cv.Part `json:"parts"`
	Questions []EndQ    `json:"questions"`
}

// EndQ asks what became of a business or a job the CV leaves hanging.
type EndQ struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Question string `json:"question"`
}

type reshapeOut struct {
	Summary   string          `json:"summary"`
	Jobs      []reshapeJob    `json:"jobs"`
	Skills    []reshapeSkills `json:"skills"`
	Questions []reshapeQ      `json:"questions"`
}

type reshapeJob struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Bullets []string `json:"bullets"`
	Why     string   `json:"why"`
}

type reshapeSkills struct {
	ID     string         `json:"id"`
	Groups []reshapeGroup `json:"groups"`
	Why    string         `json:"why"`
}

type reshapeGroup struct {
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

type reshapeQ struct {
	ID       string `json:"id"`
	Question string `json:"question"`
}

var reshapeShape = llm.Obj(
	"summary", llm.Str("the summary said plainly, or empty to leave it as it is"),
	"jobs", llm.Arr("each job you would change, whole; leave out a job that already reads well", llm.Obj(
		"id", llm.Str("the job's address, exactly as listed"),
		"text", llm.Str("one or two plain sentences on what the job was"),
		"bullets", llm.Arr("what they built, fixed or changed there, the biggest first", llm.Str("one bullet: the thing done, then what came of it")),
		"why", llm.Str("what reads better now, in under 14 words"),
	)),
	"skills", llm.Arr("each skills section you would shorten, whole", llm.Obj(
		"id", llm.Str("the section's address, exactly as listed"),
		"groups", llm.Arr("one to three named groups", llm.Obj(
			"heading", llm.Str("the group's name, such as Systems or Languages"),
			"text", llm.Str("its terms, in the list's own words, separated by commas"),
		)),
		"why", llm.Str("where the rest went, in under 14 words"),
	)),
	"questions", llm.Arr("at most two things only the person can say", llm.Obj(
		"id", llm.Str("the address of the job or business it is about"),
		"question", llm.Str("the question, in one plain sentence that names it"),
	)),
)

const reshapeTask = `Your task: say this person's CV again so that a recruiter who gives it twenty seconds sees what they did. A CV that lists duties and competencies reads like a specification of the person. You change how it is told. You never change what happened: every employer, system, number, date and result stays, written the way the CV writes it, and nothing is added.

You are given each job whole and you return each job you would change, whole. Leave a job that already reads well out of your answer.

For each job:
- text: one or two plain sentences on what the job was: what they were responsible for and how big it was (the team, the budget, the countries, who it served), taken from the job's own lines. If the work was the first of its kind anywhere (a city's first night bus, a company's first product), that goes here, first.
- bullets: what they built, fixed or changed there, the biggest first. Each bullet says the thing done and then, in the same bullet, what came of it. A number stays beside the work it measures. Two bullets about one piece of work become one. A routine duty with no result goes into the opening sentences, briefly.
- Where the CV gives no result for a piece of work, do not supply one. Say what was done and stop.
- Write every number exactly as the CV writes it. Keep every name written in capitals (a system, a tax, a standard).
- A bullet starts with a plain past-tense verb, has no "I", and is never a list of nouns.

The summary: if it is a string of adjectives and claims, say it again in two or three plain sentences made of facts the CV states: what they do, since when, the largest thing they have done. Use only numbers that are on the CV; do not work out a count of years. If it is already plain, return it empty.

The skills sections: a long list of competencies tells a reader nothing, and the same words carry weight inside a job. Where a job's own lines already show a listed competency at work, use the list's exact words for it in that job (screening software matches the words). Then return the section as a short block: the tools, systems, qualifications and languages a screening system searches for, in one to three named groups, about fifteen terms at most, in the list's own words. A soft competency (leadership, stakeholder management, communication) belongs in a job where the CV shows it, and in the block only when no job can carry it. Never claim a competency in a job whose lines do not show it. Leave a skills section that is already short out of your answer.

Questions: at most two, and often none. Ask only where a business they founded, or a job, has ended and the CV does not say what became of it (sold, closed, handed over, still trading without them). Name it and ask what happened. Never write the ending yourself and never guess at it.

`

type reshapeInput struct {
	CV     cv.CV
	Skip   map[string]bool
	Person Person
}

// Reshape proposes a tidied CV said again. skip holds the addresses of the
// jobs being left off: they are not shown and nothing is asked about them.
func (b *Brain) Reshape(ctx context.Context, p Person, base cv.CV, skip map[string]bool) (Reshaping, error) {
	var jobs, skills strings.Builder
	for si, s := range base.Sections {
		switch s.Kind {
		case "experience":
			for ii, it := range s.Items {
				id := fmt.Sprintf("s%d.i%d", si, ii)
				if skip[id] {
					continue
				}
				fmt.Fprintf(&jobs, "\n[%s] %s\n", id, cv.NameOf(it))
				if t := strings.TrimSpace(it.Text); t != "" {
					fmt.Fprintf(&jobs, "text: %s\n", t)
				}
				for _, bl := range it.Bullets {
					fmt.Fprintf(&jobs, "- %s\n", bl)
				}
			}
		case "skills":
			fmt.Fprintf(&skills, "\n[s%d] %s\n", si, s.Title)
			for _, it := range s.Items {
				if h := strings.TrimSpace(strings.Join(nonEmpty(it.Heading, it.Text), ": ")); h != "" {
					fmt.Fprintf(&skills, "%s\n", h)
				}
				for _, bl := range it.Bullets {
					fmt.Fprintf(&skills, "- %s\n", bl)
				}
			}
		}
	}
	if jobs.Len() == 0 {
		return Reshaping{}, nil
	}
	prompt := "# The summary\n<cv>\n" + firstNonEmpty(strings.TrimSpace(base.Summary), "(none)") + "\n</cv>\n\n# The jobs, each with its address\n<cv>" + jobs.String() + "</cv>\n"
	if skills.Len() > 0 {
		prompt += "\n# The skills sections, each with its address\n<cv>" + skills.String() + "</cv>\n"
	}
	req := llm.Request{
		Task:      "reshape",
		System:    house + "\n\n" + reshapeTask + voice + "\n\n" + p.Block(),
		Prompt:    prompt,
		Schema:    reshapeShape,
		Effort:    "high",
		MaxTokens: 24000,
		Input:     reshapeInput{CV: base, Skip: skip, Person: p},
	}
	out, _, err := llm.JSON[reshapeOut](ctx, b.LLM, req)
	if err != nil {
		return Reshaping{}, err
	}
	got, wrong := reshaped(base, skip, out)
	if len(wrong) > 0 {
		// Sent back once, like a letter: what it wrote and what was wrong with
		// it. The second go is kept only when less is wrong with it.
		first, _ := json.Marshal(out)
		req.Prompt += "\n\n# What you answered\n<message>\n" + clip(string(first), 20000) + "\n</message>\n\n# What is wrong with it\n- " + strings.Join(wrong, "\n- ") +
			"\n\nAnswer again, whole. Put back every number and name that was lost, take out every number the CV does not have, and where a phrase reads as machine-written say plainly what it was claiming or leave it out."
		if again, _, err := llm.JSON[reshapeOut](ctx, b.LLM, req); err == nil {
			if got2, wrong2 := reshaped(base, skip, again); len(wrong2) < len(wrong) {
				got = got2
			}
		}
	}
	return got, nil
}

// reshaped turns an answer into parts, leaving out whatever does not hold:
// an address that is not a job, a job that lost or gained a fact, a part
// that changes nothing. wrong says, in words that can be handed back, what
// was left out and what reads as machine-written in what was kept.
func reshaped(base cv.CV, skip map[string]bool, out reshapeOut) (Reshaping, []string) {
	var r Reshaping
	var wrong []string
	tells := func(name, text string) {
		for _, t := range Tells(text, false) {
			wrong = append(wrong, name+": "+t)
		}
	}
	if s := strings.TrimSpace(out.Summary); s != "" && strings.TrimSpace(base.Summary) != "" && norm(s) != norm(base.Summary) {
		// A summary made of adjectives has no facts of its own, so it may take
		// them from anywhere on the CV, and from nowhere else.
		lost, added := cv.Lost(base.Summary, s), cv.Added(base.Summary, s, cv.Text(cv.CV{Sections: base.Sections}))
		switch {
		case len(lost) > 0:
			wrong = append(wrong, "the summary lost: "+strings.Join(lost, ", "))
		case len(added) > 0:
			wrong = append(wrong, "the summary has a number the CV does not: "+strings.Join(added, ", "))
		default:
			r.Parts = append(r.Parts, cv.Part{ID: "summary", Kind: "summary", Title: "Summary", Before: []cv.Lines{{Text: base.Summary, Bullets: []string{}}}, After: []cv.Lines{{Text: s, Bullets: []string{}}}, Why: "Said in plain sentences, from what the CV itself states."})
			tells("the summary", s)
		}
	}
	seen := map[string]bool{}
	for _, j := range out.Jobs {
		it, kind, ok := cv.Entry(base, j.ID)
		if !ok || kind != "experience" || skip[j.ID] || seen[j.ID] {
			continue
		}
		seen[j.ID] = true
		before := cv.LinesOf(it)
		after := cv.Lines{Text: strings.TrimSpace(j.Text), Bullets: cleanLines(j.Bullets)}
		was, now := cv.Words([]cv.Lines{before}), cv.Words([]cv.Lines{after})
		if now == "" || norm(was) == norm(now) {
			continue
		}
		name := cv.NameOf(it)
		if lost := cv.Lost(was, now); len(lost) > 0 {
			wrong = append(wrong, fmt.Sprintf("[%s] %s lost: %s", j.ID, name, strings.Join(lost, ", ")))
			continue
		}
		if added := cv.Added(was, now, name); len(added) > 0 {
			wrong = append(wrong, fmt.Sprintf("[%s] %s has a number that job's lines do not: %s", j.ID, name, strings.Join(added, ", ")))
			continue
		}
		r.Parts = append(r.Parts, cv.Part{ID: j.ID, Kind: "job", Title: name, Before: []cv.Lines{before}, After: []cv.Lines{after}, Why: brief(j.Why, 160)})
		tells(fmt.Sprintf("[%s] %s", j.ID, name), now)
	}
	for _, s := range out.Skills {
		sec, ok := cv.SectionAt(base, s.ID)
		if !ok || sec.Kind != "skills" || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		before := cv.SkillLines(sec)
		var after []cv.Lines
		for _, g := range s.Groups {
			if t := strings.TrimSpace(g.Text); t != "" {
				after = append(after, cv.Lines{Heading: strings.TrimSpace(g.Heading), Text: t, Bullets: []string{}})
			}
		}
		// A block is only ever made shorter, and never emptied here.
		if len(after) == 0 || len(cv.Terms(after)) >= len(cv.Terms(before)) {
			continue
		}
		r.Parts = append(r.Parts, cv.Part{ID: s.ID, Kind: "skills", Title: firstNonEmpty(strings.TrimSpace(sec.Title), "Skills"), Before: before, After: after, Why: brief(s.Why, 160)})
	}
	for _, q := range out.Questions {
		it, kind, ok := cv.Entry(base, q.ID)
		text := strings.TrimSpace(q.Question)
		if _, ended := cv.Ended(it.Dates); !ok || kind != "experience" || skip[q.ID] || !ended || text == "" || len(r.Questions) == 2 {
			continue
		}
		r.Questions = append(r.Questions, EndQ{ID: q.ID, Title: cv.NameOf(it), Question: brief(text, 240)})
	}
	return r, wrong
}

func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func nonEmpty(in ...string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func cleanLines(in []string) []string {
	out := []string{}
	for _, s := range in {
		if s = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), "-•*·")); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// standReshape is the sample answer: no rewording, only what can be done by
// rule. The lines of a job that carry a number go first, and the skills
// block keeps the terms no job mentions.
func standReshape(in reshapeInput) reshapeOut {
	var out reshapeOut
	var jobsText strings.Builder
	asked := 0
	for si, s := range in.CV.Sections {
		if s.Kind != "experience" {
			continue
		}
		for ii, it := range s.Items {
			id := fmt.Sprintf("s%d.i%d", si, ii)
			if in.Skip[id] {
				continue
			}
			jobsText.WriteString(strings.ToLower(strings.Join(it.Bullets, "\n") + "\n" + it.Text + "\n"))
			var with, without []string
			for _, bl := range it.Bullets {
				if strings.ContainsAny(bl, "0123456789") {
					with = append(with, bl)
				} else {
					without = append(without, bl)
				}
			}
			if len(with) > 0 && len(without) > 0 {
				out.Jobs = append(out.Jobs, reshapeJob{id, it.Text, append(with, without...), "The lines with a result to show come first."})
			}
			low := strings.ToLower(it.Heading)
			if _, ended := cv.Ended(it.Dates); ended && asked < 2 && (strings.Contains(low, "founder") || strings.Contains(low, "owner")) {
				asked++
				out.Questions = append(out.Questions, reshapeQ{id, "What became of " + firstNonEmpty(it.Org, "the business") + " when you left it in " + lastWord(it.Dates) + "?"})
			}
		}
	}
	for si, s := range in.CV.Sections {
		if s.Kind != "skills" {
			continue
		}
		var keep []string
		terms := cv.Terms(cv.SkillLines(s))
		for _, t := range terms {
			if !strings.Contains(jobsText.String(), strings.ToLower(t)) {
				keep = append(keep, t)
			}
		}
		if len(keep) > 0 && len(keep) < len(terms) {
			sk := reshapeSkills{ID: fmt.Sprintf("s%d", si), Groups: []reshapeGroup{{Text: strings.Join(keep, ", ")}}, Why: "The rest are already said in the jobs where you used them."}
			out.Skills = append(out.Skills, sk)
		}
	}
	return out
}

func lastWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return "the end"
	}
	return f[len(f)-1]
}
