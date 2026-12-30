package api

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

// Job Hunt's pages open only for the person's own Windows account
// (internal/door). Job Hunt's window comes in on a link that works once. Any
// other browser on this computer finds a page that says so, and can ask to be
// let in: Job Hunt's window then shows the number that browser shows, and the
// person says yes or no there.

type doorAsk struct {
	id, code string
	at       time.Time
	answer   string // "", "yes" or "no"
}

const (
	askFor   = 5 * time.Minute  // how long a browser waits at the door
	askQuiet = 15 * time.Minute // nobody asks again for this long after a no
)

// waiting is the browser at the door, nil when there is none. s.mu is held.
func (s *Server) waiting(now time.Time) *doorAsk {
	if a := s.ask; a != nil && a.answer == "" && now.Sub(a.at) < askFor {
		return a
	}
	return nil
}

func (s *Server) doorCode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a := s.waiting(s.E.Now()); a != nil {
		return a.code
	}
	return ""
}

// may says whether a request comes from the person's own account.
func (s *Server) may(r *http.Request) bool { return s.Door != nil && s.Door.May(r) }

// atTheDoor answers what can be asked without having been let in: the page
// that says how to get in, what that page looks like, and asking. It says
// whether it answered. Everything else needs the key or the cookie.
func (s *Server) atTheDoor(w http.ResponseWriter, r *http.Request) bool {
	switch p := r.URL.Path; {
	case p == "/open" && r.Method == http.MethodGet:
		w.Header().Set("Cache-Control", "no-store")
		if s.Door != nil && s.Door.Take(r.URL.Query().Get("k")) {
			s.Door.LetIn(w)
		}
		// The browser keeps the page (#/roles/5) through this.
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return true
	case p == "/" || p == "/index.html":
		if s.may(r) {
			return false
		}
		page, err := fs.ReadFile(s.Web, "door.html")
		if err != nil {
			http.Error(w, "Open Job Hunt from the Start menu.", http.StatusForbidden)
			return true
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		w.Write(page)
		return true
	case !strings.HasPrefix(p, "/api/"):
		return false // how the pages look and work, the same in every copy of Job Hunt
	case p == "/api/door" && r.Method == http.MethodPost:
		s.doorKnock(w)
		return true
	case p == "/api/door" && r.Method == http.MethodGet:
		s.doorWait(w, r)
		return true
	case p == "/api/door/window" && r.Method == http.MethodPost:
		// Bringing the person's own window forward shows nothing to whoever asked.
		var in struct {
			Page string `json:"page"`
		}
		if err := read(r, &in); err != nil || in.Page != "" && !windowPage.MatchString(in.Page) {
			in.Page = ""
		}
		if s.Show == nil {
			writeJSON(w, 404, map[string]string{"error": "Open Job Hunt from the Start menu."})
			return true
		}
		s.Show(in.Page)
		writeJSON(w, 200, map[string]bool{"ok": true})
		return true
	}
	if s.may(r) {
		return false
	}
	msg := "Open Job Hunt from the Start menu. It answers only its own window and the browsers you let in."
	if r.URL.Path == "/api/connector" {
		// The Claude app still runs the connector of an earlier version.
		msg = "Job Hunt was updated. Ask the user to quit the Claude app (right-click its icon by the clock, Quit) and open it again."
	}
	writeJSON(w, 403, map[string]any{"error": msg, "locked": true})
	return true
}

// doorKnock is a browser asking to be let in.
func (s *Server) doorKnock(w http.ResponseWriter) {
	now := s.E.Now()
	s.mu.Lock()
	if a := s.ask; a != nil && (a.answer == "no" && now.Sub(a.at) < askQuiet || a.answer == "" && now.Sub(a.at) < 10*time.Second) {
		s.mu.Unlock()
		writeJSON(w, 429, map[string]string{"error": "Job Hunt was just asked. Try again in a while, or open it from the Start menu."})
		return
	}
	var b [20]byte
	rand.Read(b[:])
	a := &doorAsk{id: hex.EncodeToString(b[:16]), code: fmt.Sprintf("%04d", binary.BigEndian.Uint32(b[16:])%10000), at: now}
	s.ask = a
	s.mu.Unlock()
	s.S.Changed("state")
	if s.Show != nil {
		s.Show("")
	}
	writeJSON(w, 200, map[string]string{"id": a.id, "code": a.code})
}

// doorWait tells the browser that asked how it went, and lets it in once.
func (s *Server) doorWait(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.mu.Lock()
	a, state := s.ask, "gone"
	if a != nil && a.id == r.URL.Query().Get("id") {
		switch {
		case a.answer != "":
			state = a.answer
		case s.waiting(s.E.Now()) != nil:
			state = "waiting"
		}
		if state == "yes" {
			s.ask = nil
		}
	}
	s.mu.Unlock()
	if state == "yes" {
		s.Door.LetIn(w)
	}
	writeJSON(w, 200, map[string]string{"state": state})
}

// doorRoutes are the person's side of it.
func (s *Server) doorRoutes(h func(string, handler)) {
	h("POST /api/door/answer", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Code string `json:"code"`
			Yes  bool   `json:"yes"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		s.mu.Lock()
		a := s.waiting(s.E.Now())
		if a == nil || a.code != in.Code {
			s.mu.Unlock()
			return nil, bad("That browser isn't waiting any more. Ask again from there.")
		}
		a.answer = "no"
		if in.Yes {
			a.answer = "yes"
		}
		s.mu.Unlock()
		s.S.Changed("state")
		return nil, nil
	})
	// Every browser that was let in is out again; the window that asks stays.
	h("POST /api/door/renew", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := s.Door.Renew(); err != nil {
			return nil, err
		}
		s.Door.LetIn(w)
		return nil, nil
	})
}
