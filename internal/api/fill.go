package api

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// The form filler on an Android phone, being tried. A phone's browser can't
// take the side panel, so a paired phone can ask for a small script that a
// userscript add-on runs beside application forms (Tampermonkey or
// Violentmonkey in Firefox on Android). An iPhone or iPad fills forms
// through a Shortcut instead: shortcut.go.
//
// The script proves itself with a key of its own, made when the phone asks
// for the script; only the key's hash is kept, on that phone's entry, so
// removing the phone ends it. It comes through the phone's door and can
// make only the calls in fillCalls. For now those are a hello, a test file
// and a count of what it sent: nothing of the person's. No answer here carries a header that lets
// a page's own script read it, so only the add-on can.

//go:embed fill.user.js
var fillScript string

const (
	fillHeader   = "X-JobHunt-Fill"
	fillOfferFor = 15 * time.Minute
)

// fillSites are where the script runs: the hiring systems the side panel
// knows (extension/manifest.json), and one plain page to try it on,
// however the browser happens to open that one.
var fillSites = []string{
	"*://example.com/*",
	"*://www.example.com/*",
	"https://*.greenhouse.io/*",
	"https://*.lever.co/*",
	"https://*.ashbyhq.com/*",
	"https://*.smartrecruiters.com/*",
	"https://*.myworkdayjobs.com/*",
	"https://*.myworkdaysite.com/*",
	"https://*.workable.com/*",
	"https://*.icims.com/*",
	"https://*.bamboohr.com/*",
	"https://*.jobvite.com/*",
	"https://*.taleo.net/*",
	"https://*.successfactors.com/*",
	"https://*.successfactors.eu/*",
	"https://*.zohorecruit.com/*",
}

// fillCalls is everything the script may ask for.
var fillCalls = []*regexp.Regexp{
	regexp.MustCompile(`^GET /api/fill/hello$`),
	regexp.MustCompile(`^GET /api/fill/sample$`),
	regexp.MustCompile(`^POST /api/fill/echo$`),
}

// fillOffer is a script waiting to be fetched: the add-on fetches the link
// itself, without the phone's cookie, so the link carries a token instead.
type fillOffer struct {
	script string
	at     time.Time
}

var hostRe = regexp.MustCompile(`^[A-Za-z0-9.-]{1,253}(:\d{1,5})?$`)

// fillBases are the addresses the script tries, the one the phone is using first.
func (s *Server) fillBases(host string) []string {
	out := []string{}
	add := func(b string) {
		for _, have := range out {
			if have == b {
				return
			}
		}
		out = append(out, b)
	}
	if hostRe.MatchString(host) {
		add("http://" + host)
	}
	for _, a := range lanAddresses() {
		add(fmt.Sprintf("http://%s:%d", a["ip"], s.PhonePort()))
	}
	return out
}

// fillWrite is the script for one phone: its key, the addresses, this version.
func fillWrite(key string, bases []string) string {
	match, connect := []string{}, []string{}
	for _, site := range fillSites {
		match = append(match, "// @match        "+site)
	}
	for _, b := range bases {
		host := strings.TrimPrefix(b, "http://")
		if i := strings.LastIndex(host, ":"); i > 0 {
			host = host[:i]
		}
		connect = append(connect, "// @connect      "+host)
	}
	list, _ := json.Marshal(bases)
	// One kind of line ending, whatever the computer this was built on uses.
	return strings.NewReplacer(
		"\r\n", "\n",
		"//__MATCH__", strings.Join(match, "\n"),
		"//__CONNECT__", strings.Join(connect, "\n"),
		"__KEY__", key,
		"__BASES__", string(list),
		"__VERSION__", Version,
	).Replace(fillScript)
}

// fillMake gives a paired phone a new script and the link to fetch it by.
// A script made before for the same phone stops working.
func (s *Server) fillMake(d *PhoneDevice, host string) string {
	key := randomHex(32)
	p := s.phoneAccess()
	for i := range p.Devices {
		if p.Devices[i].ID == d.ID {
			p.Devices[i].Fill = hashKey(key)
		}
	}
	s.S.Set("phoneaccess", p)
	token := randomHex(16)
	s.phone.mu.Lock()
	if s.phone.offers == nil {
		s.phone.offers = map[string]fillOffer{}
	}
	for t, o := range s.phone.offers {
		if time.Since(o.at) > fillOfferFor {
			delete(s.phone.offers, t)
		}
	}
	s.phone.offers[token] = fillOffer{script: fillWrite(key, s.fillBases(host)), at: time.Now()}
	s.phone.mu.Unlock()
	return "/fill/" + token + "/jobhunt.user.js"
}

// fillFetch hands the script to whoever holds the link, while it lasts.
func (s *Server) fillFetch(w http.ResponseWriter, r *http.Request) {
	token, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/fill/"), "/")
	s.phone.mu.Lock()
	o, ok := s.phone.offers[token]
	s.phone.mu.Unlock()
	if !ok || name != "jobhunt.user.js" || time.Since(o.at) > fillOfferFor {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, "This link has run out. Open Job Hunt on this phone, go to Add, then Fill in forms on this phone, and make a new one.")
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	fmt.Fprint(w, o.script)
}

// fillDevice is the phone whose script is asking, by the script's key.
func (s *Server) fillDevice(r *http.Request) *PhoneDevice {
	key := r.Header.Get(fillHeader)
	if !validKey(key) {
		return nil
	}
	hash := hashKey(key)
	for _, d := range s.phoneAccess().Devices {
		if d.Fill != "" && subtle.ConstantTimeCompare([]byte(d.Fill), []byte(hash)) == 1 {
			return &d
		}
	}
	return nil
}

// fillCall answers the script.
func (s *Server) fillCall(w http.ResponseWriter, r *http.Request) {
	if s.fillDevice(r) == nil {
		writeJSON(w, 401, map[string]string{"error": "Job Hunt doesn't know this copy of the form filler. Make a new one from Job Hunt on this phone."})
		return
	}
	ok := false
	for _, re := range fillCalls {
		ok = ok || re.MatchString(r.Method+" "+r.URL.Path)
	}
	if !ok {
		writeJSON(w, 403, map[string]string{"error": "The form filler can't ask for that."})
		return
	}
	switch r.URL.Path {
	case "/api/fill/hello":
		writeJSON(w, 200, map[string]any{"version": Version, "now": s.E.Now().Unix()})
	case "/api/fill/sample":
		// Every value a byte can hold, four times over: a file that only arrives whole if nothing reads it as text.
		b := make([]byte, 1024)
		for i := range b {
			b[i] = byte(i)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
	case "/api/fill/echo":
		// How much of what the script sent arrived. Nothing of it is kept or read.
		n, _ := io.Copy(io.Discard, io.LimitReader(r.Body, 1<<16))
		writeJSON(w, 200, map[string]any{"bytes": n})
	}
}
