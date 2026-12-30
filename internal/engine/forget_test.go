package engine

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/store"
)

func TestDeletingEverything(t *testing.T) {
	forgetWait = time.Millisecond
	dir, shared, docs := t.TempDir(), t.TempDir(), t.TempDir()
	e := fileEngine(t, dir)
	e.HostName, e.FilesHome = "DESK", docs
	if err := e.SetBackup(BackupSet{Dir: shared, Keep: 7}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Backup(); err != nil {
		t.Fatal(err)
	}
	_, role := applied(t, e, "Harbourfront Bank", "")
	r, _ := e.S.Role(role)
	put := func(parts ...string) string {
		p := filepath.Join(parts...)
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// Job Hunt's own things, in its folder, among the copies and in Documents.
	for _, n := range []string{"debug.log", "debug.log.old", "door.key", "in-step.json", "window.json", "reopen-window", "logos3/7", "logos/1", "webview/EBWebView/x", "browser/Default/y", "updates/JobHunt3-Setup-1.exe", "claude/z", "tmp/a", "files/b", "backups/jobhunt-2026-01-01.db", "restore/pending.db"} {
		put(dir, filepath.FromSlash(n))
	}
	put(shared, "jobhunt-on-laptop.db")
	put(shared, "jobhunt-on-laptop.json")
	put(docs, roleFolder(r), "CV.docx")
	put(docs, roleFolder(r), "CV.pdf")
	// The person's own.
	mine := []string{put(dir, "my notes.txt"), put(shared, "holiday.jpg"), put(shared, "jobhunt-notes.db"), put(docs, "Taxes", "2025.pdf"), put(docs, "Letter.docx")}
	own := put(docs, roleFolder(r), "my scribbles.txt")

	if err := e.ForgetNext(context.Background(), true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "jobhunt.db")); err != nil {
		t.Fatal("something went before the restart")
	}
	e.Stop()
	e.S.Close()
	got := ApplyForget(dir)
	if got == nil || len(got.Left) != 0 || got.Copies != 3 || got.Files != 2 {
		t.Fatalf("%+v", got)
	}
	for _, p := range append(mine, own) {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("the person's own %s is gone", p)
		}
	}
	for d, want := range map[string]int{dir: 1, shared: 2, docs: 3} {
		left, _ := os.ReadDir(d)
		if len(left) != want {
			t.Errorf("%s: %v", d, left)
		}
	}
	if ApplyForget(dir) != nil {
		t.Error("deleted twice")
	}
	// It starts as new.
	s, err := store.Open(filepath.Join(dir, "jobhunt.db"))
	if err != nil {
		t.Fatal(err)
	}
	fresh := New(s, dir)
	fresh.Forgotten(got)
	if n, _ := fresh.Notices(); s.Profile().SetupDone || len(n) != 1 || !strings.Contains(n[0].Title, "Your data is deleted") || !strings.Contains(n[0].Text, "3 saved copies") {
		t.Errorf("%+v", n)
	}
	fresh.Stop()
	s.Close()

	// The uninstaller's way: everything but the CVs and letters.
	if got := Forget(dir); len(got.Left) != 0 {
		t.Errorf("%+v", got)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("%v", left)
	}
}

func TestCopiesStayUnlessAskedFor(t *testing.T) {
	dir, shared := t.TempDir(), t.TempDir()
	e := fileEngine(t, dir)
	e.SetBackup(BackupSet{Dir: shared, Keep: 7})
	e.Backup()
	before, _ := os.ReadDir(shared)
	if err := e.ForgetNext(context.Background(), false, false); err != nil {
		t.Fatal(err)
	}
	e.Stop()
	e.S.Close()
	ApplyForget(dir)
	if after, _ := os.ReadDir(shared); len(after) != len(before) || len(after) == 0 {
		t.Errorf("%d, then %d", len(before), len(after))
	}
}
