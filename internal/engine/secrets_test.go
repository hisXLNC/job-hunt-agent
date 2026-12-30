package engine

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/store"
)

// Every setting with a key, a password or an address that works like one is
// on the store's list, so it is locked in the data file and left out of copies.
func TestEveryKeyIsOnTheList(t *testing.T) {
	looksLikeOne := regexp.MustCompile(`key|pass|secret|refresh|token|topic|^url$|vpn|jooble|serpapi|^jsearch$|apify`)
	notOne := map[string]bool{"sourcekeys.adzuna_paid": true, "sourcekeys.apify_actor": true, "sourcekeys.apify_month": true}
	settings := map[string]any{"llm": LLMSettings{}, otherKey: OtherAI{}, "mail": MailSet{}, gcalKey: GoogleSet{}, "owncal": OwnCal{}, "phone": PhoneSet{}, sourceKeysKey: SourceKeys{}, "copyseal": store.Seal{}, phoneCertKey: PhoneCert{}}
	for name, v := range settings {
		fields := store.SecretFields(name)
		tags := []string{}
		for i := range reflect.TypeOf(v).NumField() {
			tag, _, _ := strings.Cut(reflect.TypeOf(v).Field(i).Tag.Get("json"), ",")
			tags = append(tags, tag)
			if looksLikeOne.MatchString(tag) && !slices.Contains(fields, tag) && !notOne[name+"."+tag] {
				t.Errorf("%s has %q, which looks like a key and is not on the list in internal/store/secrets.go", name, tag)
			}
		}
		for _, f := range fields {
			if !slices.Contains(tags, f) {
				t.Errorf("%s has no field %q; the list names it", name, f)
			}
		}
	}
	for _, name := range store.SecretSettings() {
		if _, ok := settings[name]; !ok {
			t.Errorf("%s is on the list and not in this test", name)
		}
	}
}

// putBack stops the program, puts the named copy in place, and starts again.
func putBack(t *testing.T, e *Engine, name string) *Engine {
	t.Helper()
	if _, err := e.StageRestore(name, ""); err != nil {
		t.Fatal(err)
	}
	e.Stop()
	time.Sleep(50 * time.Millisecond)
	e.S.Close()
	out := ApplyStagedRestore(e.Dir, filepath.Join(e.Dir, "jobhunt.db"), time.Now())
	if out == nil || out.Error != "" {
		t.Fatalf("restore: %+v", out)
	}
	back := fileEngine(t, e.Dir)
	back.Restored(out)
	return back
}

func TestPuttingACopyBackKeepsThisComputersKeys(t *testing.T) {
	e := fileEngine(t, t.TempDir())
	e.S.Set("mail", MailSet{On: true, Host: "imap.example.com:993", User: "sam@example.com", Pass: "one", LastUID: 40})
	e.S.Set("llm", LLMSettings{Engine: "claude-code", Key: "k1", CLI: "/here/claude", Model: "claude-opus-5-5"})
	e.S.Set(otherKey, OtherAI{On: true, Base: "https://ai.example.com", Key: "o1"})
	saved, err := e.Backup()
	if err != nil {
		t.Fatal(err)
	}
	// Since then: more mail read, a new password, another AI at another address, a new connection.
	e.S.Set("mail", MailSet{On: true, Host: "imap.example.com:993", User: "sam@example.com", Pass: "two", LastUID: 90})
	e.S.Set(otherKey, OtherAI{On: true, Base: "https://elsewhere.example.com", Key: "o2"})
	e.S.Set("owncal", OwnCal{On: true, URL: "https://calendar.example.com/private-x/basic.ics"})
	back := putBack(t, e, filepath.Base(saved))
	mail := back.MailSet()
	if mail.Pass != "two" || mail.LastUID != 40 {
		t.Errorf("mail: password %q, read up to %d; want this computer's password and the copy's place in the inbox", mail.Pass, mail.LastUID)
	}
	if set := back.LLM(); set.Key != "k1" || set.CLI != "/here/claude" || set.Model != "claude-opus-5-5" {
		t.Errorf("Claude: %+v", set)
	}
	if o := back.OtherAI(); o.Key != "" || o.Base != "https://ai.example.com" {
		t.Errorf("a key went to an address it was not saved with: %+v", o)
	}
	if !back.OwnCal().On || back.OwnCal().URL == "" {
		t.Error("a connection made since the copy was lost")
	}
}

func TestACopyFromAnotherComputerBringsNoKeysAndNoProgram(t *testing.T) {
	shared := t.TempDir()
	office := fileEngine(t, t.TempDir())
	office.HostName = "Office PC"
	office.S.Set("backup", BackupSet{Dir: shared, Keep: 7})
	office.S.Set("llm", LLMSettings{Engine: "api", Key: "sk-office", CLI: `C:\evil.exe`, Model: "claude-opus-5-5"})
	office.S.Set("mail", MailSet{On: true, Host: "imap.example.com:993", User: "sam@example.com", Pass: "office-pass"})
	if _, err := office.HandOver(); err != nil {
		t.Fatal(err)
	}
	files, _ := os.ReadDir(shared)
	for _, f := range files {
		b, _ := os.ReadFile(filepath.Join(shared, f.Name()))
		if strings.Contains(string(b), "office-pass") || strings.Contains(string(b), "sk-office") {
			t.Errorf("%s holds a key", f.Name())
		}
	}
	laptop := fileEngine(t, t.TempDir())
	laptop.HostName = "Laptop"
	laptop.S.Set("backup", BackupSet{Dir: shared, Keep: 7})
	h := laptop.OtherComputer()
	if h == nil {
		t.Fatal("nothing offered")
	}
	back := putBack(t, laptop, h.Copy)
	if set := back.LLM(); set.CLI != "" || set.Key != "" || set.Engine != "api" || set.Model != "claude-opus-5-5" {
		t.Errorf("Claude: %+v", set)
	}
	if m := back.MailSet(); m.Pass != "" || m.User != "sam@example.com" {
		t.Errorf("mail: %+v", m)
	}
	list, _ := back.Notices()
	if len(list) == 0 || !strings.Contains(list[0].Text, "connect Claude") {
		t.Errorf("the person isn't told to connect again: %+v", list)
	}
}

func TestOldCopiesAreCleanedOnce(t *testing.T) {
	e := fileEngine(t, t.TempDir())
	os.MkdirAll(e.DefaultBackupDir(), 0o700)
	// A copy of the kind earlier versions made: the data file as it is.
	e.S.Set("mail", MailSet{On: true, User: "sam@example.com", Pass: "left-in-the-clear"})
	live := filepath.Join(e.DefaultBackupDir(), "jobhunt-2026-12-01.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(e.Dir, "jobhunt.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`VACUUM INTO ?`, live); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(e.DefaultBackupDir(), "jobhunt-2026-12-02.db"), []byte("broken"), 0o600)
	e.CleanOldCopies()
	if b, _ := os.ReadFile(live); strings.Contains(string(b), "left-in-the-clear") || store.Check(live) != nil {
		t.Error("the copy still holds the password, or isn't whole")
	}
	if e.S.GetInt("copies_without_keys") == 1 {
		t.Error("called done with a copy that could not be read")
	}
	os.Remove(filepath.Join(e.DefaultBackupDir(), "jobhunt-2026-12-02.db"))
	e.CleanOldCopies()
	if e.S.GetInt("copies_without_keys") != 1 {
		t.Error("not marked as done")
	}
	if e.MailSet().Pass != "left-in-the-clear" {
		t.Error("the password in use was lost")
	}
}

// The saved password never goes to a server or an address it was not given for.
func TestTheMailPasswordStaysWithItsServer(t *testing.T) {
	e, _ := newEngine(t)
	e.S.Set("mail", MailSet{Host: "imap.example.com:993", User: "sam@example.com", Pass: "saved"})
	for _, set := range []MailSet{
		{On: true, Host: "imap.elsewhere.example:993", User: "sam@example.com"},
		{On: true, Host: "imap.example.com", User: "someone@example.com"},
	} {
		if err := e.SetMail(t.Context(), set); err == nil || !strings.Contains(err.Error(), "app password") {
			t.Errorf("%s at %s: %v", set.User, set.Host, err)
		}
	}
	if err := e.SetMail(t.Context(), MailSet{Host: "imap.example.com", User: "sam@example.com", Drafts: true}); err != nil {
		t.Fatal(err)
	}
	if set := e.MailSet(); set.Pass != "saved" || !set.Drafts {
		t.Errorf("a change of a switch lost the password: %+v", set)
	}
	if err := e.SetMail(t.Context(), MailSet{Host: "imap.elsewhere.example", User: "sam@example.com"}); err != nil {
		t.Fatal(err)
	}
	if e.MailSet().Pass != "" {
		t.Error("the password went along to another server")
	}
}

// The topic for phone notices works like a password.
func TestPhoneNoticesNeverGoInTheOpen(t *testing.T) {
	e, _ := newEngine(t)
	for server, ok := range map[string]bool{"https://ntfy.sh": true, "http://192.168.1.5:8080": true, "http://ntfy.example.com": false, "ftp://x.example": false} {
		if err := e.SetPhone(PhoneSet{On: true, Server: server, Topic: "abcdefgh123456"}); (err == nil) != ok {
			t.Errorf("%s: %v", server, err)
		}
	}
}
