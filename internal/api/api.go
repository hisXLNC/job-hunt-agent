// Package api is the local interface: the pages and the browser extension
// talk to Job Hunt through it. It listens on this computer only.
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	jobhunt "jobhunt"
	"jobhunt/internal/trace"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/connector"
	"jobhunt/internal/cv"
	"jobhunt/internal/door"
	"jobhunt/internal/engine"
	"jobhunt/internal/llm"
	"jobhunt/internal/old"
	"jobhunt/internal/store"
)

// How long a role counts as fresh: the number on the Fresh tab and the rows under it use the same two days.
const freshFor = 48 * time.Hour

// Version is shown at the bottom left and under Settings, This computer. Release
// builds are given the number in the VERSION file.
var Version = "preview"

// Server serves the pages and the API.
type Server struct {
	E    *engine.Engine
	S    *store.Store
	Web  fs.FS
	Port int
	Quit func() // stops the program; set by main
	// Show opens Job Hunt's own window, or brings it forward, on a page; nil where there is none.
	Show func(page string)
	// Startup reads and SetStartup changes whether Job Hunt starts when the
	// person signs in to Windows; nil where there is no such thing.
	Startup    func() (on, can bool)
	SetStartup func(on bool) error
	// Restart stops the program and starts it again; nil where it can't.
	Restart func() error
	// PC is what only this computer can do (wake timers, folders, Claude Code).
	PC Machine
	// ClaudeApp is the Claude app's settings on this computer; nil where they
	// are not to be touched (the demo).
	ClaudeApp func() connector.ClaudeApp

	// Door knows the person's own window and programs from everybody else on this computer.
	// Without one nothing is let in.
	Door *door.Door

	mu      sync.Mutex
	pending ExtSet   // the extension asking to connect, if any
	ask     *doorAsk // the browser asking to be let in, if any

	mux     *http.ServeMux
	inner   http.Handler // the guarded routes; the assistant calls them like a page would
	assist  assistState
	phone   phoneState
	connect connectorState
}

// ExtSet is the paired browser extension. The extension makes up a secret
// key and sends it with every request; only the key's SHA-256 is kept here.
type ExtSet struct {
	ID       string `json:"id"`
	KeyHash  string `json:"key_hash,omitempty"`
	PairedAt int64  `json:"paired_at"`
}

// Code is the short code shown in both the side panel and the app, so the
// person can see they are approving the panel in front of them.
func (x ExtSet) Code() string {
	if len(x.KeyHash) < 6 {
		return ""
	}
	return strings.ToUpper(x.KeyHash[:6])
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func validKey(key string) bool {
	if len(key) < 32 || len(key) > 128 {
		return false
	}
	for _, c := range key {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

type apiError struct {
	code int
	msg  string
}

func (e *apiError) Error() string { return e.msg }

func bad(msg string) error { return &apiError{400, msg} }

// sentence writes a reason the way it is shown: a capital first, a full stop last.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

type handler func(w http.ResponseWriter, r *http.Request) (any, error)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(lists(v))
}

// say turns an error into words for the person.
func say(err error) (int, string) {
	var ae *apiError
	var lim *llm.LimitError
	var auth *llm.AuthError
	switch {
	case errors.As(err, &ae):
		return ae.code, ae.msg
	case errors.Is(err, store.ErrNotFound):
		return 404, "That isn't here any more."
	case errors.Is(err, llm.ErrNotConnected):
		return 409, "Claude isn't connected yet. Connect it under Settings → Connections."
	case errors.As(err, &lim):
		return 429, lim.Msg
	case errors.As(err, &auth):
		return 401, auth.Msg
	case errors.Is(err, context.DeadlineExceeded):
		return 504, "That took too long. Try again."
	}
	return 400, err.Error()
}

func (s *Server) wrap(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		began := time.Now()
		defer func() {
			if p := recover(); p != nil {
				trace.Log("problem", "panic in %s %s: %v ⏎ %s", r.Method, r.URL.Path, p, debug.Stack())
				writeJSON(w, 500, map[string]string{"error": "Something went wrong inside Job Hunt. It is in the debugging record under Settings, This computer, If something goes wrong."})
			}
		}()
		out, err := h(w, r)
		took := time.Since(began)
		if err != nil {
			code, msg := say(err)
			trace.Log("request", "%s %s -> %d in %s: %s (%v)", r.Method, r.URL.Path, code, trace.Took(took), msg, err)
			writeJSON(w, code, map[string]string{"error": msg})
			return
		}
		if (r.Method != "GET" || took > 700*time.Millisecond) && r.URL.Path != "/api/debug/note" {
			trace.Log("request", "%s %s -> 200 in %s", r.Method, r.URL.Path, trace.Took(took))
		}
		if out == nil {
			out = map[string]bool{"ok": true}
		}
		if _, raw := out.(noBody); raw {
			return
		}
		writeJSON(w, 200, out)
	}
}

type noBody struct{}

func idOf(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}

func qInt(r *http.Request, key string, def int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(key)); err == nil {
		return n
	}
	return def
}

func read(r *http.Request, out any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return bad("couldn't read the request")
	}
	if len(b) == 0 {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return bad("couldn't understand the request")
	}
	return nil
}

var windowPage = regexp.MustCompile(`^#/[A-Za-z0-9/_?=&.-]{0,200}$`)

func (s *Server) origin() string { return fmt.Sprintf("http://127.0.0.1:%d", s.Port) }

func (s *Server) ext() ExtSet {
	var x ExtSet
	s.S.Get("ext", &x)
	return x
}

// guard keeps everyone but this computer's own pages and the one approved
// extension out.
func (s *Server) guard(next http.Handler) http.Handler {
	hosts := map[string]bool{fmt.Sprintf("127.0.0.1:%d", s.Port): true, fmt.Sprintf("localhost:%d", s.Port): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A page on the internet that points a name at 127.0.0.1 arrives with
		// its own name in Host.
		if !hosts[r.Host] {
			http.Error(w, "not here", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			if !s.atTheDoor(w, r) {
				next.ServeHTTP(w, r)
			}
			return
		}
		o := r.Header.Get("Origin")
		key := r.Header.Get("X-JobHunt-Ext")
		extOrigin := strings.HasPrefix(o, "chrome-extension://")
		own := key == "" && (o == "" || o == s.origin() || o == fmt.Sprintf("http://localhost:%d", s.Port))
		// The browser leaves Origin off some of an extension's requests, so
		// the extension is known by the key it sends, not by where it says
		// it comes from.
		fromExt := extOrigin || (o == "" && key != "")
		switch {
		case own:
			// A browser says when a request was started by some other site
			// (an image or script tag pointed here). Those get nothing.
			if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
				http.Error(w, "not allowed", http.StatusForbidden)
				return
			}
			// Our own pages always send the marker header on anything that
			// changes something; a form on another site cannot.
			if r.Method != "GET" && r.Header.Get("X-JobHunt") != "1" {
				http.Error(w, "not allowed", http.StatusForbidden)
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/ext/") && r.URL.Path != "/api/ext/pair" && r.URL.Path != "/api/ext/unpair" {
				http.Error(w, "not allowed", http.StatusForbidden)
				return
			}
			// Being on this computer is not enough: another account on it, or
			// a program that can't read the person's files, is not the person.
			if s.atTheDoor(w, r) {
				return
			}
		case fromExt:
			if !strings.HasPrefix(r.URL.Path, "/api/ext/") {
				http.Error(w, "not allowed", http.StatusForbidden)
				return
			}
			if extOrigin {
				w.Header().Set("Access-Control-Allow-Origin", o)
				w.Header().Set("Vary", "Origin")
				if r.Method == http.MethodOptions {
					w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-JobHunt-Ext")
					w.Header().Set("Access-Control-Max-Age", "600")
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			if !validKey(key) {
				writeJSON(w, 403, map[string]string{"error": "This side panel didn't say who it is. Reload the extension."})
				return
			}
			hash := hashKey(key)
			if x := s.ext(); x.KeyHash == "" || subtle.ConstantTimeCompare([]byte(x.KeyHash), []byte(hash)) != 1 {
				if r.URL.Path == "/api/ext/hello" {
					id := strings.TrimPrefix(o, "chrome-extension://")
					if !validExtID(id) {
						id = ""
					}
					s.mu.Lock()
					changed := s.pending.KeyHash != hash
					s.pending = ExtSet{ID: id, KeyHash: hash}
					s.mu.Unlock()
					if changed {
						s.S.Changed("connections", "state")
					}
				}
				writeJSON(w, 403, map[string]string{"error": "Open Job Hunt and approve this side panel under Settings, Connections.", "pair": "pending"})
				return
			}
		default:
			http.Error(w, "not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func validExtID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if c < 'a' || c > 'p' {
			return false
		}
	}
	return true
}

// Handler builds the whole HTTP surface.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	h := func(pattern string, fn handler) { mux.HandleFunc(pattern, s.wrap(fn)) }
	e, st := s.E, s.S

	// ---- the shell --------------------------------------------------------------
	h("GET /api/state", func(w http.ResponseWriter, r *http.Request) (any, error) { return s.state(), nil })
	mux.HandleFunc("GET /api/events", s.events)

	// ---- today ------------------------------------------------------------------
	h("GET /api/today", func(w http.ResponseWriter, r *http.Request) (any, error) {
		b := e.Today()
		e.MarkSeen()
		return b, nil
	})
	h("POST /api/questions/{id}/answer", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Answer string `json:"answer"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.Answer(idOf(r), in.Answer)
	})
	h("GET /api/find", func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(q) < 2 {
			return map[string]any{"roles": []any{}, "people": []any{}, "companies": []any{}}, nil
		}
		roles, _, _ := st.Roles(store.RoleFilter{Search: q, Closed: []string{"", "rejected", "expired", "withdrawn"}, Limit: 6, Sort: "fit"})
		people, _ := st.People(store.PeopleFilter{Search: q})
		if len(people) > 5 {
			people = people[:5]
		}
		var comps []store.Company
		all, _ := st.Companies("following", "suggested")
		for _, c := range all {
			if strings.Contains(strings.ToLower(c.Name), strings.ToLower(q)) && len(comps) < 5 {
				comps = append(comps, c)
			}
		}
		return map[string]any{"roles": roles, "people": people, "companies": comps}, nil
	})

	// ---- setup, profile, CVs ------------------------------------------------------
	h("GET /api/profile", func(w http.ResponseWriter, r *http.Request) (any, error) { return st.Profile(), nil })
	h("PUT /api/profile", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p := st.Profile()
		done := p.SetupDone
		if err := read(r, &p); err != nil {
			return nil, err
		}
		p.SetupDone = done
		p.City, p.Country, p.Name = strings.TrimSpace(p.City), strings.TrimSpace(p.Country), strings.TrimSpace(p.Name)
		if !store.KnownLetterStyle(p.LetterStyle) {
			return nil, bad("The letter style is one of: " + strings.Join(store.LetterStyles, ", ") + ".")
		}
		if p.ChaseAfter() > 60 || (p.ChaseDays != nil && *p.ChaseDays < 0) {
			return nil, bad("Follow up after 0 to 60 days (0 means never).")
		}
		if p.KeepFit != nil && (*p.KeepFit < 30 || *p.KeepFit > 95) {
			return nil, bad("The fit a role needs is between 30 and 95.")
		}
		if p.PrepareFit != nil && (*p.PrepareFit < 30 || *p.PrepareFit > 100) {
			return nil, bad("The fit to write documents at is between 30 and 100.")
		}
		if p.PrepareMax < 0 || p.PrepareMax > 200 {
			return nil, bad("The most to prepare in one search is 0 (no limit) to 200.")
		}
		if p.NoteChars != 0 && p.NoteChars != 200 && p.NoteChars != 300 {
			return nil, bad("A LinkedIn note is 300 or 200 characters long.")
		}
		if len(p.Matters) > 1500 {
			return nil, bad("Keep what matters to you under 1,500 characters.")
		}
		p.Matters = strings.TrimSpace(p.Matters)
		// What the person wants: a few short lines each.
		if p.Seniority != "" && !slices.Contains(store.Seniorities, p.Seniority) {
			return nil, bad("The level is one of: " + strings.Join(store.Seniorities, ", ") + ".")
		}
		if p.Terms != "" && p.Terms != "permanent" && p.Terms != "contract" {
			return nil, bad("Permanent or contract: permanent, contract, or empty for either.")
		}
		for _, list := range []*[]string{&p.Industries, &p.NoIndustries, &p.DealBreakers} {
			var keep []string
			for _, x := range *list {
				if x = strings.Join(strings.Fields(x), " "); x != "" && len(keep) < 20 {
					keep = append(keep, string([]rune(x)[:min(len([]rune(x)), 100)]))
				}
			}
			*list = keep
		}
		if p.CareerPath = strings.TrimSpace(p.CareerPath); len(p.CareerPath) > 300 {
			return nil, bad("Keep the career path under 300 characters.")
		}
		if p.Goal() > 100 || (p.WeeklyGoal != nil && *p.WeeklyGoal < 0) {
			return nil, bad("Applications a week is 0 to 100 (0 means no goal).")
		}
		if p.NotesGoal < 0 || p.NotesGoal > 100 {
			return nil, bad("Notes a day is 0 to 100 (0 means no goal).")
		}
		// The closing under a letter: a few short lines, no more.
		sig := strings.Split(strings.ReplaceAll(p.Signature, "\r", ""), "\n")
		var lines []string
		for _, l := range sig {
			if l = strings.TrimSpace(l); l != "" && len(lines) < 4 {
				lines = append(lines, string([]rune(l)[:min(len([]rune(l)), 80)]))
			}
		}
		p.Signature = strings.Join(lines, "\n")
		if p.ArriveOn != "" {
			if _, err := time.Parse("2006-01-02", p.ArriveOn); err != nil {
				return nil, bad("The arrival date should look like 2027-01-15.")
			}
		}
		for i := range p.Domain {
			p.Domain[i] = strings.ToLower(strings.TrimSpace(p.Domain[i]))
		}
		was := st.Profile()
		if err := st.SaveProfile(p); err != nil {
			return nil, err
		}
		// The limits apply to the roles already found, not only to the next search.
		if was.PayStrict != p.PayStrict || was.PayFloor != p.PayFloor || was.MaxAgeDays != p.MaxAgeDays || strings.Join(was.NoTypes, ",") != strings.Join(p.NoTypes, ",") {
			e.ApplyLimits()
		}
		return st.Profile(), nil
	})
	h("POST /api/setup/finish", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p := st.Profile()
		if cvs, _ := st.CVs(); len(cvs) == 0 {
			return nil, bad("Add your CV first.")
		}
		if p.City == "" {
			return nil, bad("Say which city you want to work in.")
		}
		if len(p.Titles.All()) == 0 {
			return nil, bad("Add at least one job title to look for.")
		}
		return nil, e.FinishSetup()
	})
	h("GET /api/cvs", func(w http.ResponseWriter, r *http.Request) (any, error) {
		cvs, err := st.CVs()
		for i := range cvs {
			cvs[i].Text = ""
		}
		return cvs, err
	})
	h("POST /api/cvs", func(w http.ResponseWriter, r *http.Request) (any, error) {
		name := path.Base(strings.ReplaceAll(r.URL.Query().Get("name"), `\`, "/"))
		data, err := io.ReadAll(io.LimitReader(r.Body, 15<<20))
		if err != nil || len(data) == 0 {
			return nil, bad("That file is empty.")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
		defer cancel()
		c, prop, err := e.AddCV(ctx, name, data)
		if err != nil {
			return nil, err
		}
		c.Text = ""
		return map[string]any{"cv": c, "proposal": prop, "profile": st.Profile()}, nil
	})
	h("PUT /api/cvs/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := st.CV(idOf(r))
		if err != nil {
			return nil, err
		}
		var in struct {
			Name, Focus *string
			Titles      *[]string `json:"titles"`
			Keywords    *[]string `json:"keywords"`
			LetterStyle *string   `json:"letter_style"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
			c.Name = strings.TrimSpace(*in.Name)
		}
		if in.Focus != nil {
			c.Focus = strings.TrimSpace(*in.Focus)
		}
		if in.Titles != nil || in.Keywords != nil || in.LetterStyle != nil {
			set := e.CVSet(c.ID)
			if in.Titles != nil {
				set.Titles = *in.Titles
			}
			if in.Keywords != nil {
				set.Keywords = *in.Keywords
			}
			if in.LetterStyle != nil {
				set.LetterStyle = *in.LetterStyle
			}
			if err := e.SetCVSet(c.ID, set); err != nil {
				return nil, bad(capitalise(err.Error()) + ".")
			}
		}
		return nil, st.UpdateCV(c)
	})
	// Removing a CV scores and tailors again the roles waiting on it.
	h("DELETE /api/cvs/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if _, err := st.CV(idOf(r)); err != nil {
			return nil, err
		}
		n, err := e.RemoveCV(idOf(r))
		if err != nil {
			return nil, bad(err.Error())
		}
		return map[string]int{"redoing": n}, nil
	})
	// What the CV page shows: what Claude read, the screening-system check, the settings.
	h("GET /api/cvs/{id}/look", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.LookAtCV(idOf(r)) })
	h("POST /api/cvs/{id}/titles", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		titles, err := e.MoreTitles(ctx, idOf(r))
		return map[string]any{"titles": titles}, err
	})
	// A new file in place of a CV: the same CV, read again.
	h("POST /api/cvs/{id}/file", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		name := path.Base(strings.ReplaceAll(r.URL.Query().Get("name"), `\`, "/"))
		data, err := io.ReadAll(io.LimitReader(r.Body, 15<<20))
		if err != nil || len(data) == 0 {
			return nil, bad("That file is empty.")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
		defer cancel()
		n, err := e.ReplaceCV(ctx, idOf(r), name, data)
		if err != nil {
			return nil, err
		}
		return map[string]int64{"redoing": int64(n), "id": e.CVInUse(idOf(r))}, nil
	})
	h("GET /api/cvs/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		m, err := e.CVModel(idOf(r))
		return m, err
	})
	h("GET /api/cvs/{id}/file", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.BaseCVFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})

	// ---- roles ---------------------------------------------------------------------
	h("GET /api/roles", func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		size := min(max(qInt(r, "size", 12), 1), 1000)
		page := max(qInt(r, "page", 1), 1)
		f := store.RoleFilter{Search: q.Get("q"), Band: q.Get("band"), MinFit: qInt(r, "minfit", 0), MinPay: qInt(r, "minpay", 0), Sort: q.Get("sort"), Limit: size, Offset: (page - 1) * size,
			CompanyID: int64(qInt(r, "company", 0)), Saved: q.Get("saved") == "1"}
		now := e.Now().Unix()
		if q.Get("later") == "1" {
			f.Later = now
		}
		if v := q.Get("stage"); v != "" {
			f.Stages = strings.Split(v, ",")
		}
		switch v := q.Get("closed"); v {
		case "":
		case "all":
			f.Closed = []string{"*"}
		default:
			f.Closed = strings.Split(v, ",")
		}
		if f.Sort == "" {
			f.Sort = "age"
		}
		roles, total, err := st.Roles(f)
		if err != nil {
			return nil, err
		}
		type item struct {
			store.Role
			Preparing bool    `json:"preparing"`
			Rating    float64 `json:"rating,omitempty"` // what employees rate the employer, out of 5
		}
		out := make([]item, len(roles))
		ratings := e.Ratings()
		for i, x := range roles {
			out[i] = item{x, e.Preparing(x.ID), ratings[x.CompanyID]}
		}
		counts, _ := st.RoleCounts()
		// Not stages: roles put away until a day, and ones a tidy would close.
		counts["later"] = st.Count(`SELECT COUNT(*) FROM roles WHERE closed = '' AND later_until > ?`, now)
		counts["taken_down"] = e.TakenDown()
		return map[string]any{"roles": out, "total": total, "page": page, "size": size, "counts": counts, "now": now}, nil
	})
	h("GET /api/board", func(w http.ResponseWriter, r *http.Request) (any, error) {
		out := map[string]any{}
		counts, _ := st.RoleCounts()
		for _, stage := range []string{"found", "ready", "applied", "reply", "interview", "offer"} {
			roles, _, _ := st.Roles(store.RoleFilter{Stages: []string{stage}, Sort: "age", Limit: 6})
			out[stage] = roles
		}
		out["counts"] = counts
		return out, nil
	})
	h("POST /api/roles", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Company, Title, Location, URL, Description string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		id, err := e.AddRole(in.Company, in.Title, in.Location, safeLink(in.URL), in.Description, "manual")
		return map[string]int64{"id": id}, err
	})
	// A posting from a link the person shared (the phone's Share, or pasted).
	h("POST /api/roles/link", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Text string `json:"text"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		id, err := e.AddFromLink(ctx, clipRunes(in.Text, 4000))
		if err != nil {
			return nil, bad(err.Error())
		}
		return map[string]int64{"id": id}, nil
	})
	// Writes every follow-up that is due, one after another. Nothing is sent.
	h("POST /api/roles/chaseall", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		n, err := e.WriteAllChases()
		if err != nil {
			return nil, bad(err.Error())
		}
		return map[string]int{"writing": n}, nil
	})
	// Closes (never deletes) roles whose posting is gone and that were never
	// prepared or applied to.
	h("POST /api/roles/tidy", func(w http.ResponseWriter, r *http.Request) (any, error) {
		n, err := e.ClearTakenDown()
		return map[string]int{"closed": n}, err
	})
	h("GET /api/roles/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return s.roleDetail(idOf(r)) })
	h("POST /api/roles/{id}/{action}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		var in struct {
			Why   string  `json:"why"`
			Stage string  `json:"stage"`
			CV    int64   `json:"cv"`
			Index int     `json:"index"`
			Off   bool    `json:"off"`
			After *string `json:"after"`
			Text  string  `json:"text"`
			How   string  `json:"how"`
			Style string  `json:"style"`
			Ask   string  `json:"ask"`
			Days  int     `json:"days"`
			Subj  string  `json:"subject"`
			Mute  bool    `json:"mute"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		role, err := st.Role(id)
		if err != nil {
			return nil, err
		}
		// Writing again asks Claude and takes a moment; the page waits for it.
		rewrite := func(do func(ctx context.Context) error) (any, error) {
			if e.LLM().Engine == "" {
				return nil, llm.ErrNotConnected
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			if err := do(ctx); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					return nil, bad("There is nothing written for this role yet.")
				}
				return nil, err
			}
			return nil, nil
		}
		switch r.PathValue("action") {
		case "prepare":
			if e.LLM().Engine == "" {
				return nil, llm.ErrNotConnected
			}
			e.Go(fmt.Sprintf("prepare:%d", id), "Preparing your documents", func(ctx context.Context) error { return e.Prepare(ctx, id) })
			return nil, nil
		case "read":
			e.Go(fmt.Sprintf("read:%d", id), "Reading a role", func(ctx context.Context) error { _, _, err := e.ReadRole(ctx, id); return err })
			return nil, nil
		case "applied":
			return nil, e.MarkApplied(id, in.How)
		case "no":
			if err := e.NotInterested(id, in.Why); err != nil {
				return nil, err
			}
			if in.Mute {
				return nil, e.MuteEmployer(role.CompanyID)
			}
			return nil, nil
		case "notes":
			return nil, e.SaveRoleNotes(id, in.Text)
		case "answers":
			if strings.TrimSpace(in.Text) == "" {
				return nil, bad("Paste the form's questions, one on each line.")
			}
			return rewrite(func(ctx context.Context) error { return e.AnswerQuestions(ctx, id, in.Text) })
		case "reopen":
			// A role set aside by a mute would be set aside again at the next start.
			if role, err := st.Role(id); err == nil && role.Closed == "screened" && role.ClosedWhy == store.MutedWhy {
				if c, err := st.Company(role.CompanyID); err == nil && c.State == "muted" {
					return nil, bad("You muted " + c.Name + ". Take the mute off the employer first, and its roles come back.")
				}
			}
			return nil, st.Reopen(id)
		case "close":
			if in.Stage != "rejected" && in.Stage != "withdrawn" && in.Stage != "expired" {
				return nil, bad("unknown way to close")
			}
			return nil, st.CloseRole(id, in.Stage, in.Why)
		case "stage":
			return nil, st.SetStage(id, in.Stage)
		case "save":
			return nil, st.SetSaved(id, !in.Off)
		case "cv":
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			return nil, e.SwitchCV(ctx, id, in.CV)
		case "change":
			return nil, e.SetChange(id, in.Index, in.Off, in.After)
		case "letter":
			return nil, e.SaveLetter(id, in.Text)
		case "letterstyle":
			if !store.KnownLetterStyle(in.Style) {
				return nil, bad("unknown letter style")
			}
			return rewrite(func(ctx context.Context) error { return e.RewriteLetter(ctx, id, in.Style, "") })
		case "askletter":
			if strings.TrimSpace(in.Ask) == "" {
				return nil, bad("Say what to change.")
			}
			return rewrite(func(ctx context.Context) error { return e.RewriteLetter(ctx, id, "", clipAsk(in.Ask)) })
		case "askcv":
			if strings.TrimSpace(in.Ask) == "" {
				return nil, bad("Say what to change.")
			}
			return rewrite(func(ctx context.Context) error { return e.RetailorCV(ctx, id, clipAsk(in.Ask)) })
		case "undoletter":
			if err := e.UndoLetter(id); errors.Is(err, store.ErrNotFound) {
				return nil, bad("There is no earlier letter to put back.")
			} else {
				return nil, err
			}
		case "undocv":
			if err := e.UndoCV(id); errors.Is(err, store.ErrNotFound) {
				return nil, bad("There is no earlier version to put back.")
			} else {
				return nil, err
			}
		case "later":
			// days 0 brings the role back to Today now.
			if in.Days != 0 && in.Days != 1 && in.Days != 3 && in.Days != 7 {
				return nil, bad("Save for later takes 1, 3 or 7 days (0 brings it back).")
			}
			if err := e.Later(id, in.Days); err != nil {
				return nil, bad(err.Error())
			}
			return nil, nil
		case "unapply":
			if err := e.Unapply(id); err != nil {
				return nil, bad(capitalise(err.Error()) + ".")
			}
			return nil, nil
		case "chase":
			if role.AppliedAt == 0 || role.Closed != "" {
				return nil, bad("A follow-up is for a role you applied to and that is still open.")
			}
			var was engine.ChaseDoc
			if st.Doc(id, "chase", &was); was.SentAt > 0 {
				return nil, bad("You already followed up on this one. A second follow-up rarely helps.")
			}
			return rewrite(func(ctx context.Context) error { return e.WriteChase(ctx, id) })
		case "chasesave":
			if err := e.SaveChase(id, in.Subj, in.Text); errors.Is(err, store.ErrNotFound) {
				return nil, bad("There is no follow-up written for this role yet.")
			} else {
				return nil, err
			}
		case "chasesent":
			return nil, e.ChaseSent(id)
		case "chasedrop":
			return nil, e.ChaseDropped(id)
		case "case":
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			return nil, e.WriteCase(ctx, id)
		case "check":
			return rewrite(func(ctx context.Context) error { return e.CheckCV(ctx, id) })
		case "words":
			return rewrite(func(ctx context.Context) error { return e.LookAtWords(ctx, id) })
		case "offer":
			if strings.TrimSpace(in.Text) == "" {
				return nil, bad("Paste the offer first.")
			}
			return rewrite(func(ctx context.Context) error { return e.WeighOffer(ctx, id, clipRunes(in.Text, 12000)) })
		case "noreply":
			return rewrite(func(ctx context.Context) error { return e.WriteNoReply(ctx, id) })
		case "findsite":
			if e.OwnSiteFromSearches(role) == "" && e.LLM().Engine == "" {
				return nil, llm.ErrNotConnected
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			if err := e.FindOwnSite(ctx, id); err != nil {
				return nil, bad(capitalise(err.Error()) + ".")
			}
			return nil, nil
		}
		return nil, bad("unknown action")
	})
	// A picture of the person's handwritten signature, put in their letters.
	h("POST /api/profile/signature-picture", func(w http.ResponseWriter, r *http.Request) (any, error) {
		data, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil || len(data) == 0 {
			return nil, bad("That file is empty.")
		}
		if err := e.SetSignaturePicture(data); err != nil {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("DELETE /api/profile/signature-picture", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.SetSignaturePicture(nil)
	})
	h("GET /api/profile/signature-picture", func(w http.ResponseWriter, r *http.Request) (any, error) {
		pic := e.SignaturePicture()
		if pic == nil {
			return nil, store.ErrNotFound
		}
		w.Header().Set("Content-Type", "image/"+pic.Ext)
		w.Header().Set("Cache-Control", "no-store")
		w.Write(pic.Data)
		return noBody{}, nil
	})
	// The person's own CV or letter file for a role, sent instead of Job Hunt's.
	h("POST /api/roles/{id}/own/{kind}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		name := path.Base(strings.ReplaceAll(r.URL.Query().Get("name"), `\`, "/"))
		data, err := io.ReadAll(io.LimitReader(r.Body, 11<<20))
		if err != nil || len(data) == 0 {
			return nil, bad("That file is empty.")
		}
		if err := e.SetOwnFile(idOf(r), r.PathValue("kind"), name, data); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("DELETE /api/roles/{id}/own/{kind}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.DropOwnFile(idOf(r), r.PathValue("kind")); err != nil {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("GET /api/roles/{id}/cv.docx", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.CVFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	h("GET /api/roles/{id}/old-cv", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.OldCVFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	h("GET /api/roles/{id}/letter.docx", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.LetterFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	h("GET /api/roles/{id}/cv.pdf", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.CVPDF(idOf(r))
		return viewPDF(w, r, f.Name, f.Data, err)
	})
	h("GET /api/roles/{id}/letter.pdf", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.LetterPDF(idOf(r))
		return viewPDF(w, r, f.Name, f.Data, err)
	})
	// The letter and the CV in one file, letter first, for forms that take one.
	h("GET /api/roles/{id}/both.pdf", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.PackPDF(idOf(r))
		if errors.Is(err, engine.ErrOwnFile) {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return sendFile(w, f.Name, f.Data, err)
	})

	// ---- radar ---------------------------------------------------------------------
	h("GET /api/radar", func(w http.ResponseWriter, r *http.Request) (any, error) {
		now := e.Now()
		fresh, _, _ := st.Roles(store.RoleFilter{Stages: []string{"found", "ready"}, Sort: "age", Limit: 60})
		var recent []engine.Glance
		for _, x := range fresh {
			// Only roles that have been read: an unscored row says nothing yet.
			if now.Unix()-x.Age() < int64(freshFor/time.Second) && len(recent) < 8 && x.Fit >= 0 {
				recent = append(recent, e.RoleGlance(x))
			}
		}
		runs, _ := st.Runs("", 8)
		var search engine.SearchState
		st.Get("search", &search)
		p := st.Profile()
		return map[string]any{"fresh": recent, "runs": runs, "search": search, "status": e.Status(), "titles": p.Titles, "domain": p.Domain, "avoid": p.Avoid, "searched_in": engine.SearchedPlaces(p),
			"unread":  st.Count(`SELECT COUNT(*) FROM roles WHERE stage = 'new' AND closed = ''`),
			"cleared": st.Count(`SELECT COUNT(*) FROM roles WHERE closed = 'screened'`)}, nil
	})
	h("GET /api/companies", func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		states := []string{"following"}
		if v := q.Get("state"); v != "" {
			states = strings.Split(v, ",")
		}
		all, err := st.Companies(states...)
		if err != nil {
			return nil, err
		}
		search := strings.ToLower(strings.TrimSpace(q.Get("q")))
		var list []store.Company
		for _, c := range all {
			if search == "" || strings.Contains(strings.ToLower(c.Name+" "+c.Sector), search) {
				list = append(list, c)
			}
		}
		sortCompanies(list, q.Get("sort"))
		size := min(max(qInt(r, "size", 10), 1), 1000)
		page := max(qInt(r, "page", 1), 1)
		total := len(list)
		from := min((page-1)*size, total)
		return map[string]any{"companies": list[from:min(from+size, total)], "total": total, "page": page, "size": size,
			"following": st.Count(`SELECT COUNT(*) FROM companies WHERE state = 'following'`), "suggested": st.Count(`SELECT COUNT(*) FROM companies WHERE state = 'suggested'`), "muted": st.Count(`SELECT COUNT(*) FROM companies WHERE state = 'muted'`)}, nil
	})
	h("POST /api/companies", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Name, Site string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.Name) == "" {
			return nil, bad("Type the employer's name.")
		}
		c, _, err := st.UpsertCompany(store.Company{Name: strings.TrimSpace(in.Name), Site: safeLink(in.Site), State: "following", Source: "you"})
		if err != nil {
			return nil, err
		}
		// A page on a job system Job Hunt knows is settled at once; anything
		// else is looked at in the background.
		if b := safeLink(in.Site); b != "" && engine.KnownBoard(b) && e.SetBoardFromURL(c.ID, b) == nil {
			id := c.ID
			e.Go(fmt.Sprintf("about:%d", id), "", func(ctx context.Context) error { return e.DescribeEmployers(ctx, id) })
			return c, nil
		}
		id := c.ID
		e.Go(fmt.Sprintf("board:%d", id), "", func(ctx context.Context) error {
			err := e.DetectBoard(ctx, id)
			e.DescribeEmployers(ctx, id)
			return err
		})
		return c, nil
	})
	// One employer's page: its postings, your history there, people, reviews.
	h("GET /api/companies/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Employer(idOf(r)) })
	h("POST /api/companies/{id}/reviews", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, e.LookUpReviews(idOf(r)) })
	h("PUT /api/companies/{id}/note", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Text string `json:"text"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetEmployerNote(idOf(r), strings.TrimSpace(in.Text))
	})
	// The employer's picture, from its own site, kept after the first time.
	mux.HandleFunc("GET /api/companies/{id}/logo", func(w http.ResponseWriter, r *http.Request) {
		b, kind, ok := e.Logo(r.Context(), idOf(r))
		if !ok {
			// Only a settled "none" may be remembered by the browser; a look
			// still running or unanswered must be asked about again.
			if e.LogoSettled(idOf(r)) {
				w.Header().Set("Cache-Control", "private, max-age=600")
			} else {
				w.Header().Set("Cache-Control", "no-store")
			}
			http.Error(w, "no picture", http.StatusNotFound)
			return
		}
		// A picture from an employer's site: shown, and nothing else, also
		// when it is opened by itself.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Cache-Control", "private, max-age=604800")
		w.Write(b)
	})
	h("POST /api/companies/more", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		e.Go("employers", "Finding more employers that hire people like you", func(ctx context.Context) error { return e.SeedEmployers(ctx, 15) })
		return nil, nil
	})
	h("PUT /api/companies/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		c, err := st.Company(idOf(r))
		if err != nil {
			return nil, err
		}
		var in struct {
			State, Board, About *string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.About != nil {
			// The person's own words stand: nothing the program reads later replaces them.
			c.About, c.AboutFrom = clipText(strings.Join(strings.Fields(*in.About), " "), 600), "you"
			if c.About == "" {
				c.AboutFrom = ""
			}
			if err := st.SaveCompany(c); err != nil {
				return nil, err
			}
		}
		if in.State != nil {
			switch *in.State {
			case "following", "suggested", "muted":
				if err := e.SetEmployerState(c.ID, *in.State); err != nil {
					return nil, err
				}
			default:
				return nil, bad("unknown state")
			}
		}
		if in.Board != nil {
			if err := e.SetBoardFromURL(c.ID, *in.Board); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	// Where Job Hunt looks besides employers' own boards.
	h("GET /api/places", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Places(), nil })
	h("POST /api/places", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID, Name, URL string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.ID) == "" && strings.TrimSpace(in.URL) == "" {
			return nil, bad("Paste the address of the page that lists the jobs.")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		pl, found, note, err := e.AddSite(ctx, strings.TrimSpace(in.ID), in.Name, in.URL)
		if err != nil {
			return nil, bad(strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + ".")
		}
		return map[string]any{"place": pl, "found": found, "note": note}, nil
	})
	h("POST /api/places/switch", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID string
			On bool
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetPlaceOn(in.ID, in.On)
	})
	h("POST /api/places/remove", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ ID string }
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.RemoveSite(in.ID)
	})
	h("POST /api/search", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Kind string `json:"kind"`
		}
		read(r, &in)
		if in.Kind != "fast" {
			in.Kind = "full"
		}
		e.Resume("search")
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		if !e.StartSearch(in.Kind) {
			return nil, bad("A search is already running.")
		}
		return nil, nil
	})
	// Search now, ignoring the schedule: a week back, then the roles the rules
	// set aside lately are checked again. For the person's own button only: it
	// can bring set-aside roles back, so it is not on the assistant's list.
	h("POST /api/search/force", func(w http.ResponseWriter, r *http.Request) (any, error) {
		e.Resume("search")
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		if !e.StartSearch("force") {
			return nil, bad("A search is already running.")
		}
		return nil, nil
	})
	// Score again: first what it would do, then doing it. Like the search
	// above, for the person's own button only.
	h("GET /api/rescore", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.RescoreEstimate() })
	h("POST /api/rescore", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			All bool `json:"all"`
		}
		read(r, &in)
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		if !e.StartRescore(in.All) {
			return nil, bad("Job Hunt is already scoring them again.")
		}
		return nil, nil
	})
	h("POST /api/pause", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Paused bool `json:"paused"`
			Days   int  `json:"days"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Paused && in.Days > 0 {
			if in.Days > 60 {
				return nil, bad("A pause for a set time is at most 60 days.")
			}
			e.PauseFor(in.Days)
			return nil, nil
		}
		e.SetPaused(in.Paused)
		return nil, nil
	})

	// ---- people --------------------------------------------------------------------
	h("GET /api/people", func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		f := store.PeopleFilter{Kind: q.Get("kind"), Search: q.Get("q"), KnowYou: q.Get("know") == "1", CompanyID: int64(qInt(r, "company", 0))}
		if v := q.Get("state"); v != "" {
			f.States = strings.Split(v, ",")
		}
		all, err := st.People(f)
		if err != nil {
			return nil, err
		}
		size := min(max(qInt(r, "size", 8), 1), 1000)
		page := max(qInt(r, "page", 1), 1)
		total := len(all)
		from := min((page-1)*size, total)
		know, byKind := st.KnowYou()
		kinds, _ := st.Pairs(`SELECT kind, COUNT(*) FROM people WHERE state != 'skipped' GROUP BY 1`)
		return map[string]any{"people": all[from:min(from+size, total)], "total": total, "page": page, "size": size, "know": know, "know_by_kind": byKind, "kinds": kinds, "doors": e.Doors(),
			"finding": e.Busy("people")}, nil
	})
	h("POST /api/people", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			store.Person
			CompanyName string `json:"company_name"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		in.Person.ID = 0
		id, err := e.AddPerson(in.Person, in.CompanyName)
		return map[string]int64{"id": id}, err
	})
	h("POST /api/people/find", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		if !e.Go("people", "Looking for people who would answer you", func(ctx context.Context) error { return e.FindPeople(ctx) }) {
			return nil, bad("Already looking.")
		}
		return nil, nil
	})
	h("POST /api/people/import", func(w http.ResponseWriter, r *http.Request) (any, error) {
		data, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		if err != nil {
			return nil, bad("couldn't read the file")
		}
		added, at, err := e.ImportConnections(data)
		return map[string]int{"added": added, "at_watched": at}, err
	})
	h("GET /api/people/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p, err := st.Person(idOf(r))
		if err != nil {
			return nil, err
		}
		notes, _ := st.Notes(p.ID)
		acts, _ := st.ActivityList(store.ActivityFilter{PersonID: p.ID, Limit: 20})
		return map[string]any{"person": p, "notes": notes, "activity": acts}, nil
	})
	h("PUT /api/people/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p, err := st.Person(idOf(r))
		if err != nil {
			return nil, err
		}
		var in struct {
			Name, Title, Kind, Why, URL, Email, State, Phone *string
			KnowsYou                                         *bool `json:"knows_you"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		set := func(dst *string, v *string) {
			if v != nil {
				*dst = strings.TrimSpace(*v)
			}
		}
		set(&p.Name, in.Name)
		set(&p.Title, in.Title)
		set(&p.Kind, in.Kind)
		set(&p.Why, in.Why)
		set(&p.Email, in.Email)
		set(&p.State, in.State)
		set(&p.Phone, in.Phone)
		if in.URL != nil {
			p.URL = safeLink(*in.URL)
		}
		if in.Email != nil && p.Email != "" {
			p.EmailSure = "sure"
		}
		if in.KnowsYou != nil {
			p.KnowsYouAt = 0
			if *in.KnowsYou {
				p.KnowsYouAt = e.Now().Unix()
			}
		}
		if p.Name == "" {
			return nil, bad("A person needs a name.")
		}
		return nil, st.SavePerson(p)
	})
	h("DELETE /api/people/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, st.DeletePerson(idOf(r)) })
	h("POST /api/people/{id}/note", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Purpose, Channel string
			Role             int64
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		return e.DraftNote(ctx, idOf(r), in.Purpose, in.Channel, in.Role)
	})
	h("PUT /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Subject, Body string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, st.SaveNoteText(idOf(r), in.Subject, in.Body)
	})
	h("POST /api/notes/{id}/{action}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		switch r.PathValue("action") {
		case "sent":
			return nil, e.NoteSent(id)
		case "replied":
			return nil, e.NoteReplied(id)
		case "quiet":
			st.NoteNudged(id, 0)
			return nil, nil
		case "later":
			st.NoteNudged(id, 5)
			return nil, nil
		}
		return nil, bad("unknown action")
	})
	h("DELETE /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, st.DeleteNote(idOf(r)) })

	// ---- replies -------------------------------------------------------------------
	h("GET /api/mail", func(w http.ResponseWriter, r *http.Request) (any, error) {
		q := r.URL.Query()
		size := min(max(qInt(r, "size", 8), 1), 1000)
		page := max(qInt(r, "page", 1), 1)
		f := store.MailFilter{State: q.Get("state"), Limit: size, Offset: (page - 1) * size}
		if v := q.Get("kind"); v != "" {
			f.Kinds = strings.Split(v, ",")
		} else if f.State != "new" { // what waits for the person is shown whatever it is: a doubtful one is of no kind
			f.Kinds = []string{"interview", "assessment", "question", "offer", "rejection", "receipt", "person"}
		}
		mails, total, err := st.Mails(f)
		set := e.MailSet()
		return map[string]any{"mail": mails, "total": total, "page": page, "size": size, "on": set.On, "note": set.Note, "last_at": set.LastAt,
			"waiting": st.Count(`SELECT COUNT(*) FROM mails WHERE state = 'new'`), "checking": e.Busy("mail")}, err
	})
	h("GET /api/mail/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return st.Mail(idOf(r)) })
	h("POST /api/mail", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			From, Subject, Body string
			Role                int64
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		id, err := e.PasteMail(ctx, in.From, in.Subject, in.Body, in.Role)
		return map[string]int64{"id": id}, err
	})
	h("POST /api/mail/check", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if !e.MailSet().On {
			return nil, bad("Connect your inbox first, under Settings → Connections.")
		}
		e.Go("mail", "Checking your inbox", func(ctx context.Context) error { return e.CheckMail(ctx) })
		return nil, nil
	})
	h("PUT /api/mail/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		m, err := st.Mail(idOf(r))
		if err != nil {
			return nil, err
		}
		var in struct {
			State, Draft *string
			Role         *int64
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.State != nil && (*in.State == "new" || *in.State == "done") {
			m.State = *in.State
		}
		if in.Draft != nil {
			m.Draft = *in.Draft
		}
		if in.Role != nil {
			m.RoleID = *in.Role
		}
		return nil, st.SaveMail(m)
	})
	h("DELETE /api/mail/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, st.DeleteMail(idOf(r)) })

	// ---- interviews ----------------------------------------------------------------
	h("GET /api/talks", func(w http.ResponseWriter, r *http.Request) (any, error) {
		now := e.Now()
		from := int64(qInt(r, "from", int(now.Add(-2*time.Hour).Unix())))
		to := int64(qInt(r, "to", int(now.AddDate(1, 0, 0).Unix())))
		up, err := st.Talks(from, to)
		past, _ := st.Talks(0, from)
		for i, j := 0, len(past)-1; i < j; i, j = i+1, j-1 {
			past[i], past[j] = past[j], past[i]
		}
		behind := len(past)
		if behind > 6 && r.URL.Query().Get("past") != "all" {
			past = past[:6]
		}
		return map[string]any{"upcoming": up, "past": past, "behind": behind}, err
	})
	h("POST /api/talks", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var t store.Talk
		if err := read(r, &t); err != nil {
			return nil, err
		}
		t.ID, t.Link = 0, linkOrPlace(t.Link)
		id, err := e.AddTalk(t)
		if err == nil {
			e.GoogleSoon()
		}
		return map[string]int64{"id": id}, err
	})
	h("GET /api/talks/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		t, err := st.Talk(idOf(r))
		out := map[string]any{"talk": t, "preparing": e.Busy(fmt.Sprintf("prep:%d", t.ID))}
		if err == nil {
			out["clash"] = e.Clash(t.At, t.Minutes)
			out["google"] = engine.GoogleCalendarLink(t.Title, t.At, t.Minutes, t.Link, "")
			out["in_google"] = e.TalkInGoogle(t.ID)
			out["went"] = e.TalkWent(t.ID)
			out["thanks"] = e.TalkThanks(t.ID)
			out["thanking"] = e.Busy(fmt.Sprintf("thanks:%d", t.ID))
		}
		return out, err
	})
	// After a conversation: how it went (the person's own button, so the
	// role moves with it) and a thank-you for them to send.
	h("POST /api/talks/{id}/went", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ How string }
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if err := e.SetTalkWent(idOf(r), in.How); err != nil {
			return nil, bad(err.Error())
		}
		return nil, nil
	})
	h("POST /api/talks/{id}/thanks", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		if _, err := st.Talk(id); err != nil {
			return nil, err
		}
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		e.Go(fmt.Sprintf("thanks:%d", id), "Writing a thank-you", func(ctx context.Context) error { return e.WriteThanks(ctx, id) })
		return nil, nil
	})
	h("PUT /api/talks/{id}/thanks", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ Subject, Body string }
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SaveThanks(idOf(r), in.Subject, in.Body)
	})
	h("PUT /api/talks/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		t, err := st.Talk(idOf(r))
		if err != nil {
			return nil, err
		}
		var in struct {
			Title, Kind, Link, Notes *string
			At                       *int64
			Minutes                  *int
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Title != nil {
			t.Title = strings.TrimSpace(*in.Title)
		}
		if in.Kind != nil {
			t.Kind = *in.Kind
		}
		if in.Link != nil {
			t.Link = linkOrPlace(*in.Link)
		}
		if in.Notes != nil {
			t.Notes = *in.Notes
		}
		if in.At != nil && *in.At > 0 {
			t.At = *in.At
		}
		if in.Minutes != nil && *in.Minutes > 0 {
			t.Minutes = *in.Minutes
		}
		if err := st.SaveTalk(t); err != nil {
			return nil, err
		}
		e.GoogleSoon()
		return nil, nil
	})
	h("DELETE /api/talks/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := st.DeleteTalk(idOf(r)); err != nil {
			return nil, err
		}
		e.GoogleSoon()
		return nil, nil
	})
	h("POST /api/talks/{id}/prep", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		e.Go(fmt.Sprintf("prep:%d", id), "Preparing you for a conversation", func(ctx context.Context) error { return e.PrepTalk(ctx, id) })
		return nil, nil
	})
	h("GET /api/talks/{id}/invite.ics", func(w http.ResponseWriter, r *http.Request) (any, error) {
		name, data, err := e.ICS(idOf(r))
		return sendFile(w, name, data, err)
	})

	// ---- progress ------------------------------------------------------------------
	h("GET /api/progress", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Progress(), nil })

	// ---- career path ---------------------------------------------------------------
	h("GET /api/career", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Career(), nil })
	h("POST /api/career/look", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, e.LookAtCareer() })
	h("POST /api/career/done", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID   string `json:"id"`
			Done bool   `json:"done"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.MarkCareerGap(in.ID, in.Done)
	})
	h("POST /api/career/search", func(w http.ResponseWriter, r *http.Request) (any, error) {
		in := struct {
			Route *int   `json:"route"`
			Title string `json:"title"`
		}{}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		route := -1
		if in.Route != nil {
			route = *in.Route
		}
		added, err := e.SearchCareerTitles(route, in.Title)
		return map[string]any{"added": added}, err
	})
	// ---- insights: Progress in depth -------------------------------------------------
	h("GET /api/insights", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Insights(qInt(r, "days", 30)), nil })
	h("POST /api/insights/read", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, e.LookAtResults() })
	h("PUT /api/insights/guidance", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			On bool `json:"on"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetGuidance(in.On)
	})

	// ---- leads ---------------------------------------------------------------------
	// Job Hunt writes the notes; the person sends them. Nothing here sends anything.
	h("GET /api/leads", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return e.Leads(r.URL.Query().Get("show"), min(max(qInt(r, "size", 60), 1), 1000)), nil
	})
	h("POST /api/leads", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Text, URL, Company string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		id, err := e.AddOwnLead(in.Text, in.URL, in.Company)
		return map[string]int64{"id": id}, err
	})
	h("POST /api/leads/find", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, e.LookForNews() })
	h("PUT /api/leads/auto", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			On bool `json:"on"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetLeadsAuto(in.On)
	})
	h("GET /api/leads/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.Lead(idOf(r)) })
	h("PUT /api/leads/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Which, Subject, Body string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SaveLeadNote(idOf(r), in.Which, in.Subject, in.Body)
	})
	h("POST /api/leads/{id}/{action}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		var in struct {
			On    *bool  `json:"on"`
			Who   int    `json:"who"`
			Which string `json:"which"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		on := in.On == nil || *in.On
		switch r.PathValue("action") {
		case "dismiss":
			return nil, e.SetLeadState(id, "dismissed")
		case "restore":
			return nil, e.SetLeadState(id, "open")
		case "sent", "followed", "replied":
			return nil, e.LeadStep(id, r.PathValue("action"), on)
		case "again":
			return nil, e.ReadLeadAgain(id)
		case "write":
			// Written only because the person pressed the button: one request.
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
			defer cancel()
			return e.WriteLeadNote(ctx, id, in.Which)
		case "email":
			// Looked for only because the person pressed the button: one request.
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
			defer cancel()
			return e.FindLeadEmail(ctx, id)
		case "role":
			rid, err := e.LeadToRole(id)
			return map[string]int64{"id": rid}, err
		case "employer":
			cid, err := e.LeadToEmployer(id)
			return map[string]int64{"id": cid}, err
		case "person":
			pid, err := e.LeadToPerson(id, in.Who)
			return map[string]int64{"id": pid}, err
		}
		return nil, bad("unknown action")
	})
	h("GET /api/activity", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return st.ActivityList(store.ActivityFilter{Limit: min(max(qInt(r, "limit", 40), 1), 200)})
	})

	// ---- you -----------------------------------------------------------------------
	h("GET /api/you", func(w http.ResponseWriter, r *http.Request) (any, error) {
		cvs, _ := st.CVs()
		for i := range cvs {
			cvs[i].Text = ""
			cvs[i].Model = nil
		}
		earlier, _ := st.CVsAside()
		if earlier == nil {
			earlier = []store.CV{}
		}
		for i := range earlier {
			earlier[i].Text = ""
			earlier[i].Model = nil
		}
		facts, _ := st.Facts()
		answers, _ := st.Answers()
		qs, _ := st.OpenQuestions()
		return map[string]any{"profile": st.Profile(), "cvs": cvs, "earlier": earlier, "facts": facts, "answers": answers, "questions": qs, "area": engine.Area(st.Profile()), "signature_picture": e.SignaturePicture() != nil}, nil
	})
	// Answers the person gave that could go on a CV: shown, then put on only on their press.
	h("GET /api/cvideas", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.CVIdeas(), nil })
	h("POST /api/cvideas/{id}/use", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			After string `json:"after"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if err := e.UseCVIdea(idOf(r), in.After); err != nil {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("POST /api/cvideas/{id}/undo", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.UndoCVIdea(idOf(r)); err != nil {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("POST /api/cvideas/{id}/no", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.NoCVIdea(idOf(r))
	})
	// What holds the person's fit back, and Claude's look at it.
	h("GET /api/fitgaps", func(w http.ResponseWriter, r *http.Request) (any, error) { return e.FitGaps(), nil })
	h("POST /api/fitgaps/look", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.Busy("fitgaps") {
			return nil, bad("Claude is already looking.")
		}
		if err := e.LookFitGaps(); err != nil {
			return nil, bad(err.Error() + ".")
		}
		return map[string]bool{"started": true}, nil
	})
	h("POST /api/facts", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Text string `json:"text"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.Text) == "" {
			return nil, bad("Type the fact first.")
		}
		_, err := st.AddFact(strings.TrimSpace(in.Text), "you")
		return nil, err
	})
	h("DELETE /api/facts/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, st.DeleteFact(idOf(r)) })
	h("POST /api/answers", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Question, Answer string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.Question) == "" {
			return nil, bad("Type the question first.")
		}
		return nil, st.SaveAnswer(strings.TrimSpace(in.Question), strings.TrimSpace(in.Answer))
	})
	h("DELETE /api/answers/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, st.DeleteAnswer(idOf(r)) })
	h("GET /api/arriving", func(w http.ResponseWriter, r *http.Request) (any, error) {
		doc, ok := e.Arriving()
		p := st.Profile()
		moving, days := p.Relocating(e.Now())
		out := map[string]any{"has": ok, "building": e.Busy("arriving"), "moving": moving, "days": days, "profile": p}
		if ok {
			out["doc"] = doc
			if base, err := e.CVModel(doc.CVID); err == nil {
				for i := range doc.Changes {
					if doc.Changes[i].Before == "" {
						doc.Changes[i].Before, _ = cv.Get(base, doc.Changes[i].ID)
					}
				}
			}
		}
		return out, nil
	})
	h("POST /api/arriving", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		e.Go("arriving", "Preparing your arrival pack", func(ctx context.Context) error { return e.BuildArriving(ctx) })
		return nil, nil
	})
	h("POST /api/arriving/change", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Index int  `json:"index"`
			Off   bool `json:"off"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetArrivingChange(in.Index, in.Off)
	})
	h("POST /api/arriving/apply", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id, err := e.ApplyArriving()
		return map[string]int64{"id": id}, err
	})

	// A CV said again, job by job. The person sees every part as it is and as
	// it would be; a new form of the CV is made only on their press, and the
	// earlier form is kept.
	h("GET /api/cvs/{id}/reshape", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		c, err := st.CV(id)
		if err != nil {
			return nil, err
		}
		doc, ok := e.Reshape(id)
		out := map[string]any{"cv": map[string]any{"id": c.ID, "name": c.Name, "aside": c.Aside}, "has": ok, "building": e.Reshaping(id),
			"waiting": len(e.WaitingOn(id)), "redoing": e.Busy("cvredo"), "years": engine.ReshapeYears}
		if ok {
			out["doc"] = doc
			// The whole CV as it would read with what is switched on now.
			if c.Aside == 0 {
				if m, _, err := e.ReshapeLook(id); err == nil {
					out["text"] = cv.Text(m)
				}
			}
			if doc.Made != 0 {
				if made, err := st.CV(doc.Made); err == nil && made.Aside == 0 {
					out["made"] = made.ID
				}
			}
		}
		return out, nil
	})
	h("POST /api/cvs/{id}/reshape", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.LLM().Engine == "" {
			return nil, llm.ErrNotConnected
		}
		if err := e.StartReshape(idOf(r)); err != nil {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return nil, nil
	})
	h("POST /api/cvs/{id}/reshape/part", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Index int  `json:"index"`
			Off   bool `json:"off"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		return nil, e.SetReshapePart(idOf(r), in.Index, in.Off)
	})
	h("POST /api/cvs/{id}/reshape/apply", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id, redoing, err := e.ApplyReshape(idOf(r))
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, bad(capitalise(err.Error()) + ".")
		}
		return map[string]any{"id": id, "redoing": redoing}, err
	})
	h("POST /api/cvs/{id}/again", func(w http.ResponseWriter, r *http.Request) (any, error) {
		redoing, err := e.UseCVAgain(idOf(r))
		return map[string]any{"redoing": redoing}, err
	})

	// ---- connections ---------------------------------------------------------------
	s.connectorRoutes(h)
	h("GET /api/connections", func(w http.ResponseWriter, r *http.Request) (any, error) {
		mail := e.MailSet()
		hasPass := mail.Pass != ""
		mail.Pass = ""
		cliPath, _ := llm.FindCLI()
		s.mu.Lock()
		pending := s.pending.Code()
		s.mu.Unlock()
		byTask, _ := st.UsageByTask(e.Now().Add(-7 * 24 * time.Hour).Unix())
		startOn, startCan := false, false
		if s.Startup != nil {
			startOn, startCan = s.Startup()
		}
		return map[string]any{"startup": map[string]bool{"on": startOn, "can": startCan}, "claude": e.Claude(), "cli_found": cliPath, "models": llm.Models, "other_ai": e.OtherAIState(), "other_services": llm.OtherServices, "phone": e.Phone(), "mail": mail, "mail_has_pass": hasPass,
			"ext": map[string]any{"id": s.ext().ID, "paired_at": s.ext().PairedAt, "code": s.ext().Code()}, "ext_pending": pending, "ext_dir": extDir(), "usage": byTask,
			"desk": e.Desk(), "schedule": e.Schedule(), "suggest": e.SuggestTimes(), "can_notify": e.Notify != nil, "more": e.MoreSources(), "vpn": e.VPN(), "recruiter_scan": e.RecruiterScan(), "pc": s.pc(), "claude_app": s.claudeApp()}, nil
	})
	// More job sources: the searches that take a key (Adzuna, Jooble, Google
	// for Jobs) and job-alert e-mails. A key goes in and never comes out: what
	// is sent back says only whether one is saved. These calls are for the
	// person's own hands and are not on the assistant's list.
	h("GET /api/sources", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]any{"sources": e.Sources()}, nil
	})
	h("PUT /api/sources/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in engine.SourceKeyInput
		if err := read(r, &in); err != nil {
			return nil, err
		}
		// A new key is tried before it is kept.
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		warning, err := e.SetSource(ctx, r.PathValue("id"), in)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
			return nil, bad(sentence(err.Error()))
		}
		if warning != "" {
			return map[string]any{"warning": sentence(warning)}, nil
		}
		return nil, nil
	})
	// A VPN for the sources that turn away the person's country: one
	// WireGuard file (from Proton VPN or another), and the sources that go
	// through it. The file holds a private key: it goes in and never comes
	// out; the pages are told the server's name. Not on the assistant's list.
	h("PUT /api/vpn", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			File string `json:"file"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.File) == "" {
			return nil, bad("Choose the WireGuard file you downloaded from your VPN account.")
		}
		name, err := e.SetVPN(in.File)
		if err != nil {
			return nil, bad(sentence(err.Error()))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		if err := e.CheckVPN(ctx); err != nil {
			return map[string]any{"server": name, "message": "Saved, but " + sentence(err.Error())}, nil
		}
		return map[string]any{"server": name, "message": "Connected to " + name + ". The sources ticked below go through it."}, nil
	})
	h("POST /api/vpn/check", func(w http.ResponseWriter, r *http.Request) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		if err := e.CheckVPN(ctx); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return map[string]any{"message": "The VPN server answered."}, nil
	})
	// One small search on each source that goes through the VPN, at once.
	h("POST /api/vpn/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := e.CheckVPN(ctx); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return map[string]any{"results": e.TestThrough(ctx)}, nil
	})
	h("DELETE /api/vpn", func(w http.ResponseWriter, r *http.Request) (any, error) {
		_, err := e.SetVPN("")
		return nil, err
	})
	h("PUT /api/vpn/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			On bool `json:"on"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if err := e.SetThrough(r.PathValue("id"), in.On); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return nil, nil
	})
	// Every posting one kind of source gave in the last search that asked it,
	// with what was decided about each.
	h("GET /api/sources/{id}/postings", func(w http.ResponseWriter, r *http.Request) (any, error) {
		size, _ := strconv.Atoi(r.URL.Query().Get("size"))
		return e.PostingsFromPlace(r.PathValue("id"), r.URL.Query().Get("place"), r.URL.Query().Get("show"), min(max(size, 60), 1000))
	})
	h("DELETE /api/sources/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.ForgetSource(r.PathValue("id"))
	})
	h("POST /api/sources/{id}/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute) // Apify runs a scraper
		defer cancel()
		n, err := e.TestSource(ctx, r.PathValue("id"))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
			return nil, bad(sentence(err.Error()))
		}
		word := "postings"
		if n == 1 {
			word = "posting"
		}
		if n == 0 {
			return map[string]any{"found": 0, "message": "It answered, but found no postings for your first title in the past week. If that seems wrong, Copy debug details (Settings, This computer, If something goes wrong) shows what came back."}, nil
		}
		return map[string]any{"found": n, "message": fmt.Sprintf("Working: %d %s", n, word)}, nil
	})
	h("PUT /api/llm", func(w http.ResponseWriter, r *http.Request) (any, error) {
		cur := e.LLM()
		// Read onto what is saved, so a page that sends only some fields
		// (setup sends the engine and key) leaves the rest as it was.
		in := cur
		in.Key, in.Model = "", ""
		if err := read(r, &in); err != nil {
			return nil, err
		}
		in.CLI = cur.CLI // it names a program to run: Job Hunt finds it, a page can't say it
		if in.DailyCalls < 0 {
			in.DailyCalls = -1
		}
		if err := engine.CheckModels(in); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		switch in.Engine {
		case "", "claude-code", "api", "demo":
		default:
			return nil, bad("unknown way of reaching Claude")
		}
		if in.Key == "" {
			in.Key = cur.Key
		}
		if in.Engine == "api" && in.Key == "" {
			return nil, bad("Paste your API key.")
		}
		if in.Engine == "claude-code" {
			if _, err := os.Stat(in.CLI); in.CLI == "" || err != nil {
				in.CLI, _ = llm.FindCLI()
			}
			if in.CLI == "" {
				return nil, bad("Claude Code isn't installed on this computer. Install it from claude.com/claude-code and sign in, or use an API key.")
			}
		}
		if in.Model == "" {
			in.Model = cur.Model
		}
		return nil, e.SetLLM(in)
	})
	h("POST /api/llm/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		msg, err := e.TestClaude(ctx)
		return map[string]string{"message": msg}, err
	})
	// Another AI, in Claude's place for the searching or for everything. Its
	// key goes in and never comes out. A new address, model or key is tried
	// before it is kept. These calls are not on the assistant's list, nor the
	// phone's.
	h("PUT /api/otherai", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in engine.OtherAIInput
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		msg, err := e.SetOtherAI(ctx, in)
		if err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return map[string]string{"message": msg}, nil
	})
	h("DELETE /api/otherai", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.ForgetOtherAI()
	})
	h("POST /api/otherai/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		msg, err := e.TestOtherAI(ctx)
		if err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return map[string]string{"message": msg}, nil
	})
	h("PUT /api/phone", func(w http.ResponseWriter, r *http.Request) (any, error) {
		set := e.Phone()
		if err := read(r, &set); err != nil {
			return nil, err
		}
		if set.Server != "" && safeLink(set.Server) == "" {
			return nil, bad("The server should be a web address, like https://ntfy.sh")
		}
		return nil, e.SetPhone(set)
	})
	h("POST /api/phone/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.Push(r.Context(), "Job Hunt can reach your phone", "New roles that fit will show up here while they are still fresh.", "")
	})
	h("PUT /api/mailset", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in engine.MailSet
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		return nil, e.SetMail(ctx, in)
	})
	h("POST /api/ext/pair", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Code string `json:"code"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		s.mu.Lock()
		x := s.pending
		if x.KeyHash != "" && in.Code != x.Code() {
			// Another one asked after this page was drawn: its code was never looked at.
			s.mu.Unlock()
			return nil, bad("Another side panel asked meanwhile. Compare the code shown now with the one in your browser.")
		}
		s.pending = ExtSet{}
		s.mu.Unlock()
		if x.KeyHash == "" {
			return nil, bad("No extension is asking to connect. Open the Job Hunt side panel in your browser first.")
		}
		x.PairedAt = e.Now().Unix()
		st.Set("ext", x)
		st.Changed("connections", "state")
		return nil, nil
	})
	h("POST /api/ext/unpair", func(w http.ResponseWriter, r *http.Request) (any, error) {
		st.Set("ext", ExtSet{})
		st.Changed("connections", "state")
		return nil, nil
	})

	// ---- the app -------------------------------------------------------------------
	h("GET /api/app", func(w http.ResponseWriter, r *http.Request) (any, error) {
		changes, _ := st.Changes(20)
		calls, _ := st.LastCalls(12)
		acts, _ := st.ActivityList(store.ActivityFilter{Kinds: []string{"problem"}, Limit: 10})
		return map[string]any{"version": Version, "update": e.NewerVersion(), "dir": e.Dir, "changes": changes, "calls": calls, "problems": acts,
			"week": st.UsageSince(e.Now().Add(-7 * 24 * time.Hour).Unix()), "today": st.UsageSince(e.Now().Add(-24 * time.Hour).Unix())}, nil
	})
	s.debugRoutes(mux, h)
	s.outboxRoutes(mux, h)
	// Letting work the person stopped start by itself again.
	h("POST /api/jobs/resume", func(w http.ResponseWriter, r *http.Request) (any, error) {
		e.Resume("")
		return nil, nil
	})
	// Stopping what Job Hunt is doing: one job by name, or everything.
	h("POST /api/jobs/stop", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Name string `json:"name"`
		}
		read(r, &in)
		return map[string]any{"stopped": e.StopJob(in.Name)}, nil
	})
	// This computer: notifications, staying awake, and when searches run.
	h("GET /api/desk", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]any{"desk": e.Desk(), "schedule": e.Schedule(), "can_notify": e.Notify != nil}, nil
	})
	h("PUT /api/desk", func(w http.ResponseWriter, r *http.Request) (any, error) {
		set := e.Desk()
		if err := read(r, &set); err != nil {
			return nil, err
		}
		return nil, e.SetDesk(set)
	})
	h("PUT /api/startup", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ On bool }
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if s.SetStartup == nil {
			return nil, bad("Starting with the computer is set up on Windows only.")
		}
		if err := s.SetStartup(in.On); err != nil {
			return nil, bad(err.Error())
		}
		return nil, nil
	})
	h("POST /api/desk/test", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if e.Notify == nil {
			return nil, bad("Notifications aren't available on this computer.")
		}
		if err := e.Notify("Job Hunt can reach you here", "Fresh roles that fit, and replies, show up like this.", e.BaseURL+"#/today"); err != nil {
			return nil, bad(err.Error())
		}
		return nil, nil
	})
	h("PUT /api/schedule", func(w http.ResponseWriter, r *http.Request) (any, error) {
		sc := e.Schedule()
		if err := read(r, &sc); err != nil {
			return nil, err
		}
		if err := e.SetSchedule(sc); err != nil {
			return nil, bad(err.Error())
		}
		return e.Schedule(), nil
	})
	// Employee ratings, old roles set aside, and budget mode.
	h("GET /api/searchset", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]any{"set": e.SearchSet(), "budget": e.Budget(), "rated": len(e.Ratings())}, nil
	})
	h("PUT /api/searchset", func(w http.ResponseWriter, r *http.Request) (any, error) {
		set := e.SearchSet()
		if err := read(r, &set); err != nil {
			return nil, err
		}
		if err := e.SetSearchSet(set); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return e.SearchSet(), nil
	})
	h("POST /api/budget/run", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.RunBudgetNow(); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		return nil, nil
	})
	h("POST /api/budget/cancel", func(w http.ResponseWriter, r *http.Request) (any, error) {
		n, err := e.CancelBudget()
		return map[string]int{"set_aside": n}, err
	})
	h("GET /api/changes", func(w http.ResponseWriter, r *http.Request) (any, error) { return jobhunt.History(), nil })
	// Every role as a spreadsheet file.
	mux.HandleFunc("GET /api/roles.csv", func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := e.WriteRolesCSV(&buf); err != nil {
			http.Error(w, "couldn't read the roles", 500)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="JobHunt-roles.csv"`)
		w.Write(buf.Bytes())
	})
	// Updates: look now, install now, and whether they install by themselves.
	h("POST /api/update/check", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.LookForUpdate(r.Context()); err != nil {
			return nil, bad("Couldn't look for a newer version just now. Job Hunt tries again by itself.")
		}
		return map[string]any{"update": e.NewerVersion()}, nil
	})
	h("POST /api/update/install", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.InstallUpdate(); err != nil {
			return nil, bad(err.Error())
		}
		return map[string]any{"waiting": e.UpdateWaiting() != ""}, nil
	})
	h("PUT /api/update", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Auto bool `json:"auto"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		e.SetAutoUpdate(in.Auto)
		return nil, nil
	})
	h("POST /api/update/seen", func(w http.ResponseWriter, r *http.Request) (any, error) { e.SawWhatsNew(); return nil, nil })
	h("POST /api/quit", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if s.Quit == nil {
			return nil, bad("Close the window to stop.")
		}
		go func() { time.Sleep(300 * time.Millisecond); s.Quit() }()
		return nil, nil
	})
	// What the old Job Hunt left on this computer, and bringing it over. The
	// body of the POST is nothing (the old app's own folder), {"path": …} (a
	// folder or file here) or a backup file itself.
	h("GET /api/import/old", func(w http.ResponseWriter, r *http.Request) (any, error) {
		look, err := e.LookAtOld("")
		out := map[string]any{"old": look}
		if err != nil {
			out["problem"] = err.Error()
		}
		return out, nil
	})
	h("POST /api/import/old", func(w http.ResponseWriter, r *http.Request) (any, error) {
		from, shown := "", ""
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			var in struct {
				Path string `json:"path"`
			}
			if err := read(r, &in); err != nil {
				return nil, err
			}
			from = strings.TrimSpace(strings.Trim(strings.TrimSpace(in.Path), `"`))
		} else {
			dir := filepath.Join(e.Dir, "tmp")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return nil, err
			}
			f, err := os.CreateTemp(dir, "upload-*")
			if err != nil {
				return nil, err
			}
			defer os.Remove(f.Name())
			n, err := io.Copy(f, io.LimitReader(r.Body, 2<<30))
			f.Close()
			if err != nil || n == 0 {
				return nil, bad("That file is empty.")
			}
			from = f.Name()
			shown = path.Base(strings.ReplaceAll(r.URL.Query().Get("name"), `\`, "/"))
			if shown == "" || shown == "." || shown == "/" {
				shown = "the backup you chose"
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		res, err := e.ImportOld(ctx, from, shown)
		if errors.Is(err, old.ErrNotOld) {
			return nil, bad(strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + ".")
		}
		if err != nil {
			return nil, err
		}
		return res, nil
	})
	h("POST /api/backup", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p, err := e.Backup()
		return map[string]string{"path": p}, err
	})

	// ---- the browser extension -----------------------------------------------------
	s.extRoutes(h)
	s.doorRoutes(h)

	// ---- the pages -------------------------------------------------------------------
	files := http.FileServerFS(s.Web)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	})
	s.assistRoutes(h, mux)
	s.moreRoutes(mux, h)
	// A second start of the program, or a click on a notification, asks the
	// copy that is running to show its window.
	h("POST /api/window", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Page string `json:"page"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if s.Show == nil {
			return nil, &apiError{404, "This copy has no window of its own."}
		}
		if in.Page != "" && !windowPage.MatchString(in.Page) {
			in.Page = ""
		}
		s.Show(in.Page)
		return nil, nil
	})
	s.deskRoutes(h)
	s.reachRoutes(h)
	s.googleRoutes(h)
	s.mux = mux
	s.inner = s.guard(mux)
	return s.inner
}

func sortCompanies(list []store.Company, key string) {
	desc := strings.HasPrefix(key, "-")
	key = strings.TrimPrefix(key, "-")
	less := func(a, b store.Company) bool {
		switch key {
		case "name":
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		case "fit":
			return a.BestFit > b.BestFit
		case "people":
			return a.KnowYou*100+a.People > b.KnowYou*100+b.People
		case "newest":
			return a.NewestRole > b.NewestRole
		}
		if a.OpenRoles != b.OpenRoles {
			return a.OpenRoles > b.OpenRoles
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	}
	// Thousands of employers can be on the list: every one a posting named.
	sort.SliceStable(list, func(i, j int) bool {
		if desc {
			return less(list[j], list[i])
		}
		return less(list[i], list[j])
	})
}

// safeLink keeps only ordinary web addresses.
func safeLink(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return s
}

// linkOrPlace is where a conversation is: a web address, or a place in plain
// words ("307 Maple Street, second floor"). Any other kind of address is neither.
func linkOrPlace(s string) string {
	if u := safeLink(s); u != "" {
		return u
	}
	s = strings.Join(strings.Fields(s), " ")
	if strings.Contains(s, "://") || notPlaceRe.MatchString(s) {
		return ""
	}
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200])
	}
	return s
}

var notPlaceRe = regexp.MustCompile(`(?i)^(?:javascript|data|vbscript|file|blob):`)

// clipAsk keeps what the person asked for to a few sentences.
func clipAsk(s string) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), 600)])
}

func clipRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), n)])
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func sendFile(w http.ResponseWriter, name string, data []byte, err error) (any, error) {
	return sendFileAs(w, "attachment", name, data, err)
}

// viewPDF sends a PDF to be shown in the page (?view=1, the preview on the
// role page) or downloaded.
func viewPDF(w http.ResponseWriter, r *http.Request, name string, data []byte, err error) (any, error) {
	if r.URL.Query().Get("view") == "1" {
		return sendFileAs(w, "inline", name, data, err)
	}
	return sendFile(w, name, data, err)
}

func sendFileAs(w http.ResponseWriter, disp, name string, data []byte, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	ctype := mime.TypeByExtension(path.Ext(name))
	switch path.Ext(name) {
	case ".docx":
		ctype = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".pdf":
		ctype = "application/pdf"
	case ".ics":
		ctype = "text/calendar; charset=utf-8"
	}
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disp, map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
	return noBody{}, nil
}

// State is what the frame around every page needs.
type State struct {
	SetupDone  bool               `json:"setup_done"`
	Name       string             `json:"name"`
	City       string             `json:"city"`
	Moving     bool               `json:"moving"`
	Days       int                `json:"days"`
	Counts     map[string]int     `json:"counts"`
	Claude     engine.ClaudeState `json:"claude"`
	Status     engine.Status      `json:"status"`
	ExtPending bool               `json:"ext_pending"`
	DoorAsk    string             `json:"door_ask,omitempty"` // the number a browser that asks to be let in shows
	Version    string             `json:"version"`
	Update     *engine.Update     `json:"update,omitempty"`
	CanInstall bool               `json:"can_install"`
	AutoUpdate bool               `json:"auto_update"`
	Checked    int64              `json:"update_checked"`
	WhatsNew   *whatsNew          `json:"whats_new,omitempty"`
	Theme      string             `json:"theme"`    // light, dark, or system (match Windows)
	Look       engine.Look        `json:"look"`     // the menu's colour, row height, boxes or not
	Notices    int                `json:"notices"`  // unread, for the bell
	MailCan    map[string]bool    `json:"mail_can"` // which of the inbox's own switches are on
	// A newer copy another computer left in the copies folder, to carry on from.
	Other *engine.Handover `json:"other_computer,omitempty"`
}

func (s *Server) state() State {
	st, e := s.S, s.E
	p := st.Profile()
	now := e.Now()
	moving, days := p.Relocating(now)
	counts, _ := st.RoleCounts()
	s.mu.Lock()
	pending := s.pending.KeyHash != ""
	s.mu.Unlock()
	qs, _ := st.OpenQuestions()
	due, _ := st.NotesDue(now.Unix())
	return State{
		SetupDone: p.SetupDone, Name: p.Name, City: p.City, Moving: moving, Days: days, Claude: e.Claude(), Status: e.Status(), ExtPending: pending, DoorAsk: s.doorCode(), Version: Version, Update: e.NewerVersion(), CanInstall: e.CanInstall(), AutoUpdate: e.AutoUpdate(), Checked: e.UpdateChecked(), WhatsNew: s.whatsNew(), Theme: e.Theme(), Notices: e.UnreadNotices(), Other: e.OtherComputer(),
		MailCan: mailCan(e.MailSet()), Look: e.Look(),
		Counts: map[string]int{
			"ready":     st.ReadyNow(now.Unix()),
			"fresh":     st.Count(`SELECT COUNT(*) FROM roles WHERE closed = '' AND stage IN ('found','ready') AND fit >= 0 AND CASE WHEN posted_at > 0 THEN posted_at ELSE first_seen_at END > ?`, now.Add(-freshFor).Unix()),
			"roles":     counts["found"] + counts["ready"] + counts["applied"] + counts["reply"] + counts["interview"] + counts["offer"],
			"people":    st.Count(`SELECT COUNT(*) FROM notes WHERE state = 'draft'`) + len(due),
			"mail":      st.Count(`SELECT COUNT(*) FROM mails WHERE state = 'new'`),
			"talks":     st.CountTalks(now.Add(-time.Hour).Unix(), now.AddDate(0, 0, 7).Unix()),
			"questions": len(qs),
		},
	}
}

// mailCan says which of the inbox's own switches are on, so a page shows
// only the buttons that work.
func mailCan(set engine.MailSet) map[string]bool {
	return map[string]bool{"drafts": set.On && set.Drafts, "send": set.On && set.Send, "recruiters": set.On && set.Recruiters}
}

// events streams the names of things that changed, so open pages refresh
// themselves.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ch, stop := s.S.Subscribe()
	defer stop()
	fmt.Fprint(w, "retry: 2000\n\n")
	fl.Flush()
	pending := map[string]bool{}
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case t := <-ch:
			pending[t] = true
		case <-beat.C:
			fmt.Fprint(w, ": still here\n\n")
			fl.Flush()
		case <-tick.C:
			if len(pending) == 0 {
				continue
			}
			topics := make([]string, 0, len(pending))
			for t := range pending {
				topics = append(topics, t)
			}
			pending = map[string]bool{}
			b, _ := json.Marshal(topics)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
	}
}

// roleDetail gathers everything the role page shows.
func (s *Server) roleDetail(id int64) (any, error) {
	st, e := s.S, s.E
	r, err := st.Role(id)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"role": r, "preparing": e.Preparing(id) || e.Busy(fmt.Sprintf("prepare:%d", id)), "reading_now": e.Busy(fmt.Sprintf("read:%d", id))}
	var reading brain.Reading
	if json.Unmarshal(r.Reading, &reading) == nil {
		out["reading"] = reading
	}
	if base, sent, doc, err := e.RoleCV(id); err == nil {
		for i := range doc.Changes {
			if doc.Changes[i].Before == "" {
				doc.Changes[i].Before, _ = cv.Get(base, doc.Changes[i].ID)
			}
		}
		out["cv"] = map[string]any{"doc": doc, "sent": sent}
	}
	var letter engine.LetterDoc
	if ok, _ := st.Doc(id, "letter", &letter); ok {
		out["letter"] = letter.Text
		style := letter.Style
		if !store.KnownLetterStyle(style) {
			style = store.LetterStyles[0]
		}
		out["letter_style"] = style
		if letter.Prev != nil {
			out["letter_prev"] = map[string]string{"ask": letter.Prev.Ask, "style": letter.Prev.Style}
		}
		// A PDF made here shows Western European letters only.
		out["pdf_gap"] = e.PDFGap(id)
	}
	// The usual style leads the choice.
	styles := []string{store.DefaultLetterStyle}
	for _, x := range store.LetterStyles {
		if x != store.DefaultLetterStyle {
			styles = append(styles, x)
		}
	}
	out["letter_styles"] = styles
	// The one follow-up to a quiet application.
	var chase engine.ChaseDoc
	if ok, _ := st.Doc(id, "chase", &chase); ok {
		out["chase"] = chase
	}
	out["chase_due"] = r.Closed == "" && r.Stage == "applied" && e.ChaseDue(r)
	out["now"] = e.Now().Unix()
	if f, err := e.OldCVFile(id); err == nil {
		out["old_cv"] = f.Name
	}
	// Every posting that was read: which of its words the CV already has,
	// before anything is prepared. A prepared one replaces this below.
	if kw, name := e.PostingWords(reading); len(kw) > 0 {
		out["keywords"], out["keywords_cv"] = kw, name
	}
	// Around a prepared application: the check, the words, the readability,
	// the kit, the employer's own site, an offer, the answer to a no.
	if _, sent, doc, err := e.RoleCV(id); err == nil {
		text := e.SentText(id) // the person's own file, when they chose one
		out["keywords"] = engine.Keywords(reading.Keywords, text)
		out["readable"] = engine.Readable(sent)
		out["kit"] = engine.MakeKit(st.Profile(), sent)
		out["earlier"] = e.EarlierDiff(id, doc, sent)
		var check engine.CheckDoc
		if ok, _ := st.Doc(id, "check", &check); ok {
			out["check"] = check
			out["check_stale"] = check.Of != engine.TextHash(text)
		}
		var words engine.WordsDoc
		if ok, _ := st.Doc(id, "words", &words); ok && words.Of == engine.TextHash(text) {
			out["words"] = words
		}
	}
	out["own_cv"] = e.OwnInfo(id, "cv")
	out["own_letter"] = e.OwnInfo(id, "letter")
	out["signature_picture"] = e.SignaturePicture() != nil
	if c, err := st.Company(r.CompanyID); err == nil && engine.NeedsOwnSite(r, c.Site) {
		var site engine.OwnSite
		if ok, _ := st.Doc(id, "ownsite", &site); ok {
			out["own_site"] = site
		} else if u := e.OwnSiteFromSearches(r); u != "" {
			out["own_site"] = engine.OwnSite{URL: u, From: "search"}
		} else {
			out["own_site"] = engine.OwnSite{}
		}
	}
	var offer engine.OfferDoc
	if ok, _ := st.Doc(id, "offer", &offer); ok {
		out["offer"] = offer
	}
	var noreply engine.NoReply
	if ok, _ := st.Doc(id, "noreply", &noreply); ok {
		out["noreply"] = noreply
	}
	out["pay_floor"] = st.Profile().PayFloor
	out["can_web"] = e.LLM().Engine == "api" || e.LLM().Engine == "claude-code"
	var cs engine.CaseDoc
	if ok, _ := st.Doc(id, "case", &cs); ok {
		out["case"] = cs
	}
	var mine engine.RoleNotes
	if ok, _ := st.Doc(id, "mynotes", &mine); ok {
		out["my_notes"] = mine.Text
	}
	var ans engine.AnswersDoc
	if ok, _ := st.Doc(id, "answers", &ans); ok {
		out["answers"] = ans.Answers
	}
	out["activity"], _ = st.ActivityList(store.ActivityFilter{RoleID: id, Limit: 30})
	out["people"] = e.PeopleForRole(id)
	out["notes"], _ = st.NotesForRole(id)
	out["talks"], _ = st.TalksForRole(id)
	out["mail"], _, _ = st.Mails(store.MailFilter{RoleID: id, Limit: 10})
	cvs, _ := st.CVs()
	type cvRef struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	var refs []cvRef
	for _, c := range cvs {
		refs = append(refs, cvRef{c.ID, c.Name})
	}
	out["cvs"] = refs
	if c, err := st.Company(r.CompanyID); err == nil {
		out["company"] = c
	}
	return out, nil
}

// extDir is where the side panel's files were installed, next to the program.
func extDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	d := filepath.Join(filepath.Dir(exe), "extension")
	if _, err := os.Stat(filepath.Join(d, "manifest.json")); err != nil {
		return ""
	}
	return d
}

// whatsNew is what changed since the version this program was updated from, shown once.
type whatsNew struct {
	From    string            `json:"from"`
	Changes []jobhunt.Section `json:"changes"`
}

func (s *Server) whatsNew() *whatsNew {
	from := s.E.WhatsNew()
	if from == "" {
		return nil
	}
	ch := jobhunt.Changes(from, Version)
	if len(ch) == 0 {
		return nil
	}
	return &whatsNew{From: from, Changes: ch}
}
