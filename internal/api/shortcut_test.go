package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/trace"
)

// cutDo is the Shortcut fetching one of its links: no cookie, no marker, from nowhere a page is.
func cutDo(h http.Handler, method, path, kind, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "192.168.1.20:47701"
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// makeShortcut presses "Make my two links" on a paired phone.
func makeShortcut(t *testing.T, h http.Handler, cookie string) (read, fill, key string) {
	t.Helper()
	w := phoneDo(h, "POST", "/api/phone/shortcut", cookie, true)
	var got struct{ Read, Fill string }
	json.Unmarshal(w.Body.Bytes(), &got)
	m := regexp.MustCompile(`^/shortcut/([0-9a-f]{64})/1\.js$`).FindStringSubmatch(got.Read)
	if w.Code != 200 || m == nil || got.Fill != "/shortcut/"+m[1]+"/2.js" {
		t.Fatalf("asking for the shortcut's links: %d %s", w.Code, w.Body.String())
	}
	return got.Read, got.Fill, m[1]
}

// cutSaid is what a script holds for the page it fills: its D.
func cutSaid(t *testing.T, script string) map[string]any {
	t.Helper()
	m := regexp.MustCompile(`(?m)^const D = (.*);$`).FindStringSubmatch(script)
	if m == nil {
		t.Fatalf("the script holds no answers: %.300s", script)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// What the first step hands over for a form.
func cutForm1(over map[string]any) string {
	f := map[string]any{"v": 1, "url": "https://boards.greenhouse.io/northwind/jobs/4411", "title": "Job Application for Finance Manager at Northwind", "site": "greenhouse", "n": 9, "round": 0,
		"ask": []map[string]any{{"q": "What is your notice period?", "options": []string{"Immediately", "Two weeks", "One month"}}, {"q": "Why do you want this job?", "options": []string{}}},
		"pay": false, "history": false, "skills": false, "letter": false, "cv": false, "letter_file": false, "frames": []string{}}
	for k, v := range over {
		f[k] = v
	}
	b, _ := json.Marshal(f)
	return string(b)
}

// Whatever a script is for, it runs, answers the Shortcut, and calls nowhere.
func cutSound(t *testing.T, what, script, key string) {
	t.Helper()
	if !strings.HasPrefix(strings.TrimSpace(script), "(function () {") || !strings.Contains(script, "function jhSay(x)") || !strings.Contains(script, "completion(x)") || !strings.Contains(script, "jhSay(") {
		t.Errorf("%s is not a script that answers the Shortcut: %.200s", what, script)
	}
	for _, no := range []string{key, hashKey(key), "192.168.1.20", "47701", "127.0.0.1", "fetch(", "XMLHttpRequest", "sendBeacon", "WebSocket", "//__BODY__"} {
		if strings.Contains(script, no) {
			t.Errorf("%s holds %q", what, no)
		}
	}
}

func TestTheShortcutsLinksAreOnePhonesOwn(t *testing.T) {
	s, mux := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)
	readyRole(t, s)

	// Only a paired phone's own page can ask for them.
	if w := phoneDo(h, "POST", "/api/phone/shortcut", "", true); w.Code != 401 {
		t.Errorf("an unpaired phone asked for the links and got %d", w.Code)
	}
	if w := phoneDo(h, "POST", "/api/phone/shortcut", cookie, false); w.Code != 403 {
		t.Errorf("without the marker a page on another site can't send, it got %d", w.Code)
	}
	read, fill, key := makeShortcut(t, h, cookie)

	// Only the key's hash is kept, and the computer's pages are shown neither.
	if d := s.phoneAccess().Devices[0]; d.Cut != hashKey(key) || d.Cut == key {
		t.Errorf("what is kept of the key: %q", d.Cut)
	}
	if w := do(mux, call{path: "/api/phoneaccess"}); strings.Contains(w.Body.String(), key) || strings.Contains(w.Body.String(), hashKey(key)) || strings.Contains(w.Body.String(), `"cut"`) {
		t.Errorf("the list of phones shows the shortcut's key: %s", w.Body)
	}

	// The first link: a script that reads the form. Nothing of the person is in it.
	w := cutDo(h, "GET", read, "", "")
	one := w.Body.String()
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("the first link: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	cutSound(t, "the reading script", one, key)
	for _, want := range []string{"window.__jobhuntFiller", "function planFill(", "function jhBox(", "F.scan({ lists: true, until:"} {
		if !strings.Contains(one, want) {
			t.Errorf("the reading script lacks %q", want)
		}
	}
	for _, no := range []string{"Sam Rivera", "sam@example.com", "Northwind", "Finance Manager", "const D ="} {
		if strings.Contains(one, no) {
			t.Errorf("the reading script holds %q", no)
		}
	}
	// No answer carries a header that lets a page's own script read it, whatever it asks first.
	for _, r := range []*httptest.ResponseRecorder{w, cutDo(h, "OPTIONS", read, "", ""), cutDo(h, "POST", fill, "application/json", cutForm1(nil)), cutDo(h, "OPTIONS", fill, "", "")} {
		for name := range r.Header() {
			if strings.HasPrefix(name, "Access-Control-") {
				t.Errorf("an answer carries %s", name)
			}
		}
		if r.Header().Get("Cache-Control") != "no-store" || r.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("an answer may be kept or guessed at: %v", r.Header())
		}
	}

	// A link that isn't this phone's still answers with a script that runs, so the person reads why.
	for _, bad := range []string{"/shortcut/" + strings.Repeat("a", 64) + "/1.js", "/shortcut/" + strings.Repeat("a", 64) + "/2.js", "/shortcut/" + cookie + "/1.js", "/shortcut/" + key + "/3.js", "/shortcut/" + key, "/shortcut/"} {
		for _, m := range []string{"GET", "POST"} {
			w := cutDo(h, m, bad, "application/json", cutForm1(nil))
			if w.Code != 404 || !strings.Contains(w.Body.String(), "doesn't know this shortcut's link") || strings.Contains(w.Body.String(), "sam@example.com") {
				t.Errorf("%s %.30s: %d %.120s", m, bad, w.Code, w.Body)
			}
			cutSound(t, "the answer to a wrong link", w.Body.String(), key)
		}
	}
	// The key opens nothing else: not the phone's calls, not the add-on's.
	if w := phoneDo(h, "GET", "/api/today", key, false); w.Code != 401 {
		t.Errorf("the shortcut's key worked as the phone's own: %d", w.Code)
	}
	if w := fillDo(h, "GET", "/api/fill/hello", key); w.Code != 401 {
		t.Errorf("the shortcut's key worked as the add-on's: %d", w.Code)
	}
	// The wrong way round, each link says how to put it right.
	if w := cutDo(h, "POST", read, "", "{}"); !strings.Contains(w.Body.String(), "Method back to GET") {
		t.Errorf("the first link, sent to: %.200s", w.Body)
	}
	if w := cutDo(h, "GET", fill, "", ""); !strings.Contains(w.Body.String(), "set its Method to POST") || strings.Contains(w.Body.String(), "sam@example.com") {
		t.Errorf("the second link, only fetched: %.200s", w.Body)
	}

	// The add-on's key is another key: making one doesn't end the other.
	makeFiller(t, h, cookie)
	if w := cutDo(h, "GET", read, "", ""); w.Code != 200 {
		t.Errorf("making the add-on's link ended the shortcut's: %d", w.Code)
	}
	// Making the links again ends the ones before.
	read2, _, _ := makeShortcut(t, h, cookie)
	if w := cutDo(h, "GET", read, "", ""); w.Code != 404 {
		t.Errorf("the earlier link still got %d", w.Code)
	}
	if w := cutDo(h, "GET", read2, "", ""); w.Code != 200 {
		t.Errorf("the new link got %d", w.Code)
	}
	// Shutting the door ends it, and so does removing the phone.
	p := s.phoneAccess()
	s.S.Set("phoneaccess", PhoneAccess{On: false, Devices: p.Devices})
	if w := cutDo(h, "GET", read2, "", ""); w.Code != 403 {
		t.Errorf("with phone access off the shortcut got %d", w.Code)
	}
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	if w := cutDo(h, "GET", read2, "", ""); w.Code != 404 {
		t.Errorf("a removed phone's shortcut got %d", w.Code)
	}
	// The key is in the links and nowhere in what Job Hunt writes down.
	if log := strings.Join(trace.Tail(2000), "\n"); strings.Contains(log, key) || strings.Contains(log, "/shortcut/") {
		t.Error("the shortcut's link is in the log")
	}
}

func TestTheShortcutIsGivenOnlyWhatTheFormAsksFor(t *testing.T) {
	s, _ := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)
	id := readyRole(t, s)
	p := s.S.Profile()
	p.PayFloor, p.PayUnit = 90000, "a year"
	s.S.SaveProfile(p)
	_, fill, key := makeShortcut(t, h, cookie)
	send := func(form string) (string, map[string]any) {
		t.Helper()
		w := cutDo(h, "POST", fill, "application/json", form)
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
			t.Fatalf("the second link: %d %.200s", w.Code, w.Body)
		}
		cutSound(t, "the filling script", w.Body.String(), key)
		return w.Body.String(), cutSaid(t, w.Body.String())
	}

	// The phone opened the role in Job Hunt; the form's page names the employer.
	if w := phoneDo(h, "GET", fmt.Sprintf("/api/roles/%d", id), cookie, false); w.Code != 200 {
		t.Fatalf("opening the role: %d", w.Code)
	}
	// A form that asks for a name and two questions gets those and no more.
	script, d := send(cutForm1(nil))
	me, role := d["me"].(map[string]any), d["role"].(map[string]any)
	if me["email"] != "sam@example.com" || me["name"] != "Sam Rivera" {
		t.Errorf("the person's own details: %v", me)
	}
	for _, k := range []string{"pay_floor", "pay_unit", "skills", "education"} {
		if _, ok := me[k]; ok {
			t.Errorf("a form that didn't ask was given %s", k)
		}
	}
	if work, _ := me["work"].([]any); len(work) != 1 || len(work[0].(map[string]any)) > 2 && work[0].(map[string]any)["text"] != "" && work[0].(map[string]any)["text"] != nil {
		t.Errorf("a form with no work history was given %v", me["work"])
	}
	if strings.Contains(script, "month-end close for a group") || strings.Contains(script, "90000") {
		t.Error("the script holds the CV's text or the pay floor unasked")
	}
	if role["title"] != "Finance Manager" || role["company"] != "Northwind" || role["letter"] != nil {
		t.Errorf("the role: %v", role)
	}
	if files := d["files"].([]any); len(files) != 0 {
		t.Errorf("a form with no upload was given %d files", len(files))
	}
	answers := d["answers"].([]any)
	if len(answers) != 2 || answers[0].(map[string]any)["q"] != "What is your notice period?" || answers[0].(map[string]any)["has"] != true || answers[1].(map[string]any)["has"] != false {
		t.Errorf("the answers: %v", answers)
	}
	for _, want := range []string{"fillForm(io, D.me", "function jhBox(", "window.__jobhuntFiller"} {
		if !strings.Contains(script, want) {
			t.Errorf("the filling script lacks %q", want)
		}
	}

	// A form that asks for everything gets everything, the CV and letter as files.
	_, d = send(cutForm1(map[string]any{"pay": true, "history": true, "skills": true, "letter": true, "cv": true, "letter_file": true}))
	me, role = d["me"].(map[string]any), d["role"].(map[string]any)
	if me["pay_floor"] != float64(90000) || len(me["education"].([]any)) == 0 || len(me["skills"].([]any)) == 0 || !strings.Contains(fmt.Sprint(me["work"]), "month-end close") {
		t.Errorf("a form that asked for it all: %v", me)
	}
	if l, _ := role["letter"].(string); len(l) < 40 {
		t.Errorf("the letter for the form's box: %q", l)
	}
	files := d["files"].([]any)
	if len(files) != 2 {
		t.Fatalf("files: %d", len(files))
	}
	for i, want := range []string{"cv", "letter"} {
		f := files[i].(map[string]any)
		raw, err := base64.StdEncoding.DecodeString(f["b64"].(string))
		if f["want"] != want || f["type"] != "application/pdf" || err != nil || !bytes.HasPrefix(raw, []byte("%PDF-")) || !strings.HasSuffix(f["name"].(string), ".pdf") {
			t.Errorf("file %d: %v %v %.20q", i, f["want"], f["name"], raw)
		}
	}

	// However the Shortcut was set to send what it read, it arrives.
	inner, _ := json.Marshal(cutForm1(nil))
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	mw.WriteField("form", cutForm1(nil))
	mw.Close()
	for name, c := range map[string][2]string{
		"one JSON field of text":  {"application/json", `{"form":` + string(inner) + `}`},
		"one JSON field as it is": {"application/json", `{"form":` + cutForm1(nil) + `}`},
		"the body itself":         {"text/plain", cutForm1(nil)},
		"a form":                  {"application/x-www-form-urlencoded", "form=" + url.QueryEscape(cutForm1(nil))},
		"a form in parts":         {mw.FormDataContentType(), mp.String()},
	} {
		w := cutDo(h, "POST", fill, c[0], c[1])
		if d := cutSaid(t, w.Body.String()); len(d["answers"].([]any)) != 2 {
			t.Errorf("sent as %s: %v", name, d["answers"])
		}
	}
	// What isn't a reading gets words, not the person's details.
	for name, c := range map[string][2]string{
		"nothing":            {"", "didn't get what the first step read"},
		"not json":           {"Job Hunt is reading", "didn't get what the first step read"},
		"another shape":      {`{"form":"hello"}`, "didn't get what the first step read"},
		"a slow page":        {`{"v":1,"error":"slow"}`, "took too long to read"},
		"the page's own say": {`{"v":1,"error":"<script>alert(1)</script>"}`, "\\u003c" + "script" + "\\u003e" + "alert(1)"},
		"no form":            {cutForm1(map[string]any{"n": 0}), "No form found on this page"},
		"too much":           {`{"v":1,"pad":"` + strings.Repeat("x", cutMost) + `"}`, "too long for Job Hunt to take from a phone"},
	} {
		w := cutDo(h, "POST", fill, "application/json", c[0])
		if !strings.Contains(w.Body.String(), c[1]) || strings.Contains(w.Body.String(), "sam@example.com") || strings.Contains(w.Body.String(), "const D =") {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String()[max(0, w.Body.Len()-420):])
		}
		if strings.Contains(w.Body.String(), "<script") {
			t.Errorf("%s: the page's words went into the script as they came", name)
		}
		cutSound(t, "the answer to "+name, w.Body.String(), key)
	}
	// A form inside another page: the person is pointed at a hiring system's page, never anywhere else.
	w := cutDo(h, "POST", fill, "application/json", cutForm1(map[string]any{"n": 0, "frames": []string{"https://evil.example/x", "https://job-boards.greenhouse.io/embed/job_app?for=northwind"}}))
	if !strings.Contains(w.Body.String(), "job-boards.greenhouse.io/embed") || strings.Contains(w.Body.String(), "evil.example") {
		t.Errorf("the form in a frame: %.400s", w.Body)
	}
}

func TestTheShortcutNeverGivesOneEmployersLetterToAnother(t *testing.T) {
	s, _ := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)
	id := readyRole(t, s)
	_, fill, _ := makeShortcut(t, h, cookie)
	all := map[string]any{"letter": true, "cv": true, "letter_file": true}
	with := func(over map[string]any) map[string]any {
		for k, v := range all {
			if _, ok := over[k]; !ok {
				over[k] = v
			}
		}
		return cutSaid(t, cutDo(h, "POST", fill, "application/json", cutForm1(over)).Body.String())
	}
	none := func(what string, d map[string]any) {
		t.Helper()
		if d["role"] != nil || len(d["files"].([]any)) != 0 {
			t.Errorf("%s: the form was given a role (%v) and %d files", what, d["role"], len(d["files"].([]any)))
		}
		if d["me"].(map[string]any)["email"] != "sam@example.com" {
			t.Errorf("%s: the person's own details are missing", what)
		}
	}
	// No role opened on this phone, and the address is no role's: only the person's own details.
	none("nothing opened", with(map[string]any{}))
	// The role opened, but the page is another employer's.
	phoneDo(h, "GET", fmt.Sprintf("/api/roles/%d", id), cookie, false)
	none("another employer's page", with(map[string]any{"url": "https://boards.greenhouse.io/contoso/jobs/9", "title": "Job Application for Analyst at Contoso"}))
	// The page names the employer: it is that role's form.
	if d := with(map[string]any{}); d["role"] == nil || len(d["files"].([]any)) != 2 {
		t.Errorf("the opened role's own form: %v, %d files", d["role"], len(d["files"].([]any)))
	}
	// Opened too long ago to count.
	s.phone.mu.Lock()
	for k, l := range s.phone.looked {
		l.at = time.Now().Add(-cutLooked - time.Minute)
		s.phone.looked[k] = l
	}
	s.phone.mu.Unlock()
	none("opened long ago", with(map[string]any{"round": 1}))
	// Another phone opening it doesn't count for this one.
	s.phone.mu.Lock()
	s.phone.looked = map[string]cutLook{"another": {role: id, at: time.Now()}}
	s.phone.mu.Unlock()
	none("opened on another phone", with(map[string]any{"round": 2}))

	// Part of an employer's name is not the employer: Maple Ledger's letter never goes to Maple Grove Foods.
	maple, err := s.E.AddRole("Maple Ledger", "Analyst", "Toronto", "", "", "manual")
	if err != nil {
		t.Fatal(err)
	}
	phoneDo(h, "GET", fmt.Sprintf("/api/roles/%d", maple), cookie, false)
	none("a page whose employer shares one word", with(map[string]any{"url": "https://jobs.lever.co/maplegrove/1/apply", "title": "Apply at Maple Grove Foods"}))
	none("a page that names nobody", with(map[string]any{"url": "https://jobs.lever.co/ml/1/apply", "title": "Apply"}))
	if d := with(map[string]any{"url": "https://jobs.lever.co/ml/1/apply", "title": "Analyst at Maple Ledger Inc."}); d["role"] == nil || d["role"].(map[string]any)["title"] != "Analyst" {
		t.Errorf("the page that names the whole employer: %v", d["role"])
	}
	if d := with(map[string]any{"url": "https://jobs.lever.co/maple-ledger/1/apply", "title": "Apply"}); d["role"] == nil {
		t.Error("the employer's name in the address was not seen")
	}

	// A role whose own address the form is on needs no opening.
	other, err := s.E.AddRole("Fabrikam", "Controller", "Toronto", "https://careers.fabrikam.example/jobs/77", "", "manual")
	if err != nil {
		t.Fatal(err)
	}
	d := with(map[string]any{"url": "https://careers.fabrikam.example/jobs/77?utm=x", "title": "Apply"})
	if r, _ := d["role"].(map[string]any); r == nil || r["title"] != "Controller" {
		t.Errorf("the role whose address this is: %v", d["role"])
	}
	// A role the person said no to is not picked up again.
	if err := s.S.CloseRole(other, "no", ""); err != nil {
		t.Fatal(err)
	}
	none("a role they said no to", with(map[string]any{"url": "https://careers.fabrikam.example/jobs/77", "title": "Apply", "round": 1}))
	if r, _ := s.S.Role(other); r.Closed != "no" {
		t.Errorf("the role was reopened: %q", r.Closed)
	}
}

func TestAShortcutRunAgainGetsTheScriptAlreadyWritten(t *testing.T) {
	s, _ := newServer(t)
	h := s.phoneHandler()
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	cookie := pairPhone(t, s, h)
	_, fill, _ := makeShortcut(t, h, cookie)
	form := cutForm1(nil)
	first := cutDo(h, "POST", fill, "application/json", form).Body.String()
	s.phone.mu.Lock()
	n := len(s.phone.cuts)
	s.phone.mu.Unlock()
	if n != 1 {
		t.Fatalf("%d scripts kept after one form", n)
	}
	if again := cutDo(h, "POST", fill, "application/json", form).Body.String(); again != first {
		t.Error("the same form asked about again got another script")
	}
	s.phone.mu.Lock()
	n = len(s.phone.cuts)
	s.phone.mu.Unlock()
	if n != 1 {
		t.Errorf("%d scripts kept after the same form twice", n)
	}

	// While the answers are being written, a blank line now and then keeps the Shortcut waiting,
	// and the script follows them.
	was := cutBeat
	cutBeat = 2 * time.Millisecond
	defer func() { cutBeat = was }()
	slow := cutForm1(map[string]any{"round": 1})
	sum := sha256.Sum256(append([]byte(s.phoneAccess().Devices[0].ID+"\x000\x00"), slow...))
	job := &cutJob{done: make(chan struct{})}
	s.phone.mu.Lock()
	s.phone.cuts[hex.EncodeToString(sum[:])] = job
	s.phone.mu.Unlock()
	go func() {
		time.Sleep(40 * time.Millisecond)
		s.phone.mu.Lock()
		job.script, job.at = "the script", time.Now()
		s.phone.mu.Unlock()
		close(job.done)
	}()
	got := cutDo(h, "POST", fill, "application/json", slow).Body.String()
	if !strings.HasPrefix(got, "\n\n") || strings.TrimLeft(got, "\n") != "the script" {
		t.Errorf("waiting for the answers gave %q", got)
	}
	// A finished script is kept only for a Shortcut that gave up waiting: a minute on, the same
	// form gets a new one, with what the person has answered in Job Hunt since.
	if err := s.S.SaveAnswer("What is your notice period?", "One month"); err != nil {
		t.Fatal(err)
	}
	if soon := cutDo(h, "POST", fill, "application/json", form).Body.String(); soon != first {
		t.Error("within the minute the same form got another script")
	}
	s.phone.mu.Lock()
	for _, j := range s.phone.cuts {
		j.at = time.Now().Add(-cutKeep - time.Second)
	}
	s.phone.mu.Unlock()
	later := cutSaid(t, cutDo(h, "POST", fill, "application/json", form).Body.String())
	if a := later["answers"].([]any)[0].(map[string]any); a["answer"] != "One month" || a["sure"] != true {
		t.Errorf("a minute on, the answer given in Job Hunt since is not in the script: %v", a)
	}
	s.phone.mu.Lock()
	n = len(s.phone.cuts)
	s.phone.mu.Unlock()
	if n != 1 {
		t.Errorf("%d scripts kept after the old ones ran out", n)
	}
	// How far each run got is in the log, for when "nothing happened" on the phone: never what was sent.
	cutDo(h, "POST", fill, "text/weird; x=1", "hello there")
	log := strings.Join(trace.Tail(400), "\n")
	for _, want := range []string{"step 3 from", "2 questions", "(application/json)", "11 bytes (text/weird) that are not what step 2 reads", "the same answers go back"} {
		if !strings.Contains(log, want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if strings.Contains(log, "notice period") || strings.Contains(log, "hello there") || strings.Contains(log, "/shortcut/") {
		t.Error("the log holds what was sent, or the link")
	}
}
