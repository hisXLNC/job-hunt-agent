// Package engine is what Job Hunt does: taking in a CV, searching, reading
// roles, preparing documents, and deciding what to put in front of the person.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"jobhunt/internal/trace"
	"net"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/cv"
	"jobhunt/internal/llm"
	"jobhunt/internal/office"
	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

// Engine ties the store, Claude and the job sources together.
type Engine struct {
	S   *store.Store
	Src *sources.Client
	Dir string // the data folder

	Version string // this program's version; empty or a word for a build without one
	// FetchLogos makes the engine fetch employers' logos ahead of the pages.
	FetchLogos bool
	copying    sync.Mutex   // held while a copy of the data is written or changed
	logosFrom  atomic.Int64 // when the look for the logos of what was here at the start began
	UpdateURL  string       // where newer versions are listed (tests point it elsewhere)
	// Tests only: where installers may come from, and what stands in for running one.
	UpdateDownload string
	RunInstaller   func(file string) error
	// Called just before an update's installer takes over; nil is fine.
	BeforeUpdate func()
	// How this computer is told things; nil where there is no way.
	Notify  func(title, text, link string) error
	BaseURL string // where this program's own pages are, for links in notices
	// Where a paired phone finds a page of this program; "" while phone access is off.
	PhoneLink func(page string) string
	// FilesHome is where tailored CVs and letters are also kept as files,
	// unless the person chose another folder (Documents\Job Hunt); "" for nowhere.
	FilesHome string
	// Tests only: the cloud drives on this computer.
	CloudRoots func() [][2]string
	// This computer's name, as other computers see it in the copies folder;
	// "" means the name the computer has (tests set it).
	HostName string
	// Tests only: stands in for fetching the person's calendar.
	OwnCalFetch func(addr string) ([]byte, error)
	// Google's addresses for signing in and for Calendar; tests point them
	// at a fake Google. Empty means Google's own.
	GoogleHosts GoogleHosts
	Now         func() time.Time

	meter *llm.Metered
	brain *brain.Brain

	otherMu sync.Mutex
	other   *llm.OpenAI // the other AI, for the saved setting (otherai.go)

	mu      sync.Mutex
	vpn     vpnState
	busy    map[string]bool // background jobs running now, by name
	jobs    map[string]*task
	held    map[string]time.Time // kinds of work the person stopped, and until when
	doing   string               // what Job Hunt is doing, in words
	preps   map[int64]bool       // roles being prepared
	sending map[string]bool      // messages the person pressed Send on that are on their way
	stopAll context.CancelFunc
	ctx     context.Context
	gcal    *googleState // Google Calendar: the access token and a sign-in under way

	mailDial func(ctx context.Context, host string) (net.Conn, error) // tests replace it
	smtpDial func(ctx context.Context, host string) (net.Conn, error) // tests replace it

	preparedNow atomic.Int32  // documents the search under way has written by itself
	startWork   int64         // the newest activity in the data when the program started
	srcMu       sync.Mutex    // the keys and the state of the searches that take one
	failMu      sync.Mutex    // the book of roles that could not be read (readfail.go)
	cvMu        sync.Mutex    // one CV file put in place of another at a time (cvs.go)
	cvPicked    map[int64]int // how often a new file was picked for each CV

	oldMu     sync.Mutex // one import from the old Job Hunt at a time
	oldSeen   *OldLook   // the last look at the old data on this computer, kept a minute
	oldSeenAt time.Time
	oldStep   OldStep // how far the bringing over has got

	// Sample answers in place of Claude when the engine is "demo". Tests set
	// it to script what Claude says; nil means the built-in stand-in.
	Sample llm.Engine
	// Tests only: answers in place of Claude Code, so nothing real is run.
	CLIStandIn llm.Engine
}

// LLMSettings is how Claude is reached.
type LLMSettings struct {
	Engine string `json:"engine"` // "", "claude-code", "api", "demo"
	Key    string `json:"key,omitempty"`
	Model  string `json:"model"`
	CLI    string `json:"cli"`
	// DailyLimit caps spending per day in dollars when using an API key. 0 = none.
	DailyLimit float64 `json:"daily_limit"`
	// DailyCalls is the most requests to Claude in a day, however it is
	// reached. 0 = the usual limit, below 0 = none. See dailyuse.go.
	DailyCalls int `json:"daily_calls,omitempty"`
	// Models per kind of task; "" means Model. See models.go.
	ScoreModel string `json:"score_model,omitempty"` // reading roles against the CV
	WriteModel string `json:"write_model,omitempty"` // tailoring, letters, notes
	// Effort for every task: "" lets each task ask for what it needs.
	Effort string `json:"effort,omitempty"`
	// Grouped: several postings are read in one request. Cheaper, but the
	// first of them waits for the others, so it starts off.
	Grouped bool `json:"grouped,omitempty"`
}

// New builds an engine over an open store.
func New(s *store.Store, dir string) *Engine {
	e := &Engine{S: s, Dir: dir, Now: time.Now, Src: &sources.Client{}, busy: map[string]bool{}, jobs: map[string]*task{}, held: map[string]time.Time{}, preps: map[int64]bool{}}
	e.ctx, e.stopAll = context.WithCancel(context.Background())
	e.Src.Via, e.Src.Country = e.via, e.Country
	e.meter = &llm.Metered{
		Pick:  e.pickEngine,
		Other: e.otherFor,
		Record: func(task, engine, model string, in, out, cached int64, cost float64, ms int64, errText string) {
			s.LogCall(store.Call{Task: task, Engine: engine, Model: model, TokensIn: in, TokensOut: out, TokensCached: cached, Cost: cost, Ms: ms, Error: errText})
		},
		Budget: func() float64 {
			set := e.LLM()
			if set.Engine != "api" || set.DailyLimit <= 0 {
				return -1
			}
			spent := s.UsageSince(dayStart(e.Now()).Unix()).Cost
			return max(set.DailyLimit-spent, 0)
		},
	}
	e.meter.Shape = e.shapeRequest
	e.meter.Enough = e.enoughToday
	e.meter.Own, e.meter.SignedOut, e.meter.Back = ownWork, e.signedOut, e.claudeBack
	e.brain = &brain.Brain{LLM: e.meter}
	s.CloseStaleRuns()
	s.LettersToThePoint()
	// What was last done here before this start: whether this computer was
	// used since it was last in step with another one (see handover.go).
	e.startWork = int64(s.Count(`SELECT COALESCE(MAX(at), 0) FROM activity`))
	return e
}

// Stop cancels everything running in the background.
func (e *Engine) Stop() { e.stopAll() }

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// LLM returns how Claude is reached.
func (e *Engine) LLM() LLMSettings {
	var set LLMSettings
	e.S.Get("llm", &set)
	if set.Model == "" {
		set.Model = llm.DefaultModel
	}
	return set
}

// SetLLM changes how Claude is reached.
func (e *Engine) SetLLM(set LLMSettings) error {
	was := e.LLM()
	if err := e.S.Set("llm", set); err != nil {
		return err
	}
	if out, _ := e.meter.SignInNeeded(); out && (was.Engine != set.Engine || was.Key != set.Key || was.CLI != set.CLI) {
		e.meter.Fresh()
		e.claudeBack()
	}
	e.meter.Wake()
	e.readFresh()
	e.S.Changed("connections", "today")
	return nil
}

func (e *Engine) pickEngine() (llm.Engine, error) {
	set := e.LLM()
	switch set.Engine {
	case "api":
		return &llm.API{Key: set.Key, Model: set.Model}, nil
	case "claude-code":
		if e.CLIStandIn != nil {
			return e.CLIStandIn, nil
		}
		return &llm.CLI{Path: set.CLI, Model: set.Model, Dir: filepath.Join(e.Dir, "claude")}, nil
	case "demo":
		if e.Sample != nil {
			return e.Sample, nil
		}
		return brain.StandIn(), nil
	}
	return nil, llm.ErrNotConnected
}

// ClaudeState says, in words, whether Claude can be reached right now.
type ClaudeState struct {
	Engine string `json:"engine"`
	Model  string `json:"model"`
	OK     bool   `json:"ok"`
	Note   string `json:"note"`
	// SignIn: Claude waits for the person to sign in again.
	SignIn  bool    `json:"sign_in,omitempty"`
	Until   int64   `json:"until,omitempty"`
	Today   float64 `json:"today"`
	Week    float64 `json:"week"`
	Calls   int     `json:"calls"`
	HasKey  bool    `json:"has_key"`
	Limit   float64 `json:"limit"`
	CLIPath string  `json:"cli_path"`
	// The most requests in a day (0 = no limit) and whether today's are used up.
	DailyCalls int  `json:"daily_calls"`
	Done       bool `json:"done"`
	// The person's choices of model per kind of task, and effort.
	ScoreModel string `json:"score_model"`
	WriteModel string `json:"write_model"`
	Effort     string `json:"effort"`
	Grouped    bool   `json:"grouped"`
}

func (e *Engine) Claude() ClaudeState {
	set := e.LLM()
	st := ClaudeState{Engine: set.Engine, Model: set.Model, HasKey: set.Key != "", Limit: set.DailyLimit, CLIPath: set.CLI,
		ScoreModel: set.ScoreModel, WriteModel: set.WriteModel, Effort: set.Effort, Grouped: set.Grouped}
	now := e.Now()
	u := e.S.UsageSince(dayStart(now).Unix())
	st.Today, st.Calls = u.Cost, e.S.ClaudeUsage(dayStart(now).Unix()).Calls
	st.DailyCalls = set.callsSetting()
	st.Done = set.callsLimit() > 0 && st.Calls >= set.callsLimit()
	st.Week = e.S.UsageSince(now.Add(-7 * 24 * time.Hour).Unix()).Cost
	switch {
	case set.Engine == "":
		st.Note = "Not connected yet"
	default:
		st.OK = true
		if rest, msg, until := e.meter.Resting(); rest {
			st.OK, st.Note, st.Until = false, msg, until.Unix()
		}
		if out, msg := e.meter.SignInNeeded(); out {
			st.OK, st.Note, st.Until, st.SignIn = false, msg, 0, true
		}
	}
	return st
}

// TestClaude asks Claude one tiny question to prove the connection works.
func (e *Engine) TestClaude(ctx context.Context) (string, error) {
	e.meter.Wake()
	type ans struct {
		Word string `json:"word"`
	}
	out, resp, err := llm.JSON[ans](ctx, e.meter, llm.Request{
		Task: "test", System: "You are a connection test.", Prompt: "Reply with the single word: ready",
		Schema: llm.Obj("word", llm.Str("the word")), Effort: "low", MaxTokens: 200,
		Input: "test",
	})
	if err != nil {
		if e.LLM().Engine == "demo" {
			return "The stand-in is answering (no Claude account in use).", nil
		}
		return "", err
	}
	return fmt.Sprintf("Claude answered %q using %s.", out.Word, resp.Model), nil
}

// ---- background jobs ----------------------------------------------------------

// Go runs a named job in the background unless one with that name is running.
func (e *Engine) Go(name, doing string, fn func(ctx context.Context) error) bool {
	ctx, j, ok := e.startJob(e.ctx, name, doing)
	if !ok {
		return false
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				trace.Log("problem", "panic in job %s: %v ⏎ %s", name, r, debug.Stack())
				text := fmt.Sprintf("Something went wrong while %s: %v", strings.ToLower(doing), r)
				e.S.Log(store.Activity{Kind: "problem", Text: text})
				e.keepProblem(text)
			}
			e.endJob(j)
		}()
		err := fn(ctx)
		if err != nil {
			trace.Log("job", "%s returned: %v", name, err)
		}
		if err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
			e.problem(doing, err)
		}
	}()
	return true
}

// problem records a failure once, in plain words, and tells the person what
// to do when there is something they can do.
func (e *Engine) problem(doing string, err error) {
	var lim *llm.LimitError
	var auth *llm.AuthError
	if errors.As(err, &lim) && lim.Quiet {
		return
	}
	text := fmt.Sprintf("%s didn't finish: %v", doing, err)
	switch {
	case errors.Is(err, llm.ErrNotConnected):
		text = doing + " is waiting: connect Claude under Settings → Connections"
	case errors.As(err, &lim):
		text = doing + " is paused: " + lim.Msg
	case errors.As(err, &auth):
		text = doing + " stopped: " + auth.Msg
	}
	// Say each thing once an hour at most.
	since := e.Now().Add(-time.Hour).Unix()
	recent, _ := e.S.ActivityList(store.ActivityFilter{Since: since, Kinds: []string{"problem"}, Limit: 50})
	for _, a := range recent {
		if a.Text == text {
			return
		}
	}
	e.S.Log(store.Activity{Kind: "problem", Text: text})
	e.keepProblem(text)
}

// Busy reports whether a named job is running.
func (e *Engine) Busy(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.busy[name]
}

// Status is what Job Hunt is doing now and when it looks next.
type Status struct {
	Doing    string    `json:"doing"`
	Busy     []string  `json:"busy"`
	Jobs     []JobView `json:"jobs"`
	NextFast int64     `json:"next_fast"`
	NextFull int64     `json:"next_full"`
	Paused   bool      `json:"paused"`
	// PausedUntil: when a pause for a set time ends by itself; 0 otherwise.
	PausedUntil int64 `json:"paused_until"`
	Held        int64 `json:"held,omitempty"`
	Sources     int   `json:"sources"`
}

func (e *Engine) Status() Status {
	e.mu.Lock()
	st := Status{Doing: e.doing}
	for k := range e.busy {
		st.Busy = append(st.Busy, k)
	}
	e.mu.Unlock()
	st.Jobs = e.Jobs()
	st.Paused = e.Paused()
	st.PausedUntil = e.PausedUntil()
	st.Held = e.HeldUntil()
	st.NextFast, st.NextFull = e.nextTimes()
	st.Sources = e.S.Count(`SELECT COUNT(*) FROM companies WHERE state = 'following' AND board_kind != ''`)
	// Each title on each title search is a place looked at, and so is each site.
	p, ps := e.S.Profile(), e.placeSet()
	for _, id := range finders(p) {
		if !ps.off(id) {
			st.Sources += len(p.Titles.All())
		}
	}
	for _, site := range ps.Sites {
		if !site.Off {
			st.Sources++
		}
	}
	for _, m := range e.MoreSources() {
		if m.On && m.State != "none" {
			st.Sources++
		}
	}
	return st
}

// ---- the person ------------------------------------------------------------------

// Person gathers what Claude is told about the person.
func (e *Engine) Person() brain.Person {
	cvs, _ := e.S.CVs()
	for i := range cvs {
		e.fillCVSet(&cvs[i])
	}
	facts, _ := e.S.Facts()
	return brain.Person{Profile: e.S.Profile(), CVs: cvs, Facts: facts, Today: e.Now(), TurnedDown: e.TurnedDown(), Guidance: e.tailorGuidance()}
}

// AddCV takes in a CV file: reads it, structures it, and, for the first one,
// proposes who the person is and what to look for.
func (e *Engine) AddCV(ctx context.Context, filename string, data []byte) (store.CV, *brain.Proposal, error) {
	text, err := office.ExtractText(filename, data)
	if err != nil {
		return store.CV{}, nil, err
	}
	if len(strings.Fields(text)) < 60 {
		return store.CV{}, nil, errors.New("that file has very little text in it. Is it the right one?")
	}
	prof := e.S.Profile()

	var wg sync.WaitGroup
	var model cv.CV
	var prop brain.Proposal
	var merr, perr error
	wg.Add(2)
	go func() { defer wg.Done(); model, merr = e.brain.StructureCV(ctx, text) }()
	go func() {
		defer wg.Done()
		prop, perr = e.brain.Propose(ctx, text, strings.TrimSpace(prof.City+" "+prof.Country))
	}()
	wg.Wait()
	if merr != nil {
		return store.CV{}, nil, merr
	}
	if perr != nil {
		return store.CV{}, nil, perr
	}
	mb, _ := json.Marshal(model)
	name := strings.TrimSuffix(filepath.Base(strings.ReplaceAll(filename, `\`, "/")), filepath.Ext(filename))
	if prop.Focus != "" {
		name = strings.ToUpper(prop.Focus[:1]) + prop.Focus[1:] + " CV"
	}
	c := store.CV{Name: name, Filename: filename, Text: text, Model: mb, Focus: prop.Focus}
	id, err := e.S.AddCV(c, data)
	if err != nil {
		return store.CV{}, nil, err
	}
	c.ID = id
	e.S.Log(store.Activity{Kind: "cv", Text: fmt.Sprintf("Read your CV %q", filename)})

	// The first CV fills in whatever the profile doesn't have yet.
	if prof.Name == "" {
		prof.Name = firstOf(prop.Name, model.Name)
	}
	if prof.Headline == "" {
		prof.Headline, prof.Summary, prof.Years = prop.Headline, prop.Summary, prop.Years
		prof.Strengths, prof.Rare = prop.Strengths, prop.Rare
	}
	if prof.Home == "" {
		prof.Home = prop.Home
	}
	if len(prof.Titles.All()) == 0 {
		prof.Titles = store.Titles{Level: prop.Level, StepUp: prop.StepUp, Sideways: prop.Sideways}
		prof.Domain = lowerAll(prop.Domain)
	}
	if err := e.S.SaveProfile(prof); err != nil {
		return c, &prop, err
	}
	return c, &prop, nil
}

func firstOf(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func lowerAll(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CVModel returns a stored CV in structured form.
func (e *Engine) CVModel(id int64) (cv.CV, error) {
	c, err := e.S.CV(id)
	if err != nil {
		return cv.CV{}, err
	}
	var m cv.CV
	if err := json.Unmarshal(c.Model, &m); err != nil {
		return cv.CV{}, err
	}
	return m, nil
}

// FinishSetup marks setup done and starts the first search.
func (e *Engine) FinishSetup() error {
	p := e.S.Profile()
	if p.City == "" {
		return errors.New("say where you want to work first")
	}
	if len(p.Titles.All()) == 0 {
		return errors.New("add at least one job title to look for")
	}
	p.SetupDone = true
	if err := e.S.SaveProfile(p); err != nil {
		return err
	}
	e.askBasics()
	e.Go("employers", "Finding employers that hire people like you", func(ctx context.Context) error {
		if err := e.SeedEmployers(ctx, 24); err != nil {
			e.problem("Finding employers", err)
		}
		return nil
	})
	e.StartSearch("full")
	return nil
}

// askBasics queues the questions every application form asks, once.
func (e *Engine) askBasics() {
	p := e.S.Profile()
	where := firstOf(p.Country, p.City, "there")
	if p.WorkStatus == "" {
		e.S.Ask(store.Question{Key: "work_status", Weight: 100,
			Text:    "Every form asks whether you can legally work in " + where + ", and recruiters filter on it. What's true for you" + map[bool]string{true: " on arrival", false: ""}[p.ArriveOn != ""] + "?",
			Why:     "Until I know, I leave that question blank on every form.",
			Options: []string{"Citizen", "Permanent resident", "Work permit", "Not yet"}})
	}
	if p.PayFloor == 0 {
		e.S.Ask(store.Question{Key: "pay_floor", Weight: 60,
			Text: "What's the lowest yearly pay you'd accept? I use it to skip roles below it and to answer salary questions.",
			Why:  "Type a number, like 120000."})
	}
	if p.ArriveOn != "" && !p.StartEarly {
		e.S.Ask(store.Question{Key: "start_early", Weight: 50,
			Text:    "Would you start a job remotely before you arrive?",
			Why:     "If yes, letters say so, which removes the main reason to pass on someone who hasn't landed.",
			Options: []string{"Yes", "No"}})
	}
}

// Answer applies the person's answer to a queued question.
func (e *Engine) Answer(id int64, answer string) error {
	q, err := e.S.Question(id)
	if err != nil {
		return err
	}
	answer = strings.TrimSpace(answer)
	p := e.S.Profile()
	low := strings.ToLower(answer)
	switch q.Key {
	case "work_status":
		switch {
		case strings.Contains(low, "citizen"):
			p.WorkStatus = "citizen"
		case strings.Contains(low, "resident"):
			p.WorkStatus = "resident"
		case strings.Contains(low, "permit"):
			p.WorkStatus = "permit"
		default:
			p.WorkStatus = "none"
		}
		e.S.SaveProfile(p)
		yes := map[string]string{"citizen": "Yes", "resident": "Yes", "permit": "Yes", "none": "No"}[p.WorkStatus]
		e.S.SaveAnswer("Are you legally authorized to work in "+firstOf(p.Country, "this country")+"?", yes)
		if p.WorkStatus != "none" {
			e.S.SaveAnswer("Will you now or in the future require sponsorship for employment visa status?", "No")
		}
	case "pay_floor":
		n := 0
		for _, r := range answer {
			if r >= '0' && r <= '9' {
				n = n*10 + int(r-'0')
			}
		}
		if n > 0 && n < 1000 {
			n *= 1000
		}
		if n == 0 {
			return errors.New("type a number, like 120000")
		}
		p.PayFloor = n
		if p.PayUnit == "" {
			p.PayUnit = "a year"
		}
		e.S.SaveProfile(p)
	case "start_early":
		p.StartEarly = strings.HasPrefix(low, "y")
		e.S.SaveProfile(p)
	default:
		// A question a form asked is answered the same way on every form that
		// asks it, without asking Claude again.
		if strings.HasPrefix(q.Key, "form:") && answer != "" {
			e.S.SaveAnswer(q.Text, answer)
		}
		// A question tailoring asked: the answer is a fact worth keeping.
		if answer != "" {
			e.S.AddFact(strings.TrimSuffix(q.Text, "?")+": "+answer, "your answer")
			e.lookForCVIdeas(q.Text, answer)
		}
	}
	return e.S.AnswerQuestion(id, answer)
}
