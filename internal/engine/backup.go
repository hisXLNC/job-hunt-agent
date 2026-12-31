package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// BackupSet is where the daily copies of the data are kept and how many.
// An empty Dir means the "backups" folder inside the data folder.
type BackupSet struct {
	Dir  string `json:"dir"`
	Keep int    `json:"keep"`
}

// Copy is one saved copy of the data.
type Copy struct {
	Name   string `json:"name"`
	At     int64  `json:"at"`
	Size   int64  `json:"size"`
	Before bool   `json:"before"` // saved by Job Hunt just before a copy was put back, or before a clear-out
	What   string `json:"what"`   // what it was saved before, in words
	Locked bool   `json:"locked"` // it has a password
	Needs  bool   `json:"needs"`  // and has to be told it: this computer doesn't know the key
}

// StagedRestore is a saved copy waiting to be put back at the next start.
type StagedRestore struct {
	Name     string    `json:"name"`
	At       int64     `json:"at"`        // when that copy was saved
	StagedAt int64     `json:"staged_at"` // when the person chose it
	Keep     BackupSet `json:"keep"`      // where copies are kept now, carried over
}

var (
	dailyCopy  = regexp.MustCompile(`^jobhunt-\d{4}-\d{2}-\d{2}\.db$`)
	beforeCopy = regexp.MustCompile(`^jobhunt-before-(restore|clearing)-\d{8}-\d{6}\.db$`)
)

const beforeKept = 3

func validKeep(n int) bool { return n == 7 || n == 14 || n == 30 }

func (e *Engine) BackupSet() BackupSet {
	set := BackupSet{Keep: 7}
	e.S.Get("backup", &set)
	if !validKeep(set.Keep) {
		set.Keep = 7
	}
	return set
}

// DefaultBackupDir is where copies go unless the person chose another folder.
func (e *Engine) DefaultBackupDir() string { return filepath.Join(e.Dir, "backups") }

// BackupDir is the folder copies are kept in now.
func (e *Engine) BackupDir() string {
	if d := e.BackupSet().Dir; d != "" {
		return d
	}
	return e.DefaultBackupDir()
}

// SetBackup changes where copies are kept and how many. The folder has to
// be there already and take a file.
func (e *Engine) SetBackup(set BackupSet) error {
	set.Dir = strings.TrimSpace(strings.Trim(strings.TrimSpace(set.Dir), `"`))
	if !validKeep(set.Keep) {
		return errors.New("Keep 7, 14 or 30 copies.")
	}
	if set.Dir != "" {
		if !filepath.IsAbs(set.Dir) {
			return errors.New("Write the whole path of the folder, starting from the drive.")
		}
		set.Dir = filepath.Clean(set.Dir)
		info, err := os.Stat(set.Dir)
		if err != nil || !info.IsDir() {
			return errors.New("There is no such folder on this computer. Make it first, then paste its path here.")
		}
		probe, err := os.CreateTemp(set.Dir, ".jobhunt-check-*")
		if err != nil {
			return errors.New("Job Hunt can't save files in that folder. Choose one you can write to.")
		}
		probe.Close()
		os.Remove(probe.Name())
		if set.Dir == filepath.Clean(e.DefaultBackupDir()) {
			set.Dir = ""
		}
	}
	if err := e.S.Set("backup", set); err != nil {
		return err
	}
	e.S.Changed("app")
	return nil
}

// Backup writes today's copy of the data and keeps the newest few.
func (e *Engine) Backup() (string, error) { return e.backup(false) }

// backup makes the copy; in a folder the person chose it also becomes this
// computer's latest copy there, for another computer to carry on from
// (handed: the person handed over with it).
func (e *Engine) backup(handed bool) (string, error) {
	if e.Dir == "" {
		return "", errors.New("no data folder")
	}
	e.copying.Lock()
	defer e.copying.Unlock()
	set := e.BackupSet()
	dir := e.BackupDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		if set.Dir == "" {
			return "", err
		}
		// The folder the person chose is away (a drive not plugged in): the
		// copy goes to the data folder instead of not being made.
		dir = e.DefaultBackupDir()
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
	}
	dst := filepath.Join(dir, "jobhunt-"+e.Now().Format("2006-01-02")+".db")
	if err := e.S.Backup(dst); err != nil {
		if set.Dir == "" || dir == e.DefaultBackupDir() {
			return "", err
		}
		dir = e.DefaultBackupDir()
		if merr := os.MkdirAll(dir, 0o700); merr != nil {
			return "", err
		}
		dst = filepath.Join(dir, filepath.Base(dst))
		if err := e.S.Backup(dst); err != nil {
			return "", err
		}
	}
	prune(dir, dailyCopy, set.Keep)
	prune(dir, beforeCopy, beforeKept)
	if set.Dir != "" && filepath.Clean(dir) == filepath.Clean(set.Dir) {
		if err := e.keepOwnCopy(dir, dst, handed); err != nil {
			trace.Log("problem", "this computer's latest copy wasn't kept in %s: %v", dir, err)
		}
		if err := e.KeepApplicationsSheet(); err != nil {
			trace.Log("problem", "the applications spreadsheet wasn't written: %v", err)
		}
	}
	e.S.Changed("app")
	return dst, nil
}

// prune removes the oldest files in dir whose names match, leaving keep.
// The names end in their date, so sorting by that ending sorts by age,
// whatever word ("restore", "clearing") comes before it.
func prune(dir string, match *regexp.Regexp, keep int) {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, en := range entries {
		if !en.IsDir() && match.MatchString(en.Name()) {
			names = append(names, en.Name())
		}
	}
	stamp := func(n string) string { return n[max(0, len(n)-18):] } // YYYYMMDD-HHMMSS.db, or the end of YYYY-MM-DD.db
	sort.Slice(names, func(i, j int) bool { return stamp(names[i]) < stamp(names[j]) })
	for len(names) > keep {
		os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// Copies lists the saved copies, newest first.
func (e *Engine) Copies() []Copy {
	entries, _ := os.ReadDir(e.BackupDir())
	seal := e.S.CopySeal()
	out := []Copy{}
	for _, en := range entries {
		name := en.Name()
		daily, before, on := dailyCopy.MatchString(name), beforeCopy.MatchString(name), onCopy.MatchString(name)
		if en.IsDir() || (!daily && !before && !on) {
			continue
		}
		info, err := en.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		c := Copy{Name: name, At: info.ModTime().Unix(), Size: info.Size(), Before: before}
		if path := filepath.Join(e.BackupDir(), name); store.Sealed(path) {
			c.Locked, c.Needs = true, !seal.Opens(path)
		}
		switch {
		case strings.HasPrefix(name, "jobhunt-before-clearing-"):
			c.What = "Before clearing the old Job Hunt's jobs"
		case before:
			c.What = "Before a restore"
		case on && name == e.ownCopyName():
			c.What = "This computer's latest"
		case on:
			c.What = "The latest from another computer"
			if n, ok := notesIn(e.BackupDir())[name]; ok && n.Computer != "" {
				c.What = "The latest from " + n.Computer
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].At != out[j].At {
			return out[i].At > out[j].At
		}
		return out[i].Name > out[j].Name
	})
	return out
}

func restoreDir(dir string) string  { return filepath.Join(dir, "restore") }
func pendingDB(dir string) string   { return filepath.Join(restoreDir(dir), "pending.db") }
func pendingNote(dir string) string { return filepath.Join(restoreDir(dir), "pending.json") }
func replacedDB(dir string) string  { return filepath.Join(restoreDir(dir), "replaced.db") }

// StageRestore gets a saved copy ready to be put back. Nothing changes until
// the program next starts: a database is not swapped under a running program.
// password is for a copy that has one this computer doesn't know, "" otherwise.
func (e *Engine) StageRestore(name, password string) (*StagedRestore, error) {
	if e.Dir == "" {
		return nil, errors.New("no data folder")
	}
	if !dailyCopy.MatchString(name) && !beforeCopy.MatchString(name) && !onCopy.MatchString(name) {
		return nil, errors.New("That is not one of the saved copies.")
	}
	src := filepath.Join(e.BackupDir(), name)
	info, err := os.Stat(src)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("That copy isn't there any more.")
	}
	if err := os.MkdirAll(restoreDir(e.Dir), 0o700); err != nil {
		return nil, err
	}
	tmp := pendingDB(e.Dir) + ".tmp"
	if store.Sealed(src) {
		if err := e.unseal(src, tmp, password); err != nil {
			return nil, err
		}
	} else if err := copyFile(src, tmp); err != nil {
		os.Remove(tmp)
		return nil, fmt.Errorf("Couldn't get the copy ready: %v", err)
	}
	if err := store.Check(tmp); err != nil {
		os.Remove(tmp)
		return nil, fmt.Errorf("This copy can't be put back: %v.", err)
	}
	st := StagedRestore{Name: name, At: info.ModTime().Unix(), StagedAt: e.Now().Unix(), Keep: e.BackupSet()}
	b, _ := json.Marshal(st)
	os.Remove(pendingNote(e.Dir))
	if err := os.Rename(tmp, pendingDB(e.Dir)); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	if err := os.WriteFile(pendingNote(e.Dir), b, 0o600); err != nil {
		os.Remove(pendingDB(e.Dir))
		return nil, err
	}
	trace.Log("app", "restore staged: %s", name)
	e.S.Changed("app")
	return &st, nil
}

// StagedRestore is the copy waiting to be put back, or nil.
func (e *Engine) StagedRestore() *StagedRestore {
	if e.Dir == "" {
		return nil
	}
	return readStaged(e.Dir)
}

func readStaged(dir string) *StagedRestore {
	if _, err := os.Stat(pendingDB(dir)); err != nil {
		return nil
	}
	var st StagedRestore
	if b, err := os.ReadFile(pendingNote(dir)); err == nil {
		json.Unmarshal(b, &st)
	}
	if st.Name == "" {
		st.Name = "a saved copy"
	}
	return &st
}

// CancelRestore forgets the copy that was waiting to be put back.
func (e *Engine) CancelRestore() error {
	if e.Dir == "" {
		return nil
	}
	os.Remove(pendingNote(e.Dir))
	err := os.Remove(pendingDB(e.Dir))
	if os.IsNotExist(err) {
		err = nil
	}
	e.S.Changed("app")
	return err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// RestoreOutcome is what happened to a staged copy when the program started.
type RestoreOutcome struct {
	Staged StagedRestore `json:"staged"`
	Saved  string        `json:"saved"` // where the data that was replaced was saved first
	Error  string        `json:"error"` // why the copy was not put back; the data is as it was
	// The phones and the side panel paired with this computer, and its keys and
	// sign-ins, as they were just before the copy took the data's place.
	here map[string]json.RawMessage
}

// ofThisComputer are the settings that say who may reach this computer. They
// belong to the computer, not to the data: a saved copy never brings back a
// phone or a side panel that was taken off, and another computer's copy
// never brings its own.
var ofThisComputer = []string{"phoneaccess", "ext", "phonecert"}

// whose says, for each setting that holds a key, which fields tell whose key
// it is: a password goes back only beside the address it belongs to.
var whose = map[string][]string{"mail": {"host", "user", "google"}, "google": {"client_id"}, "otherai": {"base"}, "phone": {"server"}}

// keysBack puts this computer's keys and passwords into the settings a copy
// brought: a copy never holds them. What the copy says besides stays, such as
// how far the inbox had been read. A key the copy does hold (one saved before
// 26.12.66) stays too.
func keysBack(name string, copied, here json.RawMessage) json.RawMessage {
	var c, h map[string]json.RawMessage
	if json.Unmarshal(here, &h) != nil || len(h) == 0 {
		return copied
	}
	if json.Unmarshal(copied, &c) != nil || len(c) == 0 {
		return here // connected here since the copy was saved
	}
	if name == "copyseal" {
		return here // the password copies get on this computer
	}
	same := func(f string) bool {
		var x, y any
		json.Unmarshal(c[f], &x)
		json.Unmarshal(h[f], &y)
		return x == y || (x == nil && (y == "" || y == false)) || (y == nil && (x == "" || x == false))
	}
	if name == "llm" {
		// Where Claude Code is on this computer. Another computer's path is
		// not taken: it names a program to run.
		delete(c, "cli")
		if h["cli"] != nil {
			c["cli"] = h["cli"]
		}
	}
	for _, f := range whose[name] {
		if !same(f) {
			return plain(c, copied)
		}
	}
	for _, f := range store.SecretFields(name) {
		var has string
		if json.Unmarshal(c[f], &has); has == "" && h[f] != nil {
			c[f] = h[f]
		}
	}
	return plain(c, copied)
}

func plain(doc map[string]json.RawMessage, or json.RawMessage) json.RawMessage {
	if b, err := json.Marshal(doc); err == nil {
		return b
	}
	return or
}

// CleanOldCopies takes the keys and passwords out of the copies that versions
// before 26.12.66 saved. Once done it is not done again.
func (e *Engine) CleanOldCopies() {
	const done = "copies_without_keys"
	if e.Dir == "" || e.S.GetInt(done) == 1 {
		return
	}
	dirs := []string{e.DefaultBackupDir()}
	if d := e.BackupDir(); filepath.Clean(d) != filepath.Clean(dirs[0]) {
		dirs = append(dirs, d)
	}
	cleaned, failed := 0, 0
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			failed++ // a drive that isn't plugged in: tried again at the next start
			continue
		}
		for _, en := range entries {
			if en.IsDir() || !dailyCopy.MatchString(en.Name()) && !beforeCopy.MatchString(en.Name()) {
				continue
			}
			e.copying.Lock()
			had, err := store.CleanCopy(filepath.Join(dir, en.Name()))
			e.copying.Unlock()
			if err != nil {
				failed++
				trace.Log("problem", "the keys weren't taken out of the copy %s: %v", en.Name(), err)
			} else if had {
				cleaned++
			}
		}
	}
	// This computer's own latest copy in a shared folder is written afresh.
	if e.sharedDir() != "" {
		if _, err := e.Backup(); err != nil {
			failed++
		}
	}
	if failed == 0 {
		e.S.Set(done, 1)
	}
	if cleaned > 0 {
		trace.Log("app", "keys and passwords taken out of %d saved copies", cleaned)
		if e.sharedDir() != "" {
			e.Keep("app", "Your saved copies no longer hold keys or passwords", "Earlier copies in "+e.sharedDir()+" did. If other people can open that folder, or it is in a cloud drive that keeps old versions, make a new app password and new keys, and remove the old ones.", "#/settings/connections")
		}
	}
}

// unseal opens a copy with a password into dst: with this computer's own key,
// else with the password given. A password that opens another computer's copy
// is this computer's from then on when it had none, or had the same one: the
// two then open each other's copies without asking.
func (e *Engine) unseal(src, dst, password string) error {
	own := e.S.CopySeal()
	if own.Opens(src) {
		if err := store.OpenFile(src, dst, own); !errors.Is(err, store.ErrPassword) {
			return err
		}
	}
	if password == "" {
		return store.ErrSealed
	}
	s, err := store.With(src, password)
	if err != nil {
		return err
	}
	if err := store.OpenFile(src, dst, s); err != nil {
		return err
	}
	if !own.On || own.Key == "" || own.Is(password) {
		return e.S.SetCopySeal(s)
	}
	return nil
}

const shortestPassword = 8

// SetCopyPassword puts a password on the saved copies, the ones there are and
// the ones to come, changes it, or ("") takes it off.
func (e *Engine) SetCopyPassword(password string) error {
	if e.Dir == "" {
		return errors.New("no data folder")
	}
	old, now := e.S.CopySeal(), store.Seal{}
	if password != "" {
		if len([]rune(password)) < shortestPassword {
			return fmt.Errorf("Use at least %d letters. A few plain words together are best.", shortestPassword)
		}
		now = store.NewSeal(password)
	} else if !old.On {
		return nil
	}
	e.copying.Lock()
	// First the setting: were it to stop half way, the next copy is right and
	// every copy still opens with the password it was made with.
	if err := e.S.SetCopySeal(now); err != nil {
		e.copying.Unlock()
		return err
	}
	dirs := []string{e.BackupDir()}
	if d := e.DefaultBackupDir(); filepath.Clean(d) != filepath.Clean(dirs[0]) {
		dirs = append(dirs, d)
	}
	left := 0
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, en := range entries {
			// Another computer's own copy is that computer's.
			if en.IsDir() || !dailyCopy.MatchString(en.Name()) && !beforeCopy.MatchString(en.Name()) && en.Name() != e.ownCopyName() {
				continue
			}
			if err := e.reseal(filepath.Join(dir, en.Name()), old, now); err != nil {
				left++
				trace.Log("problem", "the password of the copy %s wasn't changed: %v", en.Name(), err)
			}
		}
	}
	e.copying.Unlock()
	if now.On {
		// The list of applications for a spreadsheet can't have a password, so it isn't kept there.
		if dir := e.sharedDir(); dir != "" {
			os.Remove(filepath.Join(dir, applyName))
		}
	}
	e.S.Changed("app")
	if e.sharedDir() != "" {
		e.Backup() // so the note about this computer's latest copy says its size as it is now
	}
	if left > 0 {
		return fmt.Errorf("Done for new copies. %d of the old ones couldn't be changed and still open as before.", left)
	}
	return nil
}

// reseal makes a copy again with another password or none. It keeps its date.
func (e *Engine) reseal(path string, old, now store.Seal) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(restoreDir(e.Dir), 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(restoreDir(e.Dir), "reseal.tmp")
	defer os.Remove(tmp)
	if store.Sealed(path) {
		err = store.OpenFile(path, tmp, old)
	} else {
		if _, err := store.CleanCopy(path); err != nil {
			return err
		}
		err = copyFile(path, tmp)
	}
	if err != nil {
		return err
	}
	if now.On {
		err = store.SealFile(tmp, path, now)
	} else {
		if err = copyFile(tmp, path+".part"); err == nil {
			err = os.Rename(path+".part", path)
		}
	}
	if err != nil {
		os.Remove(path + ".part")
		return err
	}
	return os.Chtimes(path, st.ModTime(), st.ModTime())
}

// ApplyStagedRestore puts back the saved copy the person chose, if one is
// waiting. It runs when the program starts, before the data is opened by
// anything else: what is there now is saved as a copy of its own, then the
// chosen copy takes its place. If any step fails the data stays as it was.
// It returns nil when nothing was waiting.
func ApplyStagedRestore(dir, dbPath string, now time.Time) *RestoreOutcome {
	st := readStaged(dir)
	if st == nil {
		return nil
	}
	out := &RestoreOutcome{Staged: *st}
	fail := func(err error) *RestoreOutcome {
		out.Error = err.Error()
		os.Remove(pendingDB(dir))
		os.Remove(pendingNote(dir))
		trace.Log("problem", "restore of %s not applied: %v", st.Name, err)
		return out
	}
	if err := store.Check(pendingDB(dir)); err != nil {
		return fail(err)
	}
	if _, err := os.Stat(dbPath); err == nil {
		// Save what is there now, exactly as it is at this moment. Opening
		// and closing it also folds its journal into the one file.
		cur, err := store.Open(dbPath)
		if err != nil && store.Damaged(err) {
			return overDamaged(dir, dbPath, out, now, fail)
		}
		if err != nil {
			return fail(fmt.Errorf("the data in use couldn't be opened to save it first: %w", err))
		}
		var set BackupSet
		cur.Get("backup", &set)
		out.here = map[string]json.RawMessage{}
		for _, k := range append(store.SecretSettings(), ofThisComputer...) {
			var v json.RawMessage
			if ok, _ := cur.Get(k, &v); ok {
				out.here[k] = v
			}
		}
		name := "jobhunt-before-restore-" + now.Format("20060102-150405") + ".db"
		var saveErr error
		for _, d := range []string{set.Dir, filepath.Join(dir, "backups")} {
			if d == "" {
				continue
			}
			if saveErr = os.MkdirAll(d, 0o700); saveErr != nil {
				continue
			}
			if saveErr = cur.Backup(filepath.Join(d, name)); saveErr == nil {
				out.Saved = filepath.Join(d, name)
				break
			}
		}
		cur.Close()
		if out.Saved == "" && store.Damaged(saveErr) {
			return overDamaged(dir, dbPath, out, now, fail)
		}
		if out.Saved == "" {
			return fail(fmt.Errorf("the data in use couldn't be saved first: %v", saveErr))
		}
		for _, side := range []string{"-wal", "-shm"} {
			os.Remove(dbPath + side)
		}
		os.Remove(replacedDB(dir))
		if err := os.Rename(dbPath, replacedDB(dir)); err != nil {
			return fail(fmt.Errorf("the data in use couldn't be moved aside: %w", err))
		}
	}
	if err := os.Rename(pendingDB(dir), dbPath); err != nil {
		// Put back what was there.
		os.Rename(replacedDB(dir), dbPath)
		return fail(fmt.Errorf("the copy couldn't be moved into place: %w", err))
	}
	os.Remove(pendingNote(dir))
	os.Remove(replacedDB(dir))
	trace.Log("app", "restored %s; what was there is saved as %s", st.Name, out.Saved)
	return out
}

// overDamaged puts the chosen copy in place of data too damaged to be opened
// or copied: just when a copy is needed most. The damaged files are kept as
// they are, among the saved copies.
func overDamaged(dir, dbPath string, out *RestoreOutcome, now time.Time, fail func(error) *RestoreOutcome) *RestoreOutcome {
	keep := filepath.Join(dir, "backups", "damaged-"+now.Format("20060102-150405")+".db")
	if err := os.MkdirAll(filepath.Dir(keep), 0o700); err != nil {
		return fail(err)
	}
	if err := os.Rename(dbPath, keep); err != nil {
		return fail(fmt.Errorf("the damaged data couldn't be moved aside: %w", err))
	}
	for _, side := range []string{"-wal", "-shm"} {
		if err := os.Rename(dbPath+side, keep+side); err != nil {
			os.Remove(dbPath + side) // never beside the copy: it would be read into it
		}
	}
	if err := os.Rename(pendingDB(dir), dbPath); err != nil {
		os.Rename(keep, dbPath)
		return fail(fmt.Errorf("the copy couldn't be moved into place: %w", err))
	}
	os.Remove(pendingNote(dir))
	out.Saved = keep
	trace.Log("app", "restored %s over damaged data, which is kept as %s", out.Staged.Name, keep)
	return out
}

// Restored tells the person, once, what happened to the copy they chose to
// put back. main calls it after the data is open.
func (e *Engine) Restored(out *RestoreOutcome) {
	if out == nil {
		return
	}
	when := time.Unix(out.Staged.At, 0).In(e.Now().Location()).Format("2 January 2006, 15:04")
	if out.Error != "" {
		text := fmt.Sprintf("The copy from %s was not put back: %s. Your data is as it was.", when, out.Error)
		e.S.Log(store.Activity{Kind: "problem", Text: text})
		e.Keep("problem", "Needs attention", text, "#/settings/computer")
		return
	}
	// Where copies are kept is a choice about this computer, not part of the
	// data that was put back.
	if validKeep(out.Staged.Keep.Keep) {
		e.S.Set("backup", out.Staged.Keep)
	}
	// Who may reach this computer stays as it was here; what the copy says
	// about that is dropped.
	for _, k := range ofThisComputer {
		if v, ok := out.here[k]; ok {
			e.S.Set(k, v)
		} else {
			e.S.Set(k, struct{}{})
		}
	}
	missing := false
	for _, k := range store.SecretSettings() {
		var copied json.RawMessage
		e.S.Get(k, &copied)
		if v, ok := out.here[k]; ok {
			copied = keysBack(k, copied, v)
			e.S.Set(k, copied)
		} else if k == "llm" && len(copied) > 0 {
			var doc map[string]json.RawMessage
			if json.Unmarshal(copied, &doc) == nil && doc["cli"] != nil {
				delete(doc, "cli")
				e.S.Set(k, doc)
			}
		}
		_, had := out.here[k]
		missing = missing || !had && len(copied) > 2
	}
	text := fmt.Sprintf("Your data is now the copy from %s.", when)
	if s := e.S.CopySeal(); s.On && s.Key == "" {
		text += " Type the password for saved copies once more on this computer, under Settings, This computer: no copy is saved until then."
	}
	if missing {
		text += " Copies don't hold keys or passwords, so connect Claude, your inbox and the job sources once on this computer, under Settings, Connections."
	}
	if out.Saved != "" {
		text += fmt.Sprintf(" What you had before is saved as %s.", filepath.Base(out.Saved))
	}
	e.S.Log(store.Activity{Kind: "restore", Text: text})
	e.Keep("app", "A saved copy was put back", text, "#/settings/computer")
}
