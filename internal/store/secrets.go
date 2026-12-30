package store

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Keys and passwords. A few settings hold something that works as a key: they
// are locked before they are written, with Windows' own protection for this
// Windows account (DPAPI), so the data file alone gives nobody a way into the
// person's mail, Claude or anything else. A saved copy never holds them at
// all: copies are kept in cloud folders and moved between computers.
//
// secretFields names them: the setting, and the fields in it. A new setting
// with a key in it is added here (secrets_test.go in internal/engine checks).
var secretFields = map[string][]string{
	"llm":        {"key"},
	"otherai":    {"key"},
	"mail":       {"pass"},
	"google":     {"secret", "refresh"},
	"owncal":     {"url"},
	"phone":      {"topic"},
	sealKey:      {"key"},
	"phonecert":  {"key"},
	"sourcekeys": {"adzuna_key", "jooble", "vpn", "adzuna_vpn", "jsearch", "serpapi", "apify", "apify_indeed", "apify_careers"},
}

// SecretFields are the fields of a setting that work as a key, or nil.
func SecretFields(key string) []string { return secretFields[key] }

// SecretSettings lists the settings that hold one.
func SecretSettings() []string {
	var out []string
	for k := range secretFields {
		out = append(out, k)
	}
	return out
}

const lockedMark = "locked:"

// A Locker locks and unlocks for this Windows account on this computer.
type Locker struct {
	Lock, Unlock func([]byte) ([]byte, error)
}

// newLocker is the locker a store is opened with. The tests put their own in its place.
var newLocker = systemLocker

// UseLocker replaces this computer's locker (tests).
func (s *Store) UseLocker(l *Locker) error {
	s.locker = l
	return s.lockOld()
}

// eachSecret changes the secret fields of a setting's JSON. It reports
// whether anything changed.
func eachSecret(key, v string, change func(string) string) (string, bool) {
	fields := secretFields[key]
	if fields == nil {
		return v, false
	}
	var doc map[string]json.RawMessage
	if json.Unmarshal([]byte(v), &doc) != nil {
		return v, false
	}
	changed := false
	for _, f := range fields {
		var was string
		if json.Unmarshal(doc[f], &was) != nil || was == "" {
			continue
		}
		if now := change(was); now != was {
			doc[f], _ = json.Marshal(now)
			changed = true
		}
	}
	if !changed {
		return v, false
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return v, false
	}
	return string(b), true
}

func (s *Store) lock(key, v string) string {
	if s.locker == nil {
		return v
	}
	out, _ := eachSecret(key, v, func(p string) string {
		if strings.HasPrefix(p, lockedMark) {
			return p
		}
		b, err := s.locker.Lock([]byte(p))
		if err != nil {
			return p // Windows can't lock just now: working comes first, and lockOld tries again at the next start
		}
		return lockedMark + base64.StdEncoding.EncodeToString(b)
	})
	return out
}

// unlock gives a setting back as it was. A field locked by another Windows
// account or on another computer comes back empty: the person signs in again.
func (s *Store) unlock(key, v string) string {
	out, _ := eachSecret(key, v, func(p string) string {
		rest, ok := strings.CutPrefix(p, lockedMark)
		if !ok {
			return p
		}
		s.mu.Lock()
		known, have := s.unlocked[rest]
		s.mu.Unlock()
		if have {
			return known
		}
		if s.locker == nil {
			return ""
		}
		b, err := base64.StdEncoding.DecodeString(rest)
		if err == nil {
			b, err = s.locker.Unlock(b)
		}
		if err != nil {
			return ""
		}
		s.mu.Lock()
		if s.unlocked == nil || len(s.unlocked) > 60 {
			s.unlocked = map[string]string{}
		}
		s.unlocked[rest] = string(b)
		s.mu.Unlock()
		return string(b)
	})
	return out
}

// lockOld locks what an earlier version wrote in the clear, once, and leaves
// no trace of it in the file.
func (s *Store) lockOld() error {
	if s.locker == nil {
		return nil
	}
	return clean(s.db, func(key, v string) (string, bool) { now := s.lock(key, v); return now, now != v })
}

// clean rewrites the settings that hold keys. When one changed, the whole
// file is written afresh: SQLite leaves old values in parts it no longer uses.
func clean(db *sql.DB, change func(key, v string) (string, bool)) error {
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	todo := map[string]string{}
	for key := range secretFields {
		var v string
		err := c.QueryRowContext(ctx, `SELECT v FROM kv WHERE k = ?`, key).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if now, ok := change(key, v); ok {
			todo[key] = now
		}
	}
	if len(todo) == 0 {
		return nil
	}
	if _, err := c.ExecContext(ctx, `PRAGMA secure_delete = ON`); err != nil {
		return err
	}
	defer c.ExecContext(ctx, `PRAGMA secure_delete = OFF`)
	for key, v := range todo {
		if _, err := c.ExecContext(ctx, `UPDATE kv SET v = ? WHERE k = ?`, v, key); err != nil {
			return err
		}
	}
	if _, err := c.ExecContext(ctx, `VACUUM`); err != nil {
		return err
	}
	var a, b, d any
	c.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&a, &b, &d)
	return nil
}

// withoutKeys takes every key and password out of the copy at path. It
// reports whether there were any.
func withoutKeys(path string) (bool, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(MEMORY)")
	if err != nil {
		return false, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	had := false
	err = clean(db, func(key, v string) (string, bool) {
		now, changed := eachSecret(key, v, func(string) string { return "" })
		had = had || changed
		return now, changed
	})
	return had, err
}

// CleanCopy takes the keys and passwords out of a copy an earlier version
// saved. The copy is replaced only by a whole one, and keeps its date.
func CleanCopy(path string) (bool, error) {
	st, err := os.Stat(path)
	if err != nil || Sealed(path) { // sealed ones were made without keys
		return false, err
	}
	part := path + ".part"
	os.Remove(part)
	defer os.Remove(part)
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(part, b, 0o600); err != nil {
		return false, err
	}
	had, err := withoutKeys(part)
	if err != nil || !had {
		return false, err
	}
	if err := Check(part); err != nil {
		return false, fmt.Errorf("the cleaned copy isn't whole: %w", err)
	}
	os.Chtimes(part, st.ModTime(), st.ModTime())
	return true, os.Rename(part, path)
}
