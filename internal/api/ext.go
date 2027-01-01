package api

import (
	"context"
	"encoding/json"
	"jobhunt/internal/sources"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/cv"
	"jobhunt/internal/engine"
	"jobhunt/internal/store"
)

var jobIDRe = regexp.MustCompile(`/jobs/view/(?:[^/?#]*-)?(\d{6,})`)

var (
	// What sites add to a link to see where a visit came from: it names no job.
	trackRe = regexp.MustCompile(`(?i)^(utm_.*|gh_src|gclid|fbclid|msclkid|trk.*|tracking_?id|ref|ref_?id|refer+er|src|source|from|lang|locale|hl|vjs|tk|advn|adid|xkcb|iis|iisn|lever-(source|origin|via).*)$`)
	// What a site calls the number of a job in a link.
	jobParamRe  = regexp.MustCompile(`(?i)^(jk|vjk|jid|gh_jid|rid|id|token|job|req)$|job_?id|jobreq|req_?id|reqno|requisition|vacancy|posting_?id|position_?id|opening`)
	indeedJobRe = regexp.MustCompile(`^[0-9a-f]{8,32}$`)
	jobNumRe    = regexp.MustCompile(`^\d{6,}$`)
)

// sameJobLink says whether two links with the same site and path are the same
// job. Many sites keep the job's number after the "?", so that has to agree;
// sure says that a number did. One that is in the link's path as well is said already.
func sameJobLink(u, w *url.URL) (same, sure bool) {
	clean := func(u *url.URL) map[string]string {
		out := map[string]string{}
		for k, v := range u.Query() {
			if len(v) > 0 && v[0] != "" && !trackRe.MatchString(k) && !(len(v[0]) >= 4 && strings.Contains(u.Path, v[0])) {
				out[strings.ToLower(k)] = v[0]
			}
		}
		return out
	}
	x, y := clean(u), clean(w)
	for k, v := range x {
		if w, ok := y[k]; ok && !strings.EqualFold(v, w) || !ok && jobParamRe.MatchString(k) {
			return false, false
		}
		sure = sure || jobParamRe.MatchString(k)
	}
	for k := range y {
		if _, ok := x[k]; !ok && jobParamRe.MatchString(k) {
			return false, false
		}
	}
	return true, sure
}

// roleByURL finds the role a browser tab is showing. When the link could be
// more than one job it answers none: what is done next (attach the CV, mark
// as applied) must never land on another role.
func (s *Server) roleByURL(raw string) (store.Role, bool) {
	none := store.Role{}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return none, false
	}
	one := func(id int64) (store.Role, bool) {
		r, err := s.S.Role(id)
		return r, err == nil
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, "linkedin.") {
		id := ""
		if m := jobIDRe.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		} else if c := u.Query().Get("currentJobId"); jobNumRe.MatchString(c) && strings.HasPrefix(u.Path, "/jobs") {
			id = c // a job open beside a list of them
		}
		if id != "" {
			rows, _ := s.S.Pairs(`SELECT '', id FROM roles WHERE key LIKE ? OR url LIKE ? ORDER BY id DESC LIMIT 1`, "%:"+id, "%/"+id+"%")
			if len(rows) == 0 {
				rows, _ = s.S.Pairs(`SELECT '', id FROM roles WHERE url LIKE ? OR apply_url LIKE ? ORDER BY id DESC LIMIT 1`, "%linkedin.%-"+id+"%", "%linkedin.%-"+id+"%")
			}
			if len(rows) == 0 {
				return none, false
			}
			return one(int64(rows[0].N))
		}
	}
	if strings.HasPrefix(host, "indeed.") || strings.Contains(host, ".indeed.") {
		// One job has the same number on every country's Indeed.
		if jk := strings.ToLower(u.Query().Get("jk")); indeedJobRe.MatchString(jk) {
			rows, _ := s.S.Pairs(`SELECT '', id FROM roles WHERE url LIKE ? OR apply_url LIKE ? ORDER BY id DESC LIMIT 1`, "%indeed.%jk="+jk+"%", "%indeed.%jk="+jk+"%")
			if len(rows) == 0 {
				return none, false
			}
			return one(int64(rows[0].N))
		}
	}
	base := u.Scheme + "://" + u.Host + strings.TrimRight(u.Path, "/")
	plain := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	like := plain.Replace(base) + "%"
	// A letter such as é is kept the way the site wrote it, as itself or as %C3%A9.
	coded := plain.Replace(u.Scheme+"://"+u.Host+strings.TrimRight(u.EscapedPath(), "/")) + "%"
	rows, _ := s.S.Pairs(`SELECT url, id FROM roles WHERE url LIKE ? ESCAPE '\' OR url LIKE ? ESCAPE '\' UNION ALL SELECT apply_url, id FROM roles WHERE apply_url LIKE ? ESCAPE '\' OR apply_url LIKE ? ESCAPE '\' ORDER BY id DESC`, like, coded, like, coded)
	var maybe []store.Role
	certain := false
	for _, x := range rows {
		v, err := url.Parse(x.Label)
		if err != nil || !strings.EqualFold(v.Host, u.Host) || strings.TrimRight(v.Path, "/") != strings.TrimRight(u.Path, "/") {
			continue
		}
		same, sure := sameJobLink(u, v)
		if !same {
			continue
		}
		r, err := s.S.Role(int64(x.N))
		if err != nil {
			continue
		}
		if sure && !certain {
			maybe, certain = nil, true // what only might be it no longer counts
		}
		if sure == certain {
			maybe = append(maybe, r)
		}
	}
	// Several jobs on one address (an employer's careers page), or under one
	// number that is the page's own, can't be told apart.
	for _, r := range maybe {
		if r.CompanyID != maybe[0].CompanyID || !store.SameTitle(r.Title, r.Location, maybe[0].Title, maybe[0].Location) {
			return none, false
		}
	}
	if len(maybe) == 0 {
		return none, false
	}
	return maybe[0], true
}

// extMe is what a form asks about the person: their contact details and
// their history, taken from the CV.
func (s *Server) extMe() map[string]any {
	p := s.S.Profile()
	out := map[string]any{"name": p.Name, "city": p.City, "country": p.Country, "home": p.Home, "pay_floor": p.PayFloor, "pay_unit": p.PayUnit}
	if cvs, _ := s.S.CVs(); len(cvs) > 0 {
		var m cv.CV
		if json.Unmarshal(cvs[0].Model, &m) == nil {
			out["email"], out["phone"], out["location"], out["links"] = m.Contact.Email, m.Contact.Phone, m.Contact.Location, m.Contact.Links
			out["work"], out["education"], out["skills"] = extHistory(m)
		}
	}
	return out
}

type extRole struct {
	store.Role
	HasCV     bool   `json:"has_cv"`
	HasLetter bool   `json:"has_letter"`
	Letter    string `json:"letter,omitempty"`
	Summary   string `json:"summary,omitempty"`
	Preparing bool   `json:"preparing"`
	// PDFGap: a PDF made here could not show every letter in these
	// documents, so the Word files are the ones to attach.
	PDFGap bool `json:"pdf_gap"`
}

func (s *Server) extRole(r store.Role) extRole {
	out := extRole{Role: r, Preparing: s.E.Preparing(r.ID)}
	out.Description = ""
	var rd brain.Reading
	if json.Unmarshal(r.Reading, &rd) == nil {
		out.Summary = rd.Summary
	}
	out.Reading = nil
	docs, _ := s.S.Docs(r.ID)
	for _, d := range docs {
		switch d.Kind {
		case "cv":
			out.HasCV = true
		case "letter":
			out.HasLetter = true
			var l struct {
				Text string `json:"text"`
			}
			json.Unmarshal(d.Body, &l)
			out.Letter = strings.ReplaceAll(l.Text, "**", "") // bold marks are for the file, not a form box
		}
	}
	if out.HasCV {
		out.PDFGap = s.E.PDFGap(r.ID)
	}
	return out
}

// extEntry is one job or school from the CV, as a form asks for it again.
type extEntry struct {
	Title    string `json:"title"`
	Org      string `json:"org"`
	Dates    string `json:"dates"`
	Location string `json:"location"`
	Text     string `json:"text,omitempty"`
}

// extHistory lists the CV's jobs, schools and skills one by one.
func extHistory(m cv.CV) (work, schools []extEntry, skills []string) {
	work, schools, skills = []extEntry{}, []extEntry{}, []string{}
	for _, sec := range m.Sections {
		for _, it := range sec.Items {
			switch sec.Kind {
			case "experience":
				text := it.Text
				for _, b := range it.Bullets {
					text += "\n• " + b
				}
				text = strings.TrimSpace(text)
				// An item with no title and no employer is the rest of the job above it.
				if n := len(work); n > 0 && it.Heading == "" && it.Org == "" {
					last := &work[n-1]
					last.Text = strings.TrimSpace(last.Text + "\n" + text)
					if last.Dates == "" {
						last.Dates = it.Dates
					}
					continue
				}
				work = append(work, extEntry{Title: it.Heading, Org: it.Org, Dates: it.Dates, Location: it.Location, Text: text})
			case "education":
				if n := len(schools); n > 0 && it.Heading == "" && it.Org == "" {
					if schools[n-1].Dates == "" {
						schools[n-1].Dates = it.Dates
					}
					continue
				}
				schools = append(schools, extEntry{Title: it.Heading, Org: it.Org, Dates: it.Dates, Location: it.Location})
			case "skills":
				for _, line := range append([]string{it.Heading, it.Text}, it.Bullets...) {
					if i := strings.Index(line, ":"); i >= 0 && i < 40 {
						line = line[i+1:]
					}
					for _, w := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ';' || r == '•' || r == '|' }) {
						if w = strings.TrimSpace(w); w != "" && len(w) <= 60 && len(skills) < 40 {
							skills = append(skills, w)
						}
					}
				}
			}
		}
	}
	return work, schools, skills
}

// neverKept names the questions whose answers are never remembered.
var neverKept = regexp.MustCompile(`(?i)passwor|passcode|\bpin\b|social (security|insurance)|\bssn\b|\bsin\b|national (id|insurance)|passport|driver'?s? licen[cs]e|\bbank|\biban\b|routing|account (number|no)|sort code|card (number|no)|credit card|debit card|\bcvv\b|\bcvc\b|date of birth|birth ?(date|day)|\bdob\b`)

// extRoutes are the only things the browser extension can reach.
func (s *Server) extRoutes(h func(string, handler)) {
	e, st := s.E, s.S

	h("POST /api/ext/hello", func(w http.ResponseWriter, r *http.Request) (any, error) {
		p := st.Profile()
		return map[string]any{"ok": true, "name": p.Name, "ready": st.ReadyNow(e.Now().Unix()), "version": Version, "ext_version": extVersion()}, nil
	})
	// A link in the side panel to one of Job Hunt's pages: its own window comes forward on it.
	h("POST /api/ext/open", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Page string `json:"page"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if s.Show == nil || !windowPage.MatchString(in.Page) {
			return nil, &apiError{404, "Open Job Hunt from the Start menu."}
		}
		s.Show(in.Page)
		return nil, nil
	})
	// The roles ready to apply to, most urgent first.
	h("GET /api/ext/next", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var out []extRole
		for _, c := range e.Today().Cards {
			if c.Kind != "apply" {
				continue
			}
			if role, err := st.Role(c.RoleID); err == nil {
				out = append(out, s.extRole(role))
			}
		}
		return map[string]any{"roles": out}, nil
	})
	// What Job Hunt knows about the page the person is looking at.
	h("GET /api/ext/role", func(w http.ResponseWriter, r *http.Request) (any, error) {
		role, ok := s.roleByURL(r.URL.Query().Get("url"))
		if !ok {
			return map[string]any{"known": false}, nil
		}
		return map[string]any{"known": true, "role": s.extRole(role)}, nil
	})
	h("GET /api/ext/role/{id}", func(w http.ResponseWriter, r *http.Request) (any, error) {
		role, err := st.Role(idOf(r))
		if err != nil {
			return nil, err
		}
		return map[string]any{"known": true, "role": s.extRole(role)}, nil
	})
	// The person sends a posting they are looking at.
	h("POST /api/ext/posting", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Company, Title, Location, URL, Description string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		in.Description = clipRunes(in.Description, 60000)
		id, err := e.AddRole(in.Company, in.Title, in.Location, safeLink(in.URL), in.Description, "extension")
		return map[string]int64{"id": id}, err
	})
	// The jobs on an Indeed search page the person has open. With ask, only
	// which of them Job Hunt wants the text of; without, they are kept.
	h("POST /api/ext/indeed", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Jobs []engine.PageJob `json:"jobs"`
			Ask  bool             `json:"ask"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if in.Ask {
			return map[string]any{"want": e.IndeedPageWants(in.Jobs)}, nil
		}
		seen, added := e.TakeIndeedPage(in.Jobs)
		return map[string]int{"seen": seen, "added": added}, nil
	})
	h("POST /api/ext/role/{id}/prepare", func(w http.ResponseWriter, r *http.Request) (any, error) {
		id := idOf(r)
		if _, err := st.Role(id); err != nil {
			return nil, err
		}
		e.Go("prepare:"+r.PathValue("id"), "Preparing your documents", func(ctx context.Context) error { return e.Prepare(ctx, id) })
		return nil, nil
	})
	h("GET /api/ext/role/{id}/cv.docx", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.CVFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	h("GET /api/ext/role/{id}/letter.docx", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.LetterFile(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	// The same two as PDFs: most application forms prefer one.
	h("GET /api/ext/role/{id}/cv.pdf", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.CVPDF(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	h("GET /api/ext/role/{id}/letter.pdf", func(w http.ResponseWriter, r *http.Request) (any, error) {
		f, err := e.LetterPDF(idOf(r))
		return sendFile(w, f.Name, f.Data, err)
	})
	// Answers for the questions on an application form. The extension types
	// them in; the person reads the form and presses Submit themselves.
	h("POST /api/ext/answers", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Role      int64      `json:"role"`
			Questions []string   `json:"questions"`
			Options   [][]string `json:"options"` // each question's choices, where it has them
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		ans, err := e.FormAnswers(ctx, in.Role, in.Questions, in.Options)
		return map[string]any{"answers": ans}, err
	})
	// The contact details a form asks for, taken from the CV.
	h("GET /api/ext/me", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return s.extMe(), nil
	})
	// An answer the person typed into a form themselves, kept when they say
	// so in the panel. Never a password, an identity or bank number, a date
	// of birth, or a long piece of writing.
	h("POST /api/ext/answer", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Question, Answer string
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		q, a := strings.TrimSpace(in.Question), strings.TrimSpace(in.Answer)
		if q == "" || a == "" || len(q) > 400 {
			return nil, bad("There is no question and answer to keep.")
		}
		if len([]rune(a)) > 300 || neverKept.MatchString(q) {
			return nil, bad("Job Hunt doesn't keep that kind of answer.")
		}
		return nil, st.SaveAnswer(q, a)
	})
	// The count LinkedIn shows the person signed in, read off the posting they
	// are looking at: it is exact under 100, where the public page says only
	// "Be among the first 25".
	h("POST /api/ext/role/{id}/applicants", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct{ Text string }
		if err := read(r, &in); err != nil {
			return nil, err
		}
		n, ok := sources.ParseApplicants(clipRunes(in.Text, 120))
		if !ok {
			return nil, bad("That doesn't say how many have applied.")
		}
		if _, err := st.Role(idOf(r)); err != nil {
			return nil, err
		}
		st.SetApplicants(idOf(r), n)
		return map[string]int{"applicants": n}, nil
	})
	h("POST /api/ext/role/{id}/applied", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.MarkApplied(idOf(r), "")
	})
	h("POST /api/ext/role/{id}/no", func(w http.ResponseWriter, r *http.Request) (any, error) {
		return nil, e.NotInterested(idOf(r), "")
	})
	// A profile the person is looking at becomes a person, with a note drafted.
	h("POST /api/ext/person", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Name, Title, Company, URL, Kind string
			Draft                           bool
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		id, err := e.AddPerson(store.Person{Name: in.Name, Title: in.Title, URL: safeLink(in.URL), Kind: in.Kind, Source: "extension"}, in.Company)
		if err != nil {
			return nil, err
		}
		out := map[string]any{"id": id}
		if in.Draft {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			n, err := e.DraftNote(ctx, id, "", "linkedin", 0)
			if err != nil {
				return nil, err
			}
			out["note"] = n
		} else if n, err := st.LatestNote(id); err == nil {
			out["note"] = n
		}
		return out, nil
	})
	// The people a LinkedIn posting names under "Meet the hiring team", read
	// off the page when the person pressed the button, added to People.
	h("POST /api/ext/role/{id}/team", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			People []engine.TeamMember `json:"people"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if len(in.People) == 0 {
			return nil, bad("No one to add.")
		}
		n, err := e.AddHiringTeam(idOf(r), in.People)
		return map[string]int{"added": n}, err
	})
	h("POST /api/ext/note/{id}/sent", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, e.NoteSent(idOf(r)) })
	// Posts the side panel read on LinkedIn: those that read like hiring
	// become leads. "chosen": the person picked this one post themselves.
	h("POST /api/ext/leads", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Posts  []engine.LeadPost `json:"posts"`
			Chosen bool              `json:"chosen"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if len(in.Posts) > 50 {
			in.Posts = in.Posts[:50]
		}
		return e.AddLeadPosts(in.Posts, in.Chosen && len(in.Posts) == 1)
	})
}
