package store

import (
	"os"
	"path/filepath"
	"testing"
)

// A copy that can't be made leaves the one from before where it is.
func TestAFailedBackupKeepsTheOldCopy(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "jobhunt.db"))
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "copy.db")
	s.Set("x", 1)
	if err := s.Backup(dst); err != nil {
		t.Fatal(err)
	}
	s.Set("x", 2)
	if err := s.Backup(dst); err != nil {
		t.Fatalf("a copy takes the place of the one before: %v", err)
	}
	was, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(dst); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if err := s.Backup(dst); err == nil {
		t.Fatal("a closed store can't be copied")
	}
	if now, err := os.ReadFile(dst); err != nil || string(now) != string(was) {
		t.Errorf("the old copy is gone: %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*.part"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
