package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"jobhunt/internal/cv"
	"jobhunt/internal/store"
)

// A CV said again: what each job was, what the person built or fixed there
// and what came of it, the list of competencies folded into the jobs that
// show them, and the jobs that ended long ago left off. The person sees every
// part as it is and as it would be, switches off what they do not want, and
// makes a new form of the CV from the rest.
//
// The CV as it was is set aside, never changed: a role already applied to is
// rebuilt from its CV whenever its file is asked for, so it has to keep the
// form it went out with. Nothing new uses a CV that is set aside.

// ReshapeYears: a job that ended longer ago than this is left off.
const ReshapeYears = 10

const asideMark = " (earlier form)"

// ReshapeDoc is what was proposed for one CV.
type ReshapeDoc struct {
	CVID  int64     `json:"cv_id"`
	At    int64     `json:"at"`
	Parts []cv.Part `json:"parts"`
	Asked []string  `json:"asked"` // what Job Hunt asked the person, to finish it
	Made  int64     `json:"made"`  // the CV made from it, if any
}

func reshapeKey(id int64) string  { return fmt.Sprintf("reshape:%d", id) }
func reshapeTask(id int64) string { return fmt.Sprintf("reshape:%d", id) }

// Reshaping says whether a CV is being said again right now.
func (e *Engine) Reshaping(cvID int64) bool { return e.Busy(reshapeTask(cvID)) }

// StartReshape says a CV again in the background.
func (e *Engine) StartReshape(cvID int64) error {
	c, err := e.S.CV(cvID)
	if err != nil {
		return err
	}
	if c.Aside != 0 {
		return errors.New("that is an earlier form of your CV. Use the one in its place")
	}
	e.Go(reshapeTask(cvID), "Saying your "+c.Name+" again, job by job", func(ctx context.Context) error { return e.BuildReshape(ctx, cvID) })
	return nil
}

// BuildReshape proposes the parts of a CV said again.
func (e *Engine) BuildReshape(ctx context.Context, cvID int64) error {
	m, err := e.CVModel(cvID)
	if err != nil {
		return err
	}
	base := cv.Tidy(m)
	old := cv.OldJobs(base, e.Now().Year(), ReshapeYears)
	skip := map[string]bool{}
	for _, id := range old {
		skip[id] = true
	}
	r, err := e.brain.Reshape(ctx, e.Person(), base, skip)
	if err != nil {
		return err
	}
	doc := ReshapeDoc{CVID: cvID, At: e.Now().Unix(), Parts: r.Parts, Asked: []string{}}
	for _, id := range old {
		it, _, _ := cv.Entry(base, id)
		y, _ := cv.Ended(it.Dates)
		doc.Parts = append(doc.Parts, cv.Part{ID: id, Kind: "old", Title: cv.NameOf(it), Before: []cv.Lines{cv.LinesOf(it)}, After: []cv.Lines{},
			Why: fmt.Sprintf("Ended in %d, more than %d years ago. Switch this off to keep it on your CV as it is.", y, ReshapeYears)})
	}
	// In the CV's own order: the summary, the jobs from the top, then skills.
	rank := func(p cv.Part) string {
		switch p.Kind {
		case "summary":
			return "0"
		case "skills":
			return "2" + p.ID
		}
		var si, ii int
		fmt.Sscanf(p.ID, "s%d.i%d", &si, &ii)
		return fmt.Sprintf("1%04d%04d", si, ii)
	}
	sort.SliceStable(doc.Parts, func(a, b int) bool { return rank(doc.Parts[a]) < rank(doc.Parts[b]) })
	for i := range doc.Parts {
		if doc.Parts[i].Before == nil {
			doc.Parts[i].Before = []cv.Lines{}
		}
		if doc.Parts[i].After == nil {
			doc.Parts[i].After = []cv.Lines{}
		}
	}
	// What only the person can say is asked the usual way, once: the answer
	// is kept as a fact, and Job Hunt then shows the line it would add.
	for _, q := range r.Questions {
		sum := sha256.Sum256([]byte(norm(q.Title)))
		e.S.Ask(store.Question{Key: "cvend:" + hex.EncodeToString(sum[:6]), Weight: 40, Text: q.Question,
			Why: "Your CV says when this ended and not how. One plain line on it reads better than a gap. You see the line before anything goes on your CV."})
		doc.Asked = append(doc.Asked, q.Question)
	}
	if err := e.S.Set(reshapeKey(cvID), doc); err != nil {
		return err
	}
	e.S.Log(store.Activity{Kind: "cv", Text: fmt.Sprintf("Said your %s again, job by job: %d changes for you to look at", e.cvName(cvID), len(doc.Parts))})
	e.S.Changed("you", "today")
	return nil
}

// Reshape is what was proposed for a CV, if anything was.
func (e *Engine) Reshape(cvID int64) (ReshapeDoc, bool) {
	var doc ReshapeDoc
	ok, _ := e.S.Get(reshapeKey(cvID), &doc)
	return doc, ok && doc.CVID == cvID
}

// SetReshapePart switches one proposed part on or off.
func (e *Engine) SetReshapePart(cvID int64, index int, off bool) error {
	doc, ok := e.Reshape(cvID)
	if !ok || index < 0 || index >= len(doc.Parts) {
		return store.ErrNotFound
	}
	doc.Parts[index].Off = off
	if err := e.S.Set(reshapeKey(cvID), doc); err != nil {
		return err
	}
	e.S.Changed("you")
	return nil
}

// ReshapeLook is the CV as it would read with the parts switched on now.
func (e *Engine) ReshapeLook(cvID int64) (cv.CV, int, error) {
	doc, ok := e.Reshape(cvID)
	if !ok {
		return cv.CV{}, 0, store.ErrNotFound
	}
	m, err := e.CVModel(cvID)
	if err != nil {
		return cv.CV{}, 0, err
	}
	out, skipped := cv.Reshape(cv.Tidy(m), doc.Parts)
	return out, len(skipped), nil
}

// ApplyReshape makes a new form of the CV from the parts switched on. It
// takes the old one's name, titles, words and letter style, and its place:
// the old one is set aside, and the roles still waiting to be sent are scored
// and written again from the new form. It returns the new CV and how many
// roles are being written again.
func (e *Engine) ApplyReshape(cvID int64) (int64, int, error) {
	doc, ok := e.Reshape(cvID)
	if !ok {
		return 0, 0, store.ErrNotFound
	}
	src, err := e.S.CV(cvID)
	if err != nil {
		return 0, 0, err
	}
	if src.Aside != 0 {
		return 0, 0, errors.New("that is an earlier form of your CV. Use the one in its place")
	}
	on := 0
	for _, p := range doc.Parts {
		if !p.Off {
			on++
		}
	}
	if on == 0 {
		return 0, 0, errors.New("switch on at least one change first")
	}
	m, err := e.CVModel(cvID)
	if err != nil {
		return 0, 0, err
	}
	out, skipped := cv.Reshape(cv.Tidy(m), doc.Parts)
	if len(skipped) == on {
		return 0, 0, errors.New("your CV has changed since this was written, so none of it fits any more. Press Write again")
	}
	mb, err := json.Marshal(out)
	if err != nil {
		return 0, 0, err
	}
	waiting := e.waitingOn(cvID)
	id, err := e.S.AddCV(store.CV{Name: src.Name, Filename: src.Filename, Text: cv.Text(out), Model: mb, Focus: src.Focus}, nil)
	if err != nil {
		return 0, 0, err
	}
	var set CVSet
	if ok, _ := e.S.Get(cvSetKey(cvID), &set); ok {
		e.S.Set(cvSetKey(id), set)
	}
	src.Name += asideMark
	if err := e.S.UpdateCV(src); err != nil {
		return 0, 0, err
	}
	if err := e.S.SetCVAside(cvID, id); err != nil {
		return 0, 0, err
	}
	e.moveCVIdeas(cvID, id, out)
	doc.Made = id
	e.S.Set(reshapeKey(cvID), doc)
	e.S.Log(store.Activity{Kind: "cv", Text: fmt.Sprintf("Made a new form of your %s. The earlier form is kept for the roles you already applied to", strings.TrimSuffix(src.Name, asideMark))})
	e.S.Changed("you", "today")
	return id, e.redo(waiting), nil
}

// moveCVIdeas points the suggestions still waiting for a CV at the form that
// took its place, where they still fit it; the rest are set aside.
func (e *Engine) moveCVIdeas(from, to int64, now cv.CV) {
	cvIdeaMu.Lock()
	defer cvIdeaMu.Unlock()
	b := e.cvIdeaBook()
	changed := false
	for i, x := range b.List {
		if x.CVID != from || x.State != "open" {
			continue
		}
		changed = true
		if strings.HasSuffix(x.Change.ID, "b+") {
			b.List[i].State = "no"
			continue
		}
		if at, err := cv.Get(now, x.Change.ID); err == nil && norm(at) == norm(x.Change.Before) {
			b.List[i].CVID = to
		} else {
			b.List[i].State = "no"
		}
	}
	if changed {
		e.S.Set(cvIdeasKey, b)
	}
}

// cvInUse is the form in use now of a CV: itself, or, for one set aside, the
// one that took its place (following who took whose place).
func (e *Engine) cvInUse(id int64) int64 {
	next := id
	for hops := 0; hops < 20; hops++ {
		c, err := e.S.CV(next)
		if err != nil {
			return id
		}
		if c.Aside == 0 {
			return c.ID
		}
		next = c.Aside
	}
	return id
}

// UseCVAgain puts a CV that was set aside back in use, and sets aside the
// form that had taken its place. The roles waiting on that form are scored
// and written again; the ones already applied to keep what they went with.
func (e *Engine) UseCVAgain(id int64) (int, error) {
	c, err := e.S.CV(id)
	if err != nil {
		return 0, err
	}
	if c.Aside == 0 {
		return 0, nil
	}
	// The form in use now, following who took whose place.
	var inUse *store.CV
	if now := e.cvInUse(id); now != id {
		if n, err := e.S.CV(now); err == nil {
			inUse = &n
		}
	}
	var waiting []int64
	if inUse != nil {
		waiting = e.waitingOn(inUse.ID)
		var set CVSet
		if ok, _ := e.S.Get(cvSetKey(inUse.ID), &set); ok {
			e.S.Set(cvSetKey(id), set)
		}
		c.Name = strings.TrimSuffix(inUse.Name, asideMark)
		inUse.Name = c.Name + asideMark
		if err := e.S.UpdateCV(*inUse); err != nil {
			return 0, err
		}
		if err := e.S.SetCVAside(inUse.ID, id); err != nil {
			return 0, err
		}
	} else {
		c.Name = strings.TrimSuffix(c.Name, asideMark)
	}
	if err := e.S.UpdateCV(c); err != nil {
		return 0, err
	}
	if err := e.S.SetCVAside(id, 0); err != nil {
		return 0, err
	}
	e.S.Log(store.Activity{Kind: "cv", Text: "Went back to an earlier form of your " + c.Name})
	e.S.Changed("you", "today")
	return e.redo(waiting), nil
}
