package store

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// Windows' own locker locks and gives back the same.
func TestWindowsLocksKeys(t *testing.T) {
	l := systemLocker()
	in := []byte("sk-ant-something")
	b, err := l.Lock(in)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, in) {
		t.Fatal("not locked")
	}
	if out, err := l.Unlock(b); err != nil || !bytes.Equal(out, in) {
		t.Fatalf("%q, %v", out, err)
	}
	b[len(b)-1] ^= 1
	if _, err := l.Unlock(b); err == nil {
		t.Error("a changed lock opened")
	}
}

// The whole way with Windows' own locker, as on the person's computer: keys an
// earlier version wrote in the clear are locked when the data is opened, and
// read back the same then, after a change and after starting again.
func TestWindowsGivesKeysBackAfterAnUpdate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "jobhunt.db")
	openedWith(t, nil)
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	s.Set("mail", mailish{true, "sam", "app-password-7731", 9})
	s.Close()
	newLocker = systemLocker
	for i := range 3 {
		s, err := Open(file)
		if err != nil {
			t.Fatal(err)
		}
		var raw string
		s.db.QueryRow(`SELECT v FROM kv WHERE k = 'mail'`).Scan(&raw)
		if !strings.Contains(raw, lockedMark) || strings.Contains(raw, "app-password-7731") {
			t.Fatalf("start %d: not locked: %s", i, raw)
		}
		var m mailish
		if s.Get("mail", &m); m != (mailish{true, "sam", "app-password-7731", 9 + i}) {
			t.Fatalf("start %d: read back %+v", i, m)
		}
		m.Last++
		if err := s.Set("mail", m); err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
}
