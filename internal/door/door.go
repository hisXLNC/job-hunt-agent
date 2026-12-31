// Package door keeps Job Hunt's own pages for the person whose Job Hunt it is.
//
// The pages are served on 127.0.0.1, which every account and every program on
// the computer can reach. So being on this computer is not enough: a page or a
// call has to show that it comes from the person's own Windows account. The
// proof is a key in the data folder, a file only that account can read.
//
//   - Job Hunt's window is opened on a link that works once, for two minutes.
//     The link leaves a cookie, and the cookie opens everything after that.
//   - Job Hunt's own small programs (stopping it, a second start, the Claude
//     app's connector) read the key and send it along.
//   - A browser the person uses themselves is let in once, from the window.
package door

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// Header carries the key of a program of Job Hunt's own.
	Header = "X-JobHunt-Door"
	// Cookie is what a window or browser that was let in shows.
	Cookie  = "jobhunt_door"
	file    = "door.key"
	codeFor = 2 * time.Minute
	keep    = 400 * 24 * time.Hour // as long as a browser will keep a cookie
)

// Dir is the data folder, without making it.
func Dir() string {
	if d := os.Getenv("JOBHUNT_HOME"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "Job Hunt 3")
}

// Key reads the key in a data folder, "" when there is none.
func Key(dir string) string {
	if dir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return ""
	}
	k := strings.TrimSpace(string(b))
	if raw, err := hex.DecodeString(k); err != nil || len(raw) != 32 {
		return ""
	}
	return k
}

// Door is who may come in.
type Door struct {
	mu   sync.Mutex
	key  []byte
	dir  string // where the key is kept, "" for nowhere
	used map[string]time.Time
	now  func() time.Time
}

// Open reads the key in the data folder, making one the first time.
func Open(dir string) (*Door, error) {
	d := With(Key(dir))
	d.dir = dir
	if len(d.key) == 0 {
		if err := d.Renew(); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// Renew makes a new key: every window and browser that was let in is out.
func (d *Door) Renew() error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	k := hex.EncodeToString(raw)
	if d.dir != "" {
		// Written beside it first: a key half written would lock the person out.
		p := filepath.Join(d.dir, file)
		if err := os.WriteFile(p+".new", []byte(k), 0o600); err != nil {
			return err
		}
		if err := os.Rename(p+".new", p); err != nil {
			return err
		}
	}
	d.mu.Lock()
	d.key = []byte(k)
	d.mu.Unlock()
	return nil
}

// With is the door this key opens.
func With(key string) *Door {
	return &Door{key: []byte(key), used: map[string]time.Time{}, now: time.Now}
}

func (d *Door) keyNow() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.key
}

func (d *Door) sign(what string) string {
	m := hmac.New(sha256.New, d.keyNow())
	m.Write([]byte(what))
	return hex.EncodeToString(m.Sum(nil))
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// Link is the address that opens a page ("" or "#/roles/5") once, within two
// minutes. base ends in a slash.
func (d *Door) Link(base, page string) string {
	n := make([]byte, 12)
	rand.Read(n)
	what := strconv.FormatInt(d.now().Add(codeFor).Unix(), 10) + "." + hex.EncodeToString(n)
	return base + "open?k=" + what + "." + d.sign("link "+what) + page
}

// Take spends a link's code.
func (d *Door) Take(code string) bool {
	i := strings.LastIndexByte(code, '.')
	if i < 0 || !same(code[i+1:], d.sign("link "+code[:i])) {
		return false
	}
	until, err := strconv.ParseInt(strings.SplitN(code, ".", 2)[0], 10, 64)
	now := d.now()
	if err != nil || now.Unix() > until {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for c, t := range d.used {
		if now.Sub(t) > 2*codeFor {
			delete(d.used, c)
		}
	}
	if _, was := d.used[code]; was {
		return false
	}
	d.used[code] = now
	return true
}

// LetIn leaves the cookie that opens the pages from now on.
func (d *Door) LetIn(w http.ResponseWriter) {
	// Lax, not Strict: a link in the person's calendar opens its page too.
	// What another site sends in the person's name is stopped by the guard.
	http.SetCookie(w, &http.Cookie{Name: Cookie, Value: d.sign("window"), Path: "/", MaxAge: int(keep / time.Second), HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// May says whether a request shows the key or the cookie.
func (d *Door) May(r *http.Request) bool {
	if h := r.Header.Get(Header); h != "" {
		return same(h, string(d.keyNow()))
	}
	for _, c := range r.CookiesNamed(Cookie) {
		if same(c.Value, d.sign("window")) {
			return true
		}
	}
	return false
}

// ShowOwn puts this account's key on a request to the Job Hunt running on this
// computer, if the program that answers there is this account's: any program
// can listen on the port while Job Hunt doesn't.
func ShowOwn(r *http.Request) {
	port, err := strconv.Atoi(r.URL.Port())
	if key := Key(Dir()); key != "" && err == nil && mineListens(port) {
		With(key).Show(r)
	}
}

// Show puts the key on a request of one of Job Hunt's own programs.
func (d *Door) Show(r *http.Request) { r.Header.Set(Header, string(d.keyNow())) }
