package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"jobhunt/internal/engine"
)

// The look of the pages, the bell, the month calendar, and putting a saved
// copy back. Of these the assistant may only read the bell and the calendar
// (see assistant.go): the theme, where copies are kept, putting one back and
// restarting are the person's own buttons.
func (s *Server) moreRoutes(mux *http.ServeMux, h func(string, handler)) {
	e := s.E

	// ---- light or dark -------------------------------------------------------------
	// The page loads this before anything is drawn, so a dark page never
	// flashes white. The pages may not carry scripts of their own in the HTML.
	mux.HandleFunc("GET /theme.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		l := e.Look()
		fmt.Fprintf(w, "document.documentElement.dataset.theme = %q;\ndocument.documentElement.dataset.menu = %q;\ndocument.documentElement.dataset.rows = %q;\ndocument.documentElement.dataset.page = %q;\ndocument.documentElement.dataset.accent = %q;\n", e.Theme(), l.Menu, l.Rows, l.Page, l.Colour)
	})
	h("PUT /api/theme", func(w http.ResponseWriter, r *http.Request) (any, error) {
		// Any of the five can be sent alone; what is left out stays as it is.
		var in struct {
			Theme string `json:"theme"`
			engine.Look
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Theme == "" && in.Look == (engine.Look{}) {
			return nil, bad("Say what to change: theme, menu, rows, page or colour.")
		}
		if in.Theme != "" && in.Theme != "light" && in.Theme != "dark" && in.Theme != "system" {
			return nil, bad("Choose light, dark or match Windows.")
		}
		if err := e.SetLook(in.Look); err != nil {
			return nil, bad("That look is not one Job Hunt has: menu is light or dark, rows roomy or compact, page boxes or open, colour blue, green, plum or slate.")
		}
		if in.Theme != "" {
			if err := e.SetTheme(in.Theme); err != nil {
				return nil, err
			}
		}
		return map[string]any{"theme": e.Theme(), "look": e.Look()}, nil
	})

	// ---- the bell ------------------------------------------------------------------
	h("GET /api/notices", func(w http.ResponseWriter, r *http.Request) (any, error) {
		list, unread := e.Notices()
		return map[string]any{"notices": list, "unread": unread}, nil
	})
	h("POST /api/notices/read", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			ID int64 `json:"id"` // 0 or left out: all of them
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		e.ReadNotices(in.ID)
		return map[string]int{"unread": e.UnreadNotices()}, nil
	})

	// ---- the month calendar --------------------------------------------------------
	h("GET /api/calendar", func(w http.ResponseWriter, r *http.Request) (any, error) {
		now := e.Now()
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		from := int64(qInt(r, "from", int(first.AddDate(0, 0, -7).Unix())))
		to := int64(qInt(r, "to", int(first.AddDate(0, 1, 7).Unix())))
		if to <= from || to-from > 100*86400 {
			return nil, bad("Ask for one month at a time.")
		}
		return map[string]any{"items": e.Calendar(from, to), "today": now.Format("2006-01-02")}, nil
	})
	h("GET /api/calendar.ics", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return sendFile(w, "job-hunt.ics", e.CalendarICS(90), nil)
	})

	// ---- saved copies --------------------------------------------------------------
	backups := func() map[string]any {
		set, seal := e.BackupSet(), s.S.CopySeal()
		return map[string]any{"dir": e.BackupDir(), "default_dir": e.DefaultBackupDir(), "custom": set.Dir != "", "keep": set.Keep,
			"copies": e.Copies(), "cloud": e.CloudFolders(), "staged": e.StagedRestore(), "can_restart": s.Restart != nil,
			"computer": e.Computer(), "other": e.OtherComputer(), "password": seal.On, "password_again": seal.On && seal.Key == ""}
	}
	// ---- carrying on on another computer -------------------------------------------
	// Another computer's newer copy is put back the safe way (what is here is
	// saved first) when Job Hunt next starts; the page offers to restart.
	h("POST /api/backups/continue", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Copy     string `json:"copy"`
			Password string `json:"password"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if e.Busy("update") {
			return nil, bad("An update is being installed. Try again when Job Hunt is back.")
		}
		if _, err := e.ContinueFrom(in.Copy, in.Password); err != nil {
			return nil, bad(err.Error())
		}
		return backups(), nil
	})
	h("POST /api/backups/stay", func(w http.ResponseWriter, r *http.Request) (any, error) {
		e.StayHere()
		return backups(), nil
	})
	h("POST /api/backups/handover", func(w http.ResponseWriter, r *http.Request) (any, error) {
		done, err := e.HandOver()
		if err != nil {
			return nil, bad(err.Error())
		}
		out := backups()
		out["handed"] = done
		return out, nil
	})
	h("POST /api/backups/cloud", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Dir string `json:"dir"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if err := e.KeepCopiesIn(in.Dir); err != nil {
			return nil, bad(err.Error())
		}
		return backups(), nil
	})
	h("GET /api/backups", func(w http.ResponseWriter, r *http.Request) (any, error) { return backups(), nil })
	h("PUT /api/backups", func(w http.ResponseWriter, r *http.Request) (any, error) {
		set := e.BackupSet()
		var in struct {
			Dir  *string `json:"dir"`
			Keep *int    `json:"keep"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Dir != nil {
			set.Dir = *in.Dir
		}
		if in.Keep != nil {
			set.Keep = *in.Keep
		}
		if err := e.SetBackup(set); err != nil {
			return nil, bad(err.Error())
		}
		return backups(), nil
	})
	// The password on the copies: it goes in and never comes out.
	h("PUT /api/backups/password", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Password string `json:"password"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if err := e.SetCopyPassword(in.Password); err != nil {
			return nil, bad(err.Error())
		}
		return backups(), nil
	})
	h("POST /api/backups/restore", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Name     string `json:"name"`
			Password string `json:"password"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if e.Busy("update") {
			return nil, bad("An update is being installed. Try again when Job Hunt is back.")
		}
		if _, err := e.StageRestore(in.Name, in.Password); err != nil {
			return nil, bad(err.Error())
		}
		return backups(), nil
	})
	h("DELETE /api/backups/restore", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := e.CancelRestore(); err != nil {
			return nil, bad("Couldn't take that back: " + err.Error())
		}
		return backups(), nil
	})
	// Deletes everything, at the restart that follows. The word is typed by the person.
	h("POST /api/forget", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Word   string `json:"word"`
			Copies bool   `json:"copies"`
			Files  bool   `json:"files"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if strings.ToUpper(strings.TrimSpace(in.Word)) != "DELETE" {
			return nil, bad("Type the word DELETE to go on.")
		}
		if e.Busy("update") {
			return nil, bad("An update is being installed. Try again when Job Hunt is back.")
		}
		if s.Restart == nil {
			return nil, bad("Job Hunt can't start itself again here, so it can't delete its data either. Stop it and delete the folder " + e.Dir + ".")
		}
		if err := e.ForgetNext(r.Context(), in.Copies, in.Files); err != nil {
			return nil, bad("Nothing was deleted: " + err.Error())
		}
		if err := s.Restart(); err != nil {
			return nil, bad("Job Hunt couldn't start itself again: " + err.Error() + ". Stop it: your data is deleted when it next starts.")
		}
		return nil, nil
	})
	// Stops this program and starts it again, which is when a waiting copy is put back.
	h("POST /api/restart", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if s.Restart == nil {
			return nil, bad("Job Hunt can't start itself again here. Stop it, then start it from the Start menu.")
		}
		if err := s.Restart(); err != nil {
			return nil, bad("Job Hunt couldn't start itself again: " + err.Error() + ". Stop it, then start it from the Start menu.")
		}
		return nil, nil
	})
}
