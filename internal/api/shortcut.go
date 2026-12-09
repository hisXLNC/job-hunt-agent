package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"jobhunt/extension"
	"jobhunt/internal/engine"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// Filling forms from an iPhone or iPad, through a Shortcut the person builds
// and runs from Safari's Share button on the form in front of them.
//
// The Shortcut does all the fetching; the page never calls Job Hunt and
// could not (this door is plain http, and no answer carries a header that
// lets a page's script read it). It has four steps:
//
//  1. Get Contents of URL: the first link. The answer is a script.
//  2. Run JavaScript on Web Page: that script reads the form and hands back
//     what it asks. Nothing about the person is in it.
//  3. Get Contents of URL: the second link, sending what step 2 read. Job
//     Hunt works out which role the form is for, answers its questions and
//     writes a second script holding what this one form asks for.
//  4. Run JavaScript on Web Page: that script types the answers in and
//     stops. Submit is the person's.
//
// The two links carry a key of their own, made when the phone asks for
// them; only its hash is kept, on that phone's entry, so removing the phone
// ends it. The key is in the links and nowhere else: neither script holds
// it, or any address of Job Hunt's. Every answer here is a script that
// runs, problems included, so the person reads what went wrong on the page
// rather than "Invalid JavaScript".

//go:embed shortcut.wrap.js
var cutWrapper string

//go:embed shortcut.box.js
var cutBox string

//go:embed shortcut.read.js
var cutRead string

//go:embed shortcut.fill.js
var cutFill string

const (
	cutKeep    = time.Minute      // how long a written script waits for a Shortcut that gave up waiting to ask again
	cutLooked  = 45 * time.Minute // how long the role last opened on the phone counts as the one being applied to
	cutMost    = 512 << 10        // the most step 2 may send
	cutFileMax = 3 << 20
)

// cutJob is step 3 at work, or done: a second run on the same form (the
// Shortcut gave up waiting, or the person ran it twice) gets the same script.
type cutJob struct {
	done   chan struct{}
	script string
	at     time.Time // when it was finished; zero while it is being written
}

// cutLook is the role a phone last opened.
type cutLook struct {
	role int64
	at   time.Time
}

// cutForm is what step 2 read off the page. All of it is the page's own
// text: it is clipped, never run, and goes to Claude only as questions.
type cutForm struct {
	Error string `json:"error"`
	URL   string `json:"url"`
	Title string `json:"title"`
	Site  string `json:"site"`
	N     int    `json:"n"`
	Round int    `json:"round"`
	Ask   []struct {
		Q       string   `json:"q"`
		Options []string `json:"options"`
	} `json:"ask"`
	Pay        bool     `json:"pay"`
	History    bool     `json:"history"`
	Skills     bool     `json:"skills"`
	Letter     bool     `json:"letter"`
	CV         bool     `json:"cv"`
	LetterFile bool     `json:"letter_file"`
	Frames     []string `json:"frames"`
}

// cutMake gives a paired phone its two links. Links made before for the
// same phone stop working.
func (s *Server) cutMake(d *PhoneDevice) (read, fill string) {
	key := randomHex(32)
	p := s.phoneAccess()
	for i := range p.Devices {
		if p.Devices[i].ID == d.ID {
			p.Devices[i].Cut = hashKey(key)
		}
	}
	s.S.Set("phoneaccess", p)
	return "/shortcut/" + key + "/1.js", "/shortcut/" + key + "/2.js"
}

// cutDevice is the phone whose Shortcut is asking, by the key in its link.
func (s *Server) cutDevice(key string) *PhoneDevice {
	if !validKey(key) {
		return nil
	}
	hash := hashKey(key)
	for _, d := range s.phoneAccess().Devices {
		if d.Cut != "" && subtle.ConstantTimeCompare([]byte(d.Cut), []byte(hash)) == 1 {
			return &d
		}
	}
	return nil
}

// cutWrap makes one script of its parts. Whatever goes wrong while it runs,
// the Shortcut is still answered.
func cutWrap(parts ...string) string {
	body := strings.Join(parts, "\n")
	return strings.ReplaceAll(strings.Replace(cutWrapper, "//__BODY__", body, 1), "\r\n", "\n")
}

func cutFiller() string {
	filler, _ := extension.FS.ReadFile("filler.js")
	plan, _ := extension.FS.ReadFile("plan.js")
	return string(filler) + "\n" + string(plan)
}

// cutSay is a script that only says something: in the box on the page, and
// back to the Shortcut. As step 1's answer it is passed on by step 3.
func cutSay(title string, lines ...string) string { return cutSayLink(title, "", "", lines...) }

// cutSayLink says something and offers one place to go.
func cutSayLink(title, text, href string, lines ...string) string {
	if lines == nil {
		lines = []string{}
	}
	t, _ := json.Marshal(title)
	l, _ := json.Marshal(lines)
	link := "null"
	if href != "" {
		b, _ := json.Marshal(map[string]string{"text": text, "href": href})
		link = string(b)
	}
	return cutWrap(cutBox, "jhBox('warn', "+string(t)+", "+string(l)+", null, '', "+link+");\njhSay(JSON.stringify({ v: 1, error: "+string(t)+", lines: "+string(l)+" }));")
}

// cutData is a script's own data, written so that nothing in it can end the
// script it sits in.
func cutData(v any) string {
	b, _ := json.Marshal(v) // json escapes <, >, & and the two line separators JavaScript minds
	return "const D = " + string(b) + ";"
}

const cutGone = "On this phone open Job Hunt, go to Add, then Fill in forms on this phone, make the two links again and put them in the shortcut."

// cutCall answers the Shortcut's two links.
func (s *Server) cutCall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	key, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/shortcut/"), "/")
	d := s.cutDevice(key)
	if d == nil || (name != "1.js" && name != "2.js") {
		trace.Log("problem", "the phone's shortcut: a link Job Hunt doesn't know was asked for (%s)", r.Method)
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, cutSay("Job Hunt doesn't know this shortcut's link", cutGone))
		return
	}
	if name == "1.js" {
		if r.Method != http.MethodGet {
			trace.Log("problem", "the phone's shortcut: step 1 came as %s, not GET", r.Method)
			io.WriteString(w, cutSay("The shortcut's first step should only fetch its link", "In the shortcut, open the first Get Contents of URL and set its Method back to GET."))
			return
		}
		trace.Log("did", "the phone's shortcut: step 1, the script that reads the form was fetched by %s", d.Name)
		io.WriteString(w, cutWrap(cutBox, cutFiller(), cutRead))
		return
	}
	if r.Method != http.MethodPost {
		trace.Log("problem", "the phone's shortcut: step 3 came as %s, not POST", r.Method)
		io.WriteString(w, cutSay("The shortcut's second link has to be sent what the first step read", "In the shortcut, open the second Get Contents of URL and set its Method to POST. Under Request Body add one Text field named form, and choose JavaScript Result as its value."))
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(r.Body, cutMost+1))
	sentAs, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if !cutKindRe.MatchString(sentAs) {
		sentAs = "no kind named"
	}
	if len(raw) > cutMost {
		trace.Log("problem", "the phone's shortcut: step 3 sent more than Job Hunt takes (%s)", sentAs)
		io.WriteString(w, cutSay("This form is too long for Job Hunt to take from a phone", "Fill it in on your computer, where the side panel does it."))
		return
	}
	form, ok := cutParse(raw, r.Header.Get("Content-Type"))
	if !ok {
		trace.Log("problem", "the phone's shortcut: step 3 sent %d bytes (%s) that are not what step 2 reads", len(raw), sentAs)
		io.WriteString(w, cutSay("Job Hunt didn't get what the first step read", "In the shortcut, open the second Get Contents of URL. Under Request Body there should be one Text field named form, whose value is JavaScript Result. If that value shows in red it has lost its step: delete it and choose JavaScript Result again."))
		return
	}
	trace.Log("did", "the phone's shortcut: step 3 from %s, %d bytes (%s): %d fields, %d questions%s", d.Name, len(raw), sentAs, form.N, len(form.Ask), map[bool]string{true: "; step 2 had a problem"}[form.Error != ""])
	if form.Error != "" {
		if form.Error == "slow" {
			io.WriteString(w, cutSay("This page took too long to read", "Wait for it to finish loading, then run the shortcut again."))
			return
		}
		io.WriteString(w, cutSay(clipRunes(form.Error, 200)))
		return
	}
	if form.N == 0 {
		lines := []string{`If the form opens after "Apply", open it first, then run the shortcut again.`}
		// A form inside another page: the person is pointed at it, only when it is a hiring system's.
		for _, f := range form.Frames {
			if u, err := url.Parse(f); err == nil && u.Scheme == "https" && cutKnownSite(u.Host) && len(f) <= 500 {
				lines = append(lines, "The form here sits inside another page, where a shortcut can't reach it. Open the form by itself and run the shortcut there.")
				io.WriteString(w, cutSayLink("No form found on this page", "Open the form by itself ("+u.Host+")", u.String(), lines...))
				return
			}
		}
		io.WriteString(w, cutSay("No form found on this page", lines...))
		return
	}

	// The same form asked about again within a few minutes gets the script already written
	// (or being written): the Shortcut may have given up waiting the first time.
	// Which role it is for is part of what was asked: opening the role in Job Hunt and running
	// the shortcut again is a new question.
	s.phone.mu.Lock()
	look := s.phone.looked[d.ID]
	s.phone.mu.Unlock()
	role, known := s.cutRole(form, look)
	if known && role.Closed == "no" {
		known = false // a role the person said no to is not picked up again here
	}
	if !known {
		role = store.Role{}
	}
	sum := sha256.Sum256(append([]byte(fmt.Sprintf("%s\x00%d\x00", d.ID, role.ID)), raw...))
	id := hex.EncodeToString(sum[:])
	s.phone.mu.Lock()
	if s.phone.cuts == nil {
		s.phone.cuts = map[string]*cutJob{}
	}
	// One being written is always joined. A finished one is kept only a short while: what the
	// person has since answered in Job Hunt, or a letter since written, must show on the next run.
	for k, j := range s.phone.cuts {
		if !j.at.IsZero() && time.Since(j.at) > cutKeep {
			delete(s.phone.cuts, k)
		}
	}
	job := s.phone.cuts[id]
	joined := job != nil
	if job == nil {
		job = &cutJob{done: make(chan struct{})}
		s.phone.cuts[id] = job
		go func() {
			script, keep := s.cutWrite(form, role, known)
			s.phone.mu.Lock()
			job.script, job.at = script, time.Now()
			if !keep {
				delete(s.phone.cuts, id)
			}
			s.phone.mu.Unlock()
			close(job.done)
		}()
	}
	s.phone.mu.Unlock()
	if joined {
		trace.Log("did", "the phone's shortcut: step 3 for a form it asked about a moment ago; the same answers go back")
	}

	// While Claude thinks, a blank line now and then keeps the Shortcut waiting.
	w.WriteHeader(http.StatusOK)
	fl, _ := w.(http.Flusher)
	tick := time.NewTicker(cutBeat)
	defer tick.Stop()
	for {
		select {
		case <-job.done:
			io.WriteString(w, job.script)
			return
		case <-tick.C:
			io.WriteString(w, "\n")
			if fl != nil {
				fl.Flush()
			}
		case <-r.Context().Done():
			return
		}
	}
}

var cutBeat = 5 * time.Second

var cutKindRe = regexp.MustCompile(`^[a-z0-9.+-]{1,40}/[a-z0-9.+-]{1,60}$`)

// cutParse reads what step 2 handed over, however the Shortcut was set to
// send it: as the body itself, as one field of a JSON body, or as one field
// of a form.
func cutParse(raw []byte, kind string) (cutForm, bool) {
	var form cutForm
	text := strings.TrimSpace(string(raw))
	media, params, _ := mime.ParseMediaType(kind)
	switch {
	case media == "application/x-www-form-urlencoded":
		if q, err := url.ParseQuery(text); err == nil {
			for _, vs := range q {
				if len(vs) > 0 && strings.HasPrefix(strings.TrimSpace(vs[0]), "{") {
					text = strings.TrimSpace(vs[0])
				}
			}
		}
	case media == "multipart/form-data" && params["boundary"] != "":
		parts := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
		for {
			p, err := parts.NextPart()
			if err != nil {
				break
			}
			b, _ := io.ReadAll(io.LimitReader(p, cutMost))
			if t := strings.TrimSpace(string(b)); strings.HasPrefix(t, "{") {
				text = t
			}
		}
	}
	var top map[string]json.RawMessage
	if json.Unmarshal([]byte(text), &top) != nil {
		return form, false
	}
	if _, ok := top["v"]; !ok {
		// One field holding the result, as text or as it is.
		found := false
		for _, v := range top {
			var inner string
			if json.Unmarshal(v, &inner) == nil {
				v = json.RawMessage(inner)
			}
			var in map[string]json.RawMessage
			if json.Unmarshal(v, &in) == nil && in["v"] != nil {
				text, found = string(v), true
			}
		}
		if !found {
			return form, false
		}
	}
	if json.Unmarshal([]byte(text), &form) != nil {
		return form, false
	}
	return form, true
}

func cutKnownSite(host string) bool {
	host = strings.ToLower(host)
	for _, site := range fillSites {
		if base, ok := strings.CutPrefix(site, "https://*."); ok {
			base = strings.TrimSuffix(base, "/*")
			if host == base || strings.HasSuffix(host, "."+base) {
				return true
			}
		}
	}
	return false
}

var cutPlain = regexp.MustCompile(`[^a-z0-9]+`)

// Words in an employer's name that say nothing about which employer it is.
var cutNoName = map[string]bool{"the": true, "inc": true, "ltd": true, "llc": true, "corp": true, "corporation": true, "gmbh": true, "limited": true, "plc": true, "co": true, "company": true, "group": true, "holdings": true, "and": true}

// cutRole is the role a form is for: the one whose posting or application
// address this is, or else the role last opened on this phone, when the
// page's address or title holds the whole of its employer's name. Otherwise
// none: a letter written for one employer is never typed into another's
// form, and "Maple Ledger" is not "Maple Grove Foods".
func (s *Server) cutRole(form cutForm, look cutLook) (store.Role, bool) {
	if r, ok := s.roleByURL(form.URL); ok {
		return r, true
	}
	if look.role == 0 || time.Since(look.at) > cutLooked {
		return store.Role{}, false
	}
	r, err := s.S.Role(look.role)
	if err != nil {
		return store.Role{}, false
	}
	var words []string
	for _, w := range strings.Fields(cutPlain.ReplaceAllString(strings.ToLower(r.Company), " ")) {
		if !cutNoName[w] {
			words = append(words, w)
		}
	}
	where := cutPlain.ReplaceAllString(strings.ToLower(form.URL+" "+form.Title), "")
	if len(words) == 0 {
		return store.Role{}, false
	}
	if whole := strings.Join(words, ""); len(whole) >= 4 && strings.Contains(where, whole) {
		return r, true
	}
	return store.Role{}, false
}

// cutWrite is step 3: the script for one form, and the role it is for when
// that is known. keep: whether a second asking should get the same script.
func (s *Server) cutWrite(form cutForm, role store.Role, known bool) (script string, keep bool) {
	keep = true
	var roleID int64
	if known {
		roleID = role.ID
	}

	// The questions, cleaned the way FormAnswers cleans them, so the answers line up.
	type asked struct {
		q    string
		opts []string
	}
	var list []asked
	for _, a := range form.Ask {
		q := strings.TrimSpace(a.Q)
		if q == "" || len(q) >= 600 || len(list) >= 40 || strings.IndexFunc(q, unicode.IsControl) >= 0 {
			continue
		}
		var o []string
		for _, c := range a.Options {
			if c = strings.TrimSpace(c); c != "" && len(c) <= 120 && len(o) < 60 {
				o = append(o, c)
			}
		}
		list = append(list, asked{q, o})
	}
	answers, notes := []map[string]any{}, []string{}
	if len(list) > 0 {
		qs, opts := make([]string, len(list)), make([][]string, len(list))
		for i, a := range list {
			qs[i], opts[i] = a.q, a.opts
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		got, err := s.E.FormAnswers(ctx, roleID, qs, opts)
		cancel()
		if err != nil {
			keep = false
			notes = append(notes, "Job Hunt couldn't answer this form's questions just now, so only your own details are in. Run the shortcut again in a minute.")
			trace.Log("problem", "the phone's shortcut: the form's questions got no answer: %v", err)
		}
		for i, a := range list {
			if i < len(got) {
				answers = append(answers, map[string]any{"q": a.q, "has": len(a.opts) > 0, "answer": got[i].Answer, "sure": got[i].Sure})
			}
		}
	}

	// The person's details: only the kinds this form asks for.
	me := s.extMe()
	if !form.Pay {
		delete(me, "pay_floor")
		delete(me, "pay_unit")
	}
	if !form.Skills {
		delete(me, "skills")
	}
	if !form.History {
		delete(me, "education")
		if work, ok := me["work"].([]extEntry); ok && len(work) > 0 {
			me["work"] = []extEntry{{Title: work[0].Title, Org: work[0].Org}} // "current employer", "current title"
		}
	}

	data := map[string]any{"me": me, "answers": answers, "round": form.Round, "notes": notes, "version": Version}
	files := []map[string]string{}
	if known {
		x := s.extRole(role)
		out := map[string]any{"id": role.ID, "title": role.Title, "company": role.Company, "pay": role.Pay, "source": role.Source, "url": role.URL}
		if form.Letter {
			out["letter"] = x.Letter
		}
		data["role"] = out
		add := func(want string, f engine.File, err error) {
			if err != nil || len(f.Data) == 0 {
				return
			}
			if len(f.Data) > cutFileMax {
				notes = append(notes, "Your "+map[string]string{"cv": "CV", "letter": "letter"}[want]+" is too large to attach from here. Attach it yourself from Job Hunt's page for this role.")
				return
			}
			kind := "application/pdf"
			if strings.HasSuffix(strings.ToLower(f.Name), ".docx") {
				kind = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
			}
			files = append(files, map[string]string{"name": f.Name, "b64": base64.StdEncoding.EncodeToString(f.Data), "type": kind, "want": want})
		}
		// A PDF made here that could not show every letter gives way to the Word file, as in the side panel.
		if form.CV && x.HasCV {
			if x.PDFGap {
				f, err := s.E.CVFile(role.ID)
				add("cv", f, err)
			} else {
				f, err := s.E.CVPDF(role.ID)
				add("cv", f, err)
			}
		}
		if form.LetterFile && x.HasLetter {
			if x.PDFGap {
				f, err := s.E.LetterFile(role.ID)
				add("letter", f, err)
			} else {
				f, err := s.E.LetterPDF(role.ID)
				add("letter", f, err)
			}
		}
	}
	data["files"], data["notes"] = files, notes
	trace.Log("did", "the phone's shortcut: wrote the answers for a form (%s; %d fields, %d questions, %d files; role %d)", cutSiteWord(form.Site), form.N, len(list), len(files), roleID)
	return cutWrap(cutBox, cutFiller(), cutData(data), cutFill), keep
}

var cutSiteRe = regexp.MustCompile(`^[a-z]{1,20}$`)

func cutSiteWord(site string) string {
	if cutSiteRe.MatchString(site) {
		return site
	}
	return "no known system"
}
