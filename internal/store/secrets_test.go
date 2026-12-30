package store

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// account stands in for one Windows account's locker: what another account
// locked, it can't unlock.
func account(name string) *Locker {
	turn := func(b []byte) []byte {
		out := make([]byte, len(b))
		for i := range b {
			out[i] = b[i] ^ 0x5a
		}
		return out
	}
	return &Locker{
		Lock: func(b []byte) ([]byte, error) { return append([]byte(name+"|"), turn(b)...), nil },
		Unlock: func(b []byte) ([]byte, error) {
			rest, ok := bytes.CutPrefix(b, []byte(name+"|"))
			if !ok {
				return nil, errors.New("not this account's")
			}
			return turn(rest), nil
		},
	}
}

// openedWith opens stores with this locker until the test ends, whatever the
// computer the tests run on has of its own.
func openedWith(t *testing.T, l *Locker) {
	t.Helper()
	was := newLocker
	newLocker = func() *Locker { return l }
	t.Cleanup(func() { newLocker = was })
}

type mailish struct {
	On   bool   `json:"on"`
	User string `json:"user"`
	Pass string `json:"pass,omitempty"`
	Last int    `json:"last"`
}

// inFiles says whether any file in dir holds the text.
func inFiles(t *testing.T, dir, text string) string {
	t.Helper()
	found := ""
	filepath.Walk(dir, func(p string, st os.FileInfo, err error) error {
		if err == nil && !st.IsDir() {
			if b, _ := os.ReadFile(p); bytes.Contains(b, []byte(text)) {
				found = p
			}
		}
		return nil
	})
	return found
}

func TestKeysAreLockedInTheFileAndLeftOutOfCopies(t *testing.T) {
	const pass, key = "app-password-7731", "sk-ant-very-secret-9920"
	dir := t.TempDir()
	file := filepath.Join(dir, "jobhunt.db")

	// A version before this one wrote them in the clear, more than once.
	old, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file)+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range migrations {
		if _, err := old.Exec(m); err != nil {
			t.Fatal(i, err)
		}
	}
	old.Exec(`PRAGMA user_version = ` + string(rune('0'+len(migrations)/10)) + string(rune('0'+len(migrations)%10)))
	for range 40 {
		old.Exec(`INSERT OR REPLACE INTO kv(k, v) VALUES('mail', '{"on":true,"user":"sam","pass":"` + pass + `","last":9}'), ('llm', '{"engine":"api","key":"` + key + `"}'), ('theme', '"dark"')`)
	}
	copied := filepath.Join(dir, "jobhunt-2026-12-01.db")
	if _, err := old.Exec(`VACUUM INTO ?`, copied); err != nil {
		t.Fatal(err)
	}
	old.Close()
	if inFiles(t, dir, pass) == "" {
		t.Fatal("the test's old data doesn't hold the password")
	}

	openedWith(t, account("sam"))
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	var m mailish
	if ok, err := s.Get("mail", &m); !ok || err != nil || m != (mailish{true, "sam", pass, 9}) {
		t.Fatalf("read back %+v, %v", m, err)
	}
	m.Last = 10
	if err := s.Set("mail", m); err != nil {
		t.Fatal(err)
	}
	var again mailish
	s.Get("mail", &again)
	if again != m {
		t.Fatalf("read back %+v", again)
	}
	if v := s.GetString("theme"); v != "dark" {
		t.Errorf("another setting changed: %q", v)
	}

	// A copy an earlier version saved: cleaned, whole, and as old as it was.
	was := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	os.Chtimes(copied, was, was)
	if had, err := CleanCopy(copied); !had || err != nil {
		t.Fatalf("clean: %v, %v", had, err)
	}
	if had, err := CleanCopy(copied); had || err != nil {
		t.Fatalf("cleaned twice: %v, %v", had, err)
	}
	if st, _ := os.Stat(copied); !st.ModTime().Equal(was) {
		t.Errorf("the copy says it is from %v", st.ModTime())
	}
	// A new copy.
	fresh := filepath.Join(dir, "jobhunt-2026-12-30.db")
	if err := s.Backup(fresh); err != nil {
		t.Fatal(err)
	}
	if err := Check(fresh); err != nil {
		t.Fatal(err)
	}
	s.Close()
	for _, secret := range []string{pass, key} {
		if f := inFiles(t, dir, secret); f != "" {
			t.Errorf("%s still holds %q", filepath.Base(f), secret)
		}
	}
	if b, _ := os.ReadFile(fresh); bytes.Contains(b, []byte(lockedMark)) {
		t.Error("the copy holds a locked key; it should hold none")
	}

	// The copy's other settings are all there.
	c, err := Open(fresh)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var cm mailish
	c.Get("mail", &cm)
	if cm != (mailish{true, "sam", "", 10}) {
		t.Errorf("the copy says %+v", cm)
	}

	// The data file taken to another account gives nothing away.
	openedWith(t, account("eve"))
	s2, _ := Open(file)
	defer s2.Close()
	var stolen mailish
	s2.Get("mail", &stolen)
	if stolen.Pass != "" || stolen.User != "sam" {
		t.Errorf("another account read %+v", stolen)
	}
}

// When Windows can't lock, the setting is still saved, and locked later.
func TestAKeyIsSavedWhenLockingFails(t *testing.T) {
	good := account("sam")
	openedWith(t, good)
	s, err := Open(filepath.Join(t.TempDir(), "jobhunt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.UseLocker(&Locker{Lock: func([]byte) ([]byte, error) { return nil, errors.New("not now") }, Unlock: good.Unlock})
	s.Set("mail", mailish{Pass: "p1"})
	var m mailish
	if s.Get("mail", &m); m.Pass != "p1" {
		t.Fatalf("lost: %+v", m)
	}
	s.UseLocker(good)
	var v string
	s.db.QueryRow(`SELECT v FROM kv WHERE k = 'mail'`).Scan(&v)
	if !strings.Contains(v, lockedMark) {
		t.Errorf("not locked afterwards: %s", v)
	}
	var raw json.RawMessage
	if s.Get("mail", &raw); !strings.Contains(string(raw), `"p1"`) {
		t.Errorf("read as text: %s", raw)
	}
}
