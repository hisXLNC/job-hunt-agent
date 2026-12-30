package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"jobhunt/internal/store"
)

// Deleting everything. The data is open while Job Hunt runs, and so is the
// window's own folder, so it happens at the next start, before anything is
// opened: what to delete is written down (forget.json), Job Hunt starts
// again, deletes it and carries on as if it had just been installed. The
// uninstaller does the same with "-forget".
//
// Only what Job Hunt itself put on the computer goes. The person's own files
// beside it stay.

// ForgetPlan is what goes besides the data folder.
type ForgetPlan struct {
	Copies string   `json:"copies,omitempty"` // the folder of the saved copies, when it is outside the data folder
	Files  string   `json:"files,omitempty"`  // the folder of the CVs and letters
	Roles  []string `json:"roles,omitempty"`  // the folders in it that Job Hunt made, one a role
}

// Forgotten is what was deleted, for the notice afterwards.
type Forgotten struct {
	Copies, Files int
	Left          []string // what could not be deleted
}

func forgetFile(dir string) string { return filepath.Join(dir, "forget.json") }

// dataThings are the files and folders Job Hunt makes in its data folder.
// A name that ends in * stands for all that start so.
var dataThings = []string{"jobhunt.db*", "backups", "restore", "tmp", "files", "claude", "updates", "logos*", "browser", "webview", "debug.log*", "door.key*", "in-step.json", "window.json", "reopen-window", "forget.json"}

func isDataThing(name string) bool {
	for _, t := range dataThings {
		if start, any := strings.CutSuffix(t, "*"); name == t || any && strings.HasPrefix(name, start) {
			return true
		}
	}
	return false
}

// PlanForget works out what to delete: copies and files say whether the saved
// copies outside the data folder and the CVs and letters go too.
func (e *Engine) PlanForget(copies, files bool) ForgetPlan {
	var p ForgetPlan
	if d := e.BackupSet().Dir; copies && d != "" {
		p.Copies = d
	}
	if files {
		set := FilesSet{}
		e.S.Get("keep_files", &set)
		if p.Files = firstOf(set.Dir, e.FilesHome); p.Files != "" {
			seen := map[string]bool{}
			roles, _, _ := e.S.Roles(store.RoleFilter{Closed: []string{"*"}, Unread: true, Limit: 100000})
			for _, r := range roles {
				if n := roleFolder(r); n != "" && n == filepath.Base(n) && !seen[n] {
					seen[n] = true
					if isDir(filepath.Join(p.Files, n)) {
						p.Roles = append(p.Roles, n)
					}
				}
			}
		}
	}
	return p
}

// ForgetNext gets everything ready to be deleted when Job Hunt next starts.
// The Google permission is given back now, while there is still a way to.
func (e *Engine) ForgetNext(ctx context.Context, copies, files bool) error {
	if e.Dir == "" {
		return errors.New("no data folder")
	}
	b, err := json.Marshal(e.PlanForget(copies, files))
	if err != nil {
		return err
	}
	if e.GoogleSignedIn() {
		gctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		e.GoogleSignOut(gctx)
	}
	return os.WriteFile(forgetFile(e.Dir), b, 0o600)
}

// ApplyForget deletes what was asked for before this start. nil when nothing
// was. It runs before the data is opened.
func ApplyForget(dir string) *Forgotten {
	b, err := os.ReadFile(forgetFile(dir))
	if err != nil {
		return nil
	}
	var p ForgetPlan
	json.Unmarshal(b, &p)
	return forget(dir, p)
}

// Forget deletes everything at once, for the uninstaller: the data folder and
// the saved copies. The CVs and letters in Documents stay.
func Forget(dir string) *Forgotten {
	var p ForgetPlan
	if s, err := store.Open(filepath.Join(dir, "jobhunt.db")); err == nil {
		e := New(s, dir)
		p = e.PlanForget(true, false)
		if e.GoogleSignedIn() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			e.GoogleSignOut(ctx)
			cancel()
		}
		e.Stop()
		s.Close()
	}
	return forget(dir, p)
}

// gone deletes a file or a folder. Windows holds on to one for a moment after
// the program that used it has ended.
func gone(path string) bool {
	for i := 0; ; i++ {
		err := os.RemoveAll(path)
		if _, serr := os.Lstat(path); err == nil && errors.Is(serr, os.ErrNotExist) {
			return true
		}
		if i == 20 {
			return false
		}
		time.Sleep(forgetWait)
	}
}

var forgetWait = 250 * time.Millisecond

func forget(dir string, p ForgetPlan) *Forgotten {
	out := &Forgotten{}
	drop := func(path string) bool {
		if gone(path) {
			return true
		}
		out.Left = append(out.Left, path)
		return false
	}
	if p.Copies != "" {
		entries, _ := os.ReadDir(p.Copies)
		for _, en := range entries {
			n := en.Name()
			db := strings.TrimSuffix(strings.TrimSuffix(n, ".part"), ".tmp")
			copied := dailyCopy.MatchString(db) || beforeCopy.MatchString(db) || onCopy.MatchString(db)
			note := strings.HasSuffix(n, ".json") && onCopy.MatchString(strings.TrimSuffix(n, ".json")+".db")
			if en.IsDir() || !copied && !note && n != applyName {
				continue
			}
			if drop(filepath.Join(p.Copies, n)) && copied {
				out.Copies++
			}
		}
	}
	for _, n := range p.Roles {
		if n == "" || n == "." || n == ".." || n != filepath.Base(n) {
			continue
		}
		folder := filepath.Join(p.Files, n)
		inner, _ := os.ReadDir(folder)
		for _, f := range inner {
			if x := strings.ToLower(filepath.Ext(f.Name())); !f.IsDir() && (x == ".docx" || x == ".pdf") && drop(filepath.Join(folder, f.Name())) {
				out.Files++
			}
		}
		os.Remove(folder) // only when nothing of the person's own is left in it
	}
	// The plan itself goes last: were this to be cut short, the next start finishes it.
	entries, _ := os.ReadDir(dir)
	for _, en := range entries {
		if isDataThing(en.Name()) && en.Name() != filepath.Base(forgetFile(dir)) {
			drop(filepath.Join(dir, en.Name()))
		}
	}
	os.Remove(forgetFile(dir))
	return out
}

// Forgotten tells the person, in the new and empty Job Hunt, what was deleted.
func (e *Engine) Forgotten(f *Forgotten) {
	if f == nil {
		return
	}
	text := "Everything Job Hunt knew is deleted from this computer."
	if f.Copies > 0 {
		text += fmt.Sprintf(" So are %d saved copies.", f.Copies)
	}
	if f.Files > 0 {
		text += fmt.Sprintf(" So are %d CVs and letters.", f.Files)
	}
	if len(f.Left) > 0 {
		text = "Most of what Job Hunt knew is deleted, but not this: " + strings.Join(f.Left, ", ") + ". Another program has it open. Delete it yourself."
	}
	e.Keep("app", "Your data is deleted", text, "#/setup")
}
