package engine

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"jobhunt/internal/brain"
	"jobhunt/internal/sources"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// MailSet is how Job Hunt reads the person's inbox. Reading opens the mailbox
// read-only. Anything more is a switch of its own that starts off: saving
// drafts in the mailbox's Drafts folder, labelling mail it matched, looking
// through two years of mail for recruiters, and sending one message when the
// person presses Send on it.
type MailSet struct {
	On       bool   `json:"on"`
	Host     string `json:"host"`
	User     string `json:"user"`
	Pass     string `json:"pass,omitempty"`
	Validity uint32 `json:"validity"`
	LastUID  uint32 `json:"last_uid"`
	LastAt   int64  `json:"last_at"`
	Note     string `json:"note"`
	// Box is the folder last read: "All Mail" where the mail service has one,
	// so a message the person archived is still seen; the inbox otherwise.
	Box string `json:"box,omitempty"`
	// Every is how often the inbox is read, in minutes (10 when 0).
	Every int `json:"every,omitempty"`
	// Google says the inbox is read through the Google sign-in (Settings,
	// Connections) and not with a password kept here.
	Google bool `json:"google,omitempty"`

	Drafts     bool `json:"drafts"`     // save written replies as drafts in the mailbox
	Labels     bool `json:"labels"`     // label matched mail JobHunt/Applied and JobHunt/Recruiters (Gmail)
	Recruiters bool `json:"recruiters"` // look through two years of mail for recruiters
	Send       bool `json:"send"`       // let the person send a message from Job Hunt, one press each
}

// Gmail reports whether the mailbox is Gmail's, where a copy is a label.
func (set MailSet) Gmail() bool {
	h := strings.ToLower(set.Host)
	return strings.Contains(h, "gmail.com") || strings.Contains(h, "googlemail.com")
}

// Often is how often the inbox is read.
func (set MailSet) Often() time.Duration {
	if set.Every < 5 || set.Every > 240 {
		return 10 * time.Minute
	}
	return time.Duration(set.Every) * time.Minute
}

var allMailRe = regexp.MustCompile(`(?i)^\* LIST \(([^)]*)\) (?:"[^"]*"|NIL) (.+)$`)

// wholeBox finds the folder that holds every message, archived or not
// (Gmail's "All Mail"). "" when the service has none.
func wholeBox(c *imapConn) string { return specialBox(c, `\all`) }

// specialBox finds the folder the service marks with a special use, such as
// \all or \drafts. "" when there is none.
func specialBox(c *imapConn, use string) string {
	lines, err := c.cmd(`LIST "" "*"`)
	if err != nil {
		return ""
	}
	for _, l := range lines {
		m := allMailRe.FindStringSubmatch(l.text)
		if m == nil || !hasFlag(m[1], use) {
			continue
		}
		name := strings.TrimSpace(m[2])
		if u, err := strconv.Unquote(name); err == nil {
			name = u
		}
		if name != "" && !strings.ContainsAny(name, "\r\n{") {
			return name
		}
	}
	return ""
}

func (e *Engine) MailSet() MailSet {
	var set MailSet
	e.S.Get("mail", &set)
	if set.Host == "" {
		set.Host = "imap.gmail.com:993"
	}
	return set
}

// SetMail saves the mailbox settings and checks they work.
func (e *Engine) SetMail(ctx context.Context, set MailSet) error {
	old := e.MailSet()
	set.User = strings.TrimSpace(set.User)
	set.Pass = strings.ReplaceAll(strings.TrimSpace(set.Pass), " ", "")
	// The Google sign-in goes on being the way in until a password is typed:
	// the page can change how often and the switches, not whose inbox it is.
	set.Google = old.Google && set.Pass == ""
	if set.Google {
		set.User, set.Host = old.User, old.Host
	}
	if set.Host = strings.TrimSpace(set.Host); set.Host == "" {
		set.Host = "imap.gmail.com:993"
	}
	if !strings.Contains(set.Host, ":") {
		set.Host += ":993"
	}
	if strings.ContainsAny(set.User+set.Host, "\r\n") {
		return errors.New("Write the address on one line.")
	}
	// The saved password goes only where it was saved for: another server or
	// another address asks for its own.
	if set.Pass == "" && set.User == old.User && set.Host == old.Host {
		set.Pass = old.Pass
	}
	if set.User != old.User || set.Host != old.Host {
		set.Validity, set.LastUID = 0, 0
	} else {
		set.Validity, set.LastUID, set.LastAt, set.Box = old.Validity, old.LastUID, old.LastAt, old.Box
	}
	if set.Every == 0 {
		set.Every = old.Every
	}
	set.Note = ""
	if set.On {
		if set.Google && !e.GoogleSet().Mail {
			return errors.New("Sign in with Google first: the button is above.")
		}
		if set.User == "" || set.Pass == "" && !set.Google {
			return errors.New("Sign in with Google above, or enter the address and an app password.")
		}
		c, err := e.openMail(ctx, set)
		if err != nil {
			return err
		}
		c.close()
	}
	if err := e.S.Set("mail", set); err != nil {
		return err
	}
	e.S.Changed("connections")
	if set.On {
		e.Go("mail", "", func(ctx context.Context) error { return e.CheckMail(ctx) })
	}
	if set.On && set.Recruiters && !old.Recruiters {
		e.Go("recruiters", "Looking through your mail for recruiters", func(ctx context.Context) error { return e.ScanRecruiters(ctx) })
	}
	return nil
}

// ---- a very small read-only IMAP client -------------------------------------------------

type imapConn struct {
	c   net.Conn
	r   *bufio.Reader
	tag int
}

type imapLine struct {
	text string
	lits [][]byte
}

var litRe = regexp.MustCompile(`\{(\d+)\}$`)

func (c *imapConn) readLine() (imapLine, error) {
	var out imapLine
	for {
		s, err := c.r.ReadString('\n')
		if err != nil {
			return out, err
		}
		s = strings.TrimRight(s, "\r\n")
		m := litRe.FindStringSubmatch(s)
		if m == nil {
			out.text += s
			return out, nil
		}
		n, _ := strconv.Atoi(m[1])
		if n > 4<<20 {
			return out, errors.New("mail server sent an oversized part")
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(c.r, buf); err != nil {
			return out, err
		}
		out.text += s
		out.lits = append(out.lits, buf)
	}
}

func (c *imapConn) cmd(format string, args ...any) ([]imapLine, error) {
	c.tag++
	tag := fmt.Sprintf("a%d", c.tag)
	c.c.SetDeadline(time.Now().Add(60 * time.Second))
	if _, err := fmt.Fprintf(c.c, tag+" "+format+"\r\n", args...); err != nil {
		return nil, err
	}
	var lines []imapLine
	for {
		l, err := c.readLine()
		if err != nil {
			return lines, err
		}
		if rest, ok := strings.CutPrefix(l.text, tag+" "); ok {
			if strings.HasPrefix(strings.ToUpper(rest), "OK") {
				return lines, nil
			}
			return lines, errors.New(rest)
		}
		lines = append(lines, l)
	}
}

// xoauth2 is what a mail server is told to sign in with a Google access
// token in place of a password (Google's XOAUTH2).
func xoauth2(user, token string) string {
	return base64.StdEncoding.EncodeToString([]byte("user=" + user + "\x01auth=Bearer " + token + "\x01\x01"))
}

// signInWithToken signs in with a Google access token. A refusal comes as a
// line asking for more first; it is answered with an empty line, as the
// server expects, and then the server says no.
func (c *imapConn) signInWithToken(user, token string) error {
	c.tag++
	tag := fmt.Sprintf("a%d", c.tag)
	c.c.SetDeadline(time.Now().Add(60 * time.Second))
	if _, err := fmt.Fprintf(c.c, "%s AUTHENTICATE XOAUTH2 %s\r\n", tag, xoauth2(user, token)); err != nil {
		return err
	}
	for range 50 {
		l, err := c.readLine()
		if err != nil {
			return err
		}
		if strings.HasPrefix(l.text, "+") {
			if _, err := fmt.Fprint(c.c, "\r\n"); err != nil {
				return err
			}
			continue
		}
		if rest, ok := strings.CutPrefix(l.text, tag+" "); ok {
			if strings.HasPrefix(strings.ToUpper(rest), "OK") {
				return nil
			}
			return errors.New("refused")
		}
	}
	return errors.New("the mail server didn't answer the sign-in")
}

func (c *imapConn) close() {
	c.c.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprintf(c.c, "z9 LOGOUT\r\n")
	c.c.Close()
}

func imapQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func (e *Engine) openMail(ctx context.Context, set MailSet) (*imapConn, error) {
	dial := e.mailDial
	if dial == nil {
		dial = func(ctx context.Context, host string) (net.Conn, error) {
			d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 20 * time.Second}}
			return d.DialContext(ctx, "tcp", host)
		}
	}
	nc, err := dial(ctx, set.Host)
	if err != nil {
		return nil, fmt.Errorf("couldn't reach the mail server at %s", set.Host)
	}
	c := &imapConn{c: nc, r: bufio.NewReaderSize(nc, 64<<10)}
	nc.SetDeadline(time.Now().Add(30 * time.Second))
	if _, err := c.readLine(); err != nil {
		nc.Close()
		return nil, errors.New("the mail server didn't answer")
	}
	if set.Google {
		token, err := e.googleAccess(ctx)
		if err != nil {
			nc.Close()
			return nil, err
		}
		if err := c.signInWithToken(set.User, token); err != nil {
			nc.Close()
			return nil, errors.New("Google's mail server refused the sign-in. Press Sign in with Google again under Settings, Connections, and leave the box for mail ticked.")
		}
		return c, nil
	}
	if _, err := c.cmd("LOGIN %s %s", imapQuote(set.User), imapQuote(set.Pass)); err != nil {
		nc.Close()
		return nil, errors.New("the mail server refused the sign-in. It needs an app password, not your normal password. For Gmail, Sign in with Google under Settings, Connections needs no password at all")
	}
	return c, nil
}

var (
	uidRe      = regexp.MustCompile(`\bUID (\d+)`)
	validityRe = regexp.MustCompile(`UIDVALIDITY (\d+)`)
)

// mailSenders are systems that send application mail on employers' behalf.
var mailSenders = []string{"greenhouse.io", "greenhouse-mail.io", "lever.co", "myworkday.com", "workday.com", "smartrecruiters.com", "ashbyhq.com", "icims.com", "taleo.net", "successfactors.com", "jobvite.com", "bamboohr.com", "workable.com", "recruitee.com", "teamtailor.com", "breezy.hr", "oraclecloud.com", "avature.net", "phenompeople.com"}

type mailHead struct {
	uid      uint32
	msgID    string
	fromName string
	fromAddr string
	subject  string
	at       int64
}

func decodeHeader(s string) string {
	dec := new(mime.WordDecoder)
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return s
	}
	return out
}

func parseHead(raw []byte) mailHead {
	var h mailHead
	msg, err := mail.ReadMessage(bytes.NewReader(append(raw, '\r', '\n')))
	if err != nil {
		return h
	}
	h.subject = strings.TrimSpace(decodeHeader(msg.Header.Get("Subject")))
	h.msgID = strings.Trim(strings.TrimSpace(msg.Header.Get("Message-Id")), "<>")
	if a, err := mail.ParseAddress(msg.Header.Get("From")); err == nil {
		h.fromName, h.fromAddr = strings.TrimSpace(a.Name), strings.ToLower(a.Address)
	} else {
		h.fromName = decodeHeader(msg.Header.Get("From"))
	}
	if t, err := msg.Header.Date(); err == nil {
		h.at = t.Unix()
	}
	return h
}

// bodyParts returns a raw message's plain and HTML forms, either of which
// may be empty. The message may be cut short.
func bodyParts(rawMsg []byte) (plain, html string) {
	msg, err := mail.ReadMessage(bytes.NewReader(rawMsg))
	if err != nil {
		return "", ""
	}
	return partText(msg.Header.Get("Content-Type"), msg.Header.Get("Content-Transfer-Encoding"), msg.Body, 0)
}

// bodyText pulls readable text out of a raw message, which may be cut short.
func bodyText(rawMsg []byte) string {
	msg, err := mail.ReadMessage(bytes.NewReader(rawMsg))
	if err != nil {
		return ""
	}
	plain, html := partText(msg.Header.Get("Content-Type"), msg.Header.Get("Content-Transfer-Encoding"), msg.Body, 0)
	if strings.TrimSpace(plain) == "" {
		plain = sources.HTMLToText(html)
	}
	plain = strings.TrimSpace(strings.ReplaceAll(plain, "\r\n", "\n"))
	if len(plain) > 12000 {
		plain = plain[:12000]
	}
	return plain
}

func partText(ctype, enc string, r io.Reader, depth int) (plain, html string) {
	mt, params, err := mime.ParseMediaType(ctype)
	if err != nil {
		mt = "text/plain"
	}
	if strings.HasPrefix(mt, "multipart/") && depth < 4 {
		mr := multipart.NewReader(r, params["boundary"])
		for {
			p, err := mr.NextRawPart()
			if err != nil {
				break
			}
			pl, ht := partText(p.Header.Get("Content-Type"), p.Header.Get("Content-Transfer-Encoding"), p, depth+1)
			if plain == "" {
				plain = pl
			}
			if html == "" {
				html = ht
			}
		}
		return plain, html
	}
	if mt != "text/plain" && mt != "text/html" {
		return "", ""
	}
	switch strings.ToLower(strings.TrimSpace(enc)) {
	case "base64":
		r = base64.NewDecoder(base64.StdEncoding, &skipNewlines{r})
	case "quoted-printable":
		r = quotedprintable.NewReader(r)
	}
	b, _ := io.ReadAll(io.LimitReader(r, 200<<10))
	text := string(b)
	if cs := strings.ToLower(params["charset"]); cs == "iso-8859-1" || cs == "windows-1252" || cs == "latin1" {
		rs := make([]rune, 0, len(b))
		for _, c := range b {
			rs = append(rs, rune(c))
		}
		text = string(rs)
	}
	text = strings.ToValidUTF8(text, "")
	if mt == "text/html" {
		return "", text
	}
	return text, ""
}

type skipNewlines struct{ r io.Reader }

func (s *skipNewlines) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	j := 0
	for i := 0; i < n; i++ {
		if p[i] != '\r' && p[i] != '\n' {
			p[j] = p[i]
			j++
		}
	}
	if j == 0 && n > 0 && err == nil {
		return s.Read(p)
	}
	return j, err
}

// CheckMail looks at what arrived since last time. Only messages that are
// plainly about the search (from an employer the person applied to, from a
// hiring system, from someone they wrote to, or a job alert from a job site)
// are opened; everything else in the inbox is left unread and never leaves
// the computer. Job alerts are read for their postings here, on this
// computer, and are not passed to Claude.
func (e *Engine) CheckMail(ctx context.Context) error {
	set := e.MailSet()
	if !set.On {
		return nil
	}
	e.clearCustomerMail()
	e.readMailLater(ctx)
	was := set
	if e.S.GetInt(mailLookBackKey) == 0 {
		// Once: until 26.12.65 a message that couldn't be read was passed over
		// for good, and while the sign-in to Claude had run out that was every
		// one; until 27.1.2 one older than two days was, after a single failed
		// try. The last two weeks are gone through again; what is on file is
		// not read twice.
		e.S.Set(mailLookBackKey, e.Now().Unix())
		set.LastUID, set.LastAt = 0, 0
		later := e.mailLater()
		for _, id := range e.S.MailsSaying(mailUnreadSummary) {
			if _, ok := later[id]; !ok {
				later[id] = laterMail{}
			}
		}
		e.S.Set(mailLaterKey, later)
	}
	// The first message that could not be read this time: the next check
	// starts there, so it is not passed over for good.
	hold := uint32(0)
	again := func(h mailHead) {
		if hold == 0 || h.uid < hold {
			hold = h.uid
		}
	}
	// keep saves how far this check got, and nothing else: the person may
	// have changed the switches, or the address, while it ran.
	keep := func() {
		if hold > 0 && set.LastUID >= hold {
			set.LastUID = hold - 1
		}
		cur := e.MailSet()
		if cur.User != was.User || cur.Host != was.Host {
			return // another inbox now: how far this one got means nothing to it
		}
		cur.Validity, cur.LastUID, cur.LastAt, cur.Box, cur.Note = set.Validity, set.LastUID, set.LastAt, set.Box, set.Note
		e.S.Set("mail", cur)
	}
	fail := func(err error) error {
		set.Note = err.Error()
		keep()
		e.S.Changed("connections")
		return err
	}
	c, err := e.openMail(ctx, set)
	if err != nil {
		return fail(err)
	}
	defer c.close()
	box := wholeBox(c)
	lines, err := []imapLine(nil), errors.New("none")
	if box != "" {
		lines, err = c.cmd("EXAMINE %s", imapQuote(box))
	}
	if err != nil {
		box = ""
		lines, err = c.cmd("EXAMINE INBOX")
	}
	if err != nil {
		return fail(errors.New("couldn't open the inbox"))
	}
	if box != set.Box {
		// Another folder numbers its messages its own way.
		set.Box, set.LastUID = box, 0
	}
	for _, l := range lines {
		if m := validityRe.FindStringSubmatch(l.text); m != nil {
			v, _ := strconv.ParseUint(m[1], 10, 32)
			if uint32(v) != set.Validity {
				set.Validity, set.LastUID = uint32(v), 0
			}
		}
	}
	now := e.Now()
	labels := e.lateLabels(set)
	since := now.Add(-14 * 24 * time.Hour)
	if set.LastAt > 0 {
		since = time.Unix(set.LastAt, 0).Add(-48 * time.Hour)
	}
	lines, err = c.cmd("UID SEARCH SINCE %s", since.Format("2-Jan-2006"))
	if err != nil {
		return fail(errors.New("couldn't search the inbox"))
	}
	var uids []uint32
	for _, l := range lines {
		if rest, ok := strings.CutPrefix(l.text, "* SEARCH"); ok {
			for _, f := range strings.Fields(rest) {
				if u, err := strconv.ParseUint(f, 10, 32); err == nil && uint32(u) > set.LastUID {
					uids = append(uids, uint32(u))
				}
			}
		}
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	// The oldest first: what is over the most for one check is the next one's.
	more := len(uids) > mailMost
	if more {
		uids = uids[:mailMost]
	}
	var away error // Claude can't be asked: the rest is filed as it came
	taken := 0
	alerts, alertSeen, alertNew := e.alertsOn(), 0, 0
	alertMails := 0
	for start := 0; start < len(uids) && ctx.Err() == nil; start += 50 {
		chunk := uids[start:min(start+50, len(uids))]
		strs := make([]string, len(chunk))
		for i, u := range chunk {
			strs[i] = strconv.FormatUint(uint64(u), 10)
		}
		lines, err := c.cmd("UID FETCH %s (UID BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE MESSAGE-ID)])", strings.Join(strs, ","))
		if err != nil {
			return fail(errors.New("couldn't read the inbox"))
		}
		for _, l := range lines {
			m := uidRe.FindStringSubmatch(l.text)
			if m == nil || len(l.lits) == 0 {
				continue
			}
			u, _ := strconv.ParseUint(m[1], 10, 32)
			h := parseHead(l.lits[0])
			h.uid = uint32(u)
			if h.msgID == "" {
				h.msgID = fmt.Sprintf("uid:%d:%d", set.Validity, h.uid)
			}
			if h.uid > set.LastUID {
				set.LastUID = h.uid
			}
			if e.S.MailSeen(h.msgID) {
				continue
			}
			if strings.EqualFold(h.fromAddr, set.User) {
				continue // the person's own sent mail, when every folder is read
			}
			// A job alert from a job site is a list of postings, not a reply.
			if site := sources.AlertSite(h.fromAddr, h.subject); site != "" && alerts {
				if posts := e.readAlert(c, h, site); len(posts) > 0 {
					seen, added := e.takeAlert(site, posts)
					alertSeen, alertNew, alertMails = alertSeen+seen, alertNew+added, alertMails+1
					// Remembered as seen; its text is not kept.
					e.S.AddMail(store.Mail{MsgID: h.msgID, FromName: h.fromName, FromAddr: h.fromAddr, Subject: h.subject, At: h.at, Kind: "alert", State: "done",
						Summary: fmt.Sprintf("%s from a %s job alert, %d new", countWord(seen, "posting"), sources.AlertName(site), added)})
					continue
				}
			}
			match := e.matchMail(h.fromName, h.fromAddr, h.subject, h.at)
			if !match.relevant {
				continue
			}
			if match.handled {
				if p, err := e.S.Person(match.personID); err == nil && (p.Kind == "recruiter" || p.Kind == "manager") {
					labels[labelRecruiters] = append(labels[labelRecruiters], h.uid)
				}
				continue
			}
			if match.personID == 0 && match.companyID != 0 && customerMail(h.fromName, h.fromAddr, h.subject) {
				continue // from a shop or a bank the person uses, which hires too
			}
			m2 := store.Mail{MsgID: h.msgID, FromName: h.fromName, FromAddr: h.fromAddr, Subject: h.subject, At: h.at, PersonID: match.personID, CompanyID: match.companyID}
			body, err := c.cmd("UID FETCH %d (UID BODY.PEEK[]<0.60000>)", h.uid)
			if err != nil || len(body) == 0 {
				if e.mailUnread(m2, errors.New("the mail service didn't give its text")) {
					again(h)
				}
				continue
			}
			var text string
			var proof mailProof
			for _, bl := range body {
				if len(bl.lits) > 0 {
					text, proof = bodyText(bl.lits[0]), proofOf(bl.lits[0])
				}
			}
			m2.Body = text
			err = away
			if away == nil {
				err = e.takeMail(ctx, m2, proof)
			}
			if err != nil {
				if ctx.Err() != nil {
					// Try these again next time rather than lose them.
					again(h)
					set.Note = ""
					keep()
					return err
				}
				if stopsWork(err) {
					// It may be an interview: the person sees it now, and it is
					// read when Claude can be asked again.
					away = err
					if !e.fileMailUnread(m2, proof, mailPlace{UID: h.uid, Box: set.Box, Validity: set.Validity}) {
						again(h)
					}
					continue
				}
				if e.mailUnread(m2, err) {
					again(h)
				}
				continue
			}
			e.mailRead(h.msgID)
			taken++
			if l := e.labelFor(h.msgID); l != "" {
				labels[l] = append(labels[l], h.uid)
			}
		}
	}
	if set.Labels && set.Gmail() {
		for _, name := range []string{labelApplied, labelRecruiters} {
			copyTo(c, name, labels[name])
		}
	}
	set.Note = ""
	// Only what has come since is looked for next time. One that has to be
	// tried again, or a check that was stopped, leaves the day where it was.
	if !more && hold == 0 && ctx.Err() == nil {
		set.LastAt = now.Unix()
	}
	keep()
	if alertMails > 0 {
		e.setSourceState(srcAlerts, func(s *SourceState) { s.At, s.Seen, s.New = now.Unix(), alertSeen, alertNew })
		e.S.Changed("runs")
		if alertNew > 0 {
			e.S.Log(store.Activity{Kind: "search", Text: fmt.Sprintf("Job-alert e-mails: %s, %d new", countWord(alertSeen, "posting"), alertNew)})
		}
	}
	e.S.Changed("connections")
	if taken > 0 {
		e.S.Log(store.Activity{Kind: "mail", Text: fmt.Sprintf("Read %d new message%s about your search", taken, plural(taken))})
	}
	if set.Recruiters && e.recruiterScanDue() && !e.Busy("recruiters") {
		e.Go("recruiters", "Looking through your mail for recruiters", func(ctx context.Context) error { return e.ScanRecruiters(unasked(ctx)) })
	}
	return nil
}

// mailMost is how many messages one check goes through; only the sender and
// subject of most of them.
const mailMost = 2000

const (
	mailLookBackKey   = "mail:lookback2"
	mailLaterKey      = "mail:later"
	mailUnreadSummary = "Job Hunt couldn't read this message by itself. Open it and see what they say."
	mailAwaySummary   = "Not read yet: Claude can't be asked right now. Open it to see what they say; it is read as soon as Claude is back."
)

// laterMail is what is remembered about a message filed unread, for when
// Claude can be asked about it.
type laterMail struct {
	ReplyTo string `json:"reply_to,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	Tries   int    `json:"tries,omitempty"`
	// Quiet: not shown, for nothing in it is about a job. It is read all the same.
	Quiet bool `json:"quiet,omitempty"`
	// Place is where it is in the inbox, for its label.
	Place mailPlace `json:"place,omitzero"`
}

// mailPlace is a message's number in the inbox. It holds for that folder
// only, and only until the mail service numbers it anew.
type mailPlace struct {
	UID      uint32 `json:"uid,omitempty"`
	Box      string `json:"box,omitempty"`
	Validity uint32 `json:"validity,omitempty"`
	Label    string `json:"label,omitempty"`
}

const mailLabelKey = "mail:label"

// labelLater remembers the label of a message that was read after it was
// filed, when the inbox wasn't open: the next check puts it on.
func (e *Engine) labelLater(msgID string, at mailPlace) {
	if at.Label = e.labelFor(msgID); at.Label == "" || at.UID == 0 || !e.MailSet().Labels {
		return
	}
	var list []mailPlace
	e.S.Get(mailLabelKey, &list)
	e.S.Set(mailLabelKey, append(list, at))
}

// lateLabels are those, for the inbox as it is open now.
func (e *Engine) lateLabels(set MailSet) map[string][]uint32 {
	out := map[string][]uint32{}
	var list []mailPlace
	if e.S.Get(mailLabelKey, &list); len(list) == 0 {
		return out
	}
	e.S.Drop(mailLabelKey)
	for _, at := range list {
		if at.Box == set.Box && at.Validity == set.Validity {
			out[at.Label] = append(out[at.Label], at.UID)
		}
	}
	return out
}

func (e *Engine) mailLater() map[int64]laterMail {
	m := map[int64]laterMail{}
	e.S.Get(mailLaterKey, &m)
	return m
}

// fileMailUnread puts a message under Replies as it came, to be read when
// Claude can be asked. It says whether the message is on file.
func (e *Engine) fileMailUnread(m store.Mail, proof mailProof, at mailPlace) bool {
	m.Kind, m.State, m.Summary = "person", "new", mailAwaySummary
	quiet := quietMail(m)
	if quiet {
		m.Kind, m.State = "other", "done"
	}
	m.Doubts = e.doubts(m, proof)
	id, isNew, err := e.S.AddMail(m)
	if err != nil {
		return false
	}
	if isNew {
		later := e.mailLater()
		later[id] = laterMail{ReplyTo: proof.replyTo, Failed: proof.failed, Quiet: quiet, Place: at}
		e.S.Set(mailLaterKey, later)
		if !quiet {
			e.Say(false, "An employer wrote to you", mailNoticeTitle(m), firstOf(m.Subject, m.Summary), "#/replies")
		}
	}
	return true
}

// readMailLater reads the messages that were filed while Claude couldn't be
// asked, oldest first. One the person has dealt with is left as it is.
func (e *Engine) readMailLater(ctx context.Context) {
	later := e.mailLater()
	ids := slices.Sorted(maps.Keys(later))
	for _, id := range ids {
		m, err := e.S.Mail(id)
		if err != nil || (m.State != "new" && !later[id].Quiet) || (m.Summary != mailAwaySummary && m.Summary != mailUnreadSummary) {
			delete(later, id)
			continue
		}
		l := later[id]
		err = e.takeMail(ctx, m, mailProof{replyTo: l.ReplyTo, failed: l.Failed})
		if err != nil && (stopsWork(err) || ctx.Err() != nil) {
			break
		}
		if l.Tries++; err == nil || l.Tries >= mailTries {
			delete(later, id)
			if err == nil {
				e.labelLater(m.MsgID, l.Place)
			} else if cur, gone := e.S.Mail(id); gone == nil && cur.State == m.State {
				m.Summary = mailUnreadSummary
				e.S.SaveMail(m)
			}
		} else {
			later[id] = l
		}
	}
	if len(ids) > 0 {
		e.S.Set(mailLaterKey, later)
	}
}

// fileMail puts a message that was read on file, in place of its unread copy
// when it had one.
func (e *Engine) fileMail(m store.Mail) (int64, bool, error) {
	if m.ID != 0 {
		return m.ID, true, e.S.RefileMail(m)
	}
	return e.S.AddMail(m)
}

// mailTries is how often a message is tried before it is handed to the person
// as it came.
const mailTries = 3

const mailTriesKey = "mail:tries"

// mailUnread notes that a message about the search could not be read, and
// says whether to try it again at the next check. After the last try it is
// filed under Replies unread, for the person to open: it may be an interview.
func (e *Engine) mailUnread(m store.Mail, why error) (again bool) {
	tries := map[string]int{}
	e.S.Get(mailTriesKey, &tries)
	tries[m.MsgID]++
	n := tries[m.MsgID]
	trace.Log("mail", "a message could not be read, try %d of %d: %v", n, mailTries, why)
	if n < mailTries {
		e.S.Set(mailTriesKey, tries)
		return true
	}
	delete(tries, m.MsgID)
	e.S.Set(mailTriesKey, tries)
	m.Kind, m.State = "person", "new"
	m.Doubts = e.doubts(m, mailProof{})
	m.Summary = mailUnreadSummary
	quiet := quietMail(m)
	if quiet {
		m.Kind, m.State = "other", "done"
	}
	if _, isNew, err := e.S.AddMail(m); err == nil && isNew && !quiet {
		e.Say(false, "An employer wrote to you", mailNoticeTitle(m), firstOf(m.Subject, m.Summary), "#/replies")
	}
	return false
}

// mailRead forgets the earlier tries of a message that was read after all.
func (e *Engine) mailRead(msgID string) {
	tries := map[string]int{}
	if e.S.Get(mailTriesKey, &tries); tries[msgID] > 0 {
		delete(tries, msgID)
		e.S.Set(mailTriesKey, tries)
	}
}

// readAlert opens one job-alert e-mail and reads the postings out of it.
// Nothing in the message is followed or obeyed; see sources.ParseAlert.
func (e *Engine) readAlert(c *imapConn, h mailHead, site string) []sources.Posting {
	body, err := c.cmd("UID FETCH %d (UID BODY.PEEK[]<0.400000>)", h.uid)
	if err != nil {
		return nil
	}
	for _, bl := range body {
		if len(bl.lits) > 0 {
			plain, html := bodyParts(bl.lits[0])
			return sources.ParseAlert(site, html, plain)
		}
	}
	return nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

type mailMatch struct {
	relevant  bool
	handled   bool // dealt with by a rule; nothing more to read
	personID  int64
	companyID int64
}

var (
	acceptedRe = regexp.MustCompile(`(?i)^(.+?) accepted your invitation`)
	messagedRe = regexp.MustCompile(`(?i)^(.+?) (?:sent you a (?:new )?message|replied to your message|just messaged you)`)
)

// matchMail decides, from the envelope alone, whether a message has to do
// with the search. at is when it was sent.
func (e *Engine) matchMail(fromName, fromAddr, subject string, at int64) mailMatch {
	var m mailMatch
	domain := ""
	if i := strings.LastIndexByte(fromAddr, '@'); i >= 0 {
		domain = fromAddr[i+1:]
	}
	people, _ := e.S.People(store.PeopleFilter{})
	// LinkedIn tells you by mail when someone accepts or answers.
	if strings.HasSuffix(domain, "linkedin.com") {
		name := ""
		replied := false
		if x := acceptedRe.FindStringSubmatch(subject); x != nil {
			name = x[1]
		} else if x := messagedRe.FindStringSubmatch(subject); x != nil {
			name, replied = x[1], true
		}
		if name == "" {
			return m
		}
		for _, p := range people {
			if strings.EqualFold(strings.TrimSpace(p.Name), strings.TrimSpace(name)) {
				e.heardFrom(p, replied, at)
				m.relevant, m.handled, m.personID = true, true, p.ID
				return m
			}
		}
		return m
	}
	for _, p := range people {
		if p.Email != "" && strings.EqualFold(p.Email, fromAddr) {
			m.relevant, m.personID, m.companyID = true, p.ID, p.CompanyID
			return m
		}
	}
	hay := " " + store.NormName(fromName+" "+strings.NewReplacer(".", " ", "-", " ").Replace(domain)+" "+subject) + " "
	rows, _ := e.S.Pairs(`SELECT c.name, c.id FROM companies c WHERE EXISTS (SELECT 1 FROM roles r WHERE r.company_id = c.id AND r.stage IN ('found','ready','applied','reply','interview','offer') AND r.closed != 'no')`)
	for _, row := range rows {
		n := store.NormName(row.Label)
		if len(n) >= 3 && strings.Contains(hay, " "+n+" ") {
			m.relevant, m.companyID = true, int64(row.N)
			return m
		}
	}
	for _, d := range mailSenders {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			m.relevant = true
			return m
		}
	}
	// "Thank you for applying": an application the person sent, perhaps for
	// a role Job Hunt never found.
	if receiptRe.MatchString(subject) {
		m.relevant = true
	}
	return m
}

var receiptRe = regexp.MustCompile(`(?i)\b(thank(?:s| you) for (?:applying|your application|your interest in)|application (?:received|confirmation|submitted|has been received)|we(?: have|'ve)? received your application|your application (?:to|for|with|at|has been)|successfully applied)\b`)

// heardFrom records that someone accepted or answered on LinkedIn.
// at is when they did. A message from before the note was sent is no answer to it
// (an hour is allowed for: a note can be marked as sent some time after it was).
func (e *Engine) heardFrom(p store.Person, replied bool, at int64) {
	if n, err := e.S.LatestNote(p.ID); err == nil && n.State == "sent" && replied {
		if at > 0 && n.SentAt > at+3600 {
			return
		}
		e.S.NoteReplied(n.ID)
		e.S.Log(store.Activity{Kind: "reply", PersonID: p.ID, CompanyID: p.CompanyID, Text: p.Name + " answered your note"})
		return
	}
	if p.KnowsYouAt == 0 {
		p.KnowsYouAt = e.Now().Unix()
		if p.State == "new" {
			p.State = "active"
		}
		e.S.SavePerson(p)
		e.S.Log(store.Activity{Kind: "reply", PersonID: p.ID, CompanyID: p.CompanyID, Text: p.Name + " accepted your invitation"})
	}
}

// takeMail reads one message, files it, and moves the role it is about.
func (e *Engine) takeMail(ctx context.Context, m store.Mail, proof mailProof) error {
	var refs []brain.RoleRef
	hay := " " + store.NormName(m.FromName+" "+m.Subject+" "+clipText(m.Body, 1500)) + " "
	named := func(r store.Role) bool {
		n := store.NormName(r.Company)
		return r.CompanyID == m.CompanyID && m.CompanyID != 0 || len(n) >= 3 && strings.Contains(hay, " "+n+" ")
	}
	// Every application at an employer the message names, however old, and
	// the ones closed because no answer came: this may be the answer.
	sent := []string{"applied", "reply", "interview", "offer"}
	var roles []store.Role
	have := map[int64]bool{}
	take := func(list []store.Role, most int, fits func(store.Role) bool) {
		for _, r := range list {
			if most > 0 && !have[r.ID] && fits(r) {
				roles, have[r.ID] = append(roles, r), true
				most--
			}
		}
	}
	every := func(store.Role) bool { return true }
	apps, _, _ := e.S.Roles(store.RoleFilter{Stages: sent, Closed: []string{"", "expired"}, Sort: "stage"})
	take(apps, 40, named)
	open, _, _ := e.S.Roles(store.RoleFilter{Stages: sent, Sort: "stage", Limit: 80})
	take(open, 80, every)
	ready, _, _ := e.S.Roles(store.RoleFilter{Stages: []string{"ready"}, Sort: "stage", Limit: 80})
	take(ready, max(80-len(roles), 0), every)
	// A confirmation can be for a role the person applied to before Job Hunt
	// prepared anything: the roles it kept at the employers the message names.
	found, _, _ := e.S.Roles(store.RoleFilter{Stages: []string{"found", "ready"}, Sort: "age", Limit: 500})
	take(found, 25, named)
	for _, r := range roles {
		ref := brain.RoleRef{ID: r.ID, Company: r.Company, Title: r.Title, Stage: r.Stage}
		if r.CompanyID == m.CompanyID {
			refs = append([]brain.RoleRef{ref}, refs...)
		} else {
			refs = append(refs, ref)
		}
	}
	reading, err := e.brain.ReadMail(ctx, e.Person(), brain.Mail{From: strings.TrimSpace(m.FromName + " <" + m.FromAddr + ">"), Subject: m.Subject, Body: m.Body, Came: cameOn(m.At, e.Now().Location())}, refs)
	if err != nil {
		return err
	}
	seen := false
	if m.ID != 0 {
		// It was on file already, and the person can have dealt with it meanwhile.
		cur, err := e.S.Mail(m.ID)
		if err != nil {
			return nil // removed
		}
		seen = m.State == "new" && cur.State != "new"
	}
	// No reply is written here: the person asks for one when they want it.
	m.Kind, m.Summary, m.Next, m.RoleID = reading.Kind, reading.Summary, reading.Next, reading.RoleID
	if m.PersonID != 0 && (m.Kind == "other" || m.Kind == "question") {
		m.Kind = "person"
	}
	if m.Kind == "other" && m.RoleID == 0 && m.PersonID == 0 {
		// Not about the search after all (a newsletter from an employer, say).
		// Remember only that it was seen.
		m.Body, m.State = "", "done"
		_, _, err := e.fileMail(m)
		return err
	}
	switch m.Kind {
	case "receipt", "rejection", "other":
		m.State = "done"
	default:
		m.State = "new"
	}
	m.Doubts = e.doubts(m, proof)
	if isStop(m.Doubts) {
		m.State = "new" // whatever it says it is, the person looks at it
		m.Next = doubtNext
	}
	if seen {
		m.State = "done"
	}
	id, isNew, err := e.fileMail(m)
	if err != nil || !isNew {
		return err
	}
	if isStop(m.Doubts) {
		// It may not be from whom it says: no role moves, nothing is booked and nobody is marked as answered.
		e.S.Log(store.Activity{Kind: "mail", CompanyID: m.CompanyID, Text: "Look twice at a message from " + firstOf(m.FromName, m.FromAddr)})
		e.Say(false, "A message to be careful with", firstOf(m.FromName, m.FromAddr)+" may not be who they say", m.Doubts[0].Text, "#/replies")
		return nil
	}
	if m.PersonID != 0 {
		if p, err := e.S.Person(m.PersonID); err == nil {
			e.heardFrom(p, true, m.At)
		}
	}
	if m.RoleID == 0 && m.Kind == "receipt" {
		// They confirm an application Job Hunt knew nothing about: keep it,
		// so it is counted, followed up and matched to what they write next.
		if rid := e.appliedElsewhere(reading.Company, reading.Title, m.At); rid != 0 {
			m.RoleID = rid
			e.S.MailRole(id, rid)
		}
	}
	if m.RoleID == 0 {
		return nil
	}
	r, err := e.S.Role(m.RoleID)
	if err != nil {
		return nil
	}
	if r.Closed == "no" {
		return nil // the person said no to this one; mail does not bring it back
	}
	act := store.Activity{Kind: "mail", RoleID: r.ID, CompanyID: r.CompanyID, Text: firstOf(m.Summary, "They wrote to you")}
	switch m.Kind {
	case "receipt":
		if stageOrder(r.Stage) < stageOrder("applied") {
			if r.Closed != "" {
				e.S.Reopen(r.ID) // set aside by the program, but the person applied
			}
			e.markApplied(r.ID, "(their confirmation arrived by mail)", m.At)
		}
	case "interview", "assessment":
		e.S.Advance(r.ID, "interview")
		if m.Kind == "interview" {
			e.bookFromMail(r, reading.When, reading.Zone, reading.Link)
		}
	case "offer":
		e.S.Advance(r.ID, "offer")
	case "question":
		e.S.Advance(r.ID, "reply")
	case "rejection":
		if stageOrder(r.Stage) >= stageOrder("applied") {
			e.S.CloseRole(r.ID, "rejected", "They said no by mail on "+time.Unix(m.At, 0).Format("2 January"))
		}
	}
	e.S.Log(act)
	if m.State == "new" {
		plain := map[string]string{"interview": "An interview request", "assessment": "An assessment to do", "offer": "An offer"}[m.Kind]
		e.Say(plain != "", firstOf(plain, "An employer wrote to you"), r.Company+" wrote to you", firstOf(m.Summary, m.Subject), "#/replies")
	}
	return nil
}

// cameOn is the day a message was sent, as it is told to Claude: "Thursday" in
// it means the Thursday after that day, and it may be read days later.
func cameOn(at int64, loc *time.Location) string {
	if at <= 0 {
		return ""
	}
	return time.Unix(at, 0).In(loc).Format("Monday 2 January 2006, 15:04")
}

// bookFromMail puts a confirmed interview into Interviews, with prep, when
// the message fixes one moment for it. The moment and the link come from
// mail, so both are checked; an entry already there is left alone.
func (e *Engine) bookFromMail(r store.Role, when, zone, link string) {
	when = strings.TrimSpace(when)
	if when == "" {
		return
	}
	here := e.Now().Location()
	loc := zoneNamed(zone)
	named := loc != nil
	if !named {
		loc = here
	}
	var at time.Time
	var err error
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", time.RFC3339, "2006-01-02 15:04"} {
		if at, err = time.ParseInLocation(layout, when, loc); err == nil {
			named = named || layout == time.RFC3339
			break
		}
	}
	said := at.Format("15:04")
	at = at.In(here)
	now := e.Now()
	if err != nil || at.Before(now) || at.After(now.AddDate(0, 0, 120)) {
		return
	}
	talks, _ := e.S.TalksForRole(r.ID)
	for _, t := range talks {
		if d := t.At - at.Unix(); d > -6*3600 && d < 6*3600 {
			return
		}
	}
	id, err := e.AddTalk(store.Talk{Kind: "interview", RoleID: r.ID, Title: "Interview", At: at.Unix(), Minutes: e.TalkSet().Minutes, Link: safeURL(link)})
	if err != nil {
		return
	}
	e.S.Log(store.Activity{Kind: "talk", RoleID: r.ID, CompanyID: r.CompanyID, Text: "Added to Interviews from their message: " + at.Format("Monday 2 January, 15:04")})
	check := "Check the time against the message"
	switch {
	case !named:
		check = "The message names no time zone, so the time was taken as yours. Check it with them"
	case said != at.Format("15:04"):
		check = "The message says " + said + " in its own time zone, which is " + at.Format("15:04") + " for you. Check it against the message"
	}
	e.Say(true, "An interview is booked", "Interview with "+r.Company+" on "+at.Format("Monday 2 January")+" at "+at.Format("15:04"), "It is in Interviews, taken from their message. "+check+"; your prep pack is being written.", fmt.Sprintf("#/interviews/%d", id))
}

// appliedElsewhere records an application the person made that Job Hunt had
// no role for. It never touches a role the person said no to.
func (e *Engine) appliedElsewhere(company, title string, at int64) int64 {
	company, title = clipText(strings.TrimSpace(company), 80), clipText(strings.TrimSpace(title), 120)
	if company == "" || title == "" || strings.ContainsAny(company+title, "<>\n") {
		return 0
	}
	c, _, err := e.S.UpsertCompany(store.Company{Name: company, State: "suggested", Source: "mail"})
	if err != nil {
		return 0
	}
	if id, closed, dup := e.S.SimilarRole(c.ID, title, ""); dup {
		if closed == "no" {
			return 0
		}
		return id
	}
	id, err := e.S.AddRole(store.Role{CompanyID: c.ID, Key: "mail:" + store.NormName(company) + ":" + strings.ToLower(title), Source: "mail", Title: title, Applicants: -1, Stage: "found", FirstSeenAt: at})
	if err != nil {
		return 0
	}
	e.S.Log(store.Activity{Kind: "added", RoleID: id, CompanyID: c.ID, Text: "Added from their confirmation e-mail: you applied to this one yourself"})
	return id
}

func clipText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func stageOrder(st string) int {
	for i, s := range store.Stages {
		if s == st {
			return i
		}
	}
	return -1
}

var fromLineRe = regexp.MustCompile(`(?im)^from:\s*(.+)$`)
var subjLineRe = regexp.MustCompile(`(?im)^subject:\s*(.+)$`)

// PasteMail takes in a message the person pasted, for those who would rather
// not connect their inbox.
func (e *Engine) PasteMail(ctx context.Context, from, subject, body string, roleID int64) (int64, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return 0, errors.New("paste the message first")
	}
	if from == "" {
		if x := fromLineRe.FindStringSubmatch(body); x != nil {
			from = strings.TrimSpace(x[1])
		}
	}
	if subject == "" {
		if x := subjLineRe.FindStringSubmatch(body); x != nil {
			subject = strings.TrimSpace(x[1])
		}
	}
	sum := sha256.Sum256([]byte(body))
	m := store.Mail{MsgID: "paste:" + hex.EncodeToString(sum[:8]), Subject: subject, Body: body, At: e.Now().Unix()}
	if a, err := mail.ParseAddress(from); err == nil {
		m.FromName, m.FromAddr = a.Name, strings.ToLower(a.Address)
	} else {
		m.FromName = from
	}
	if roleID != 0 {
		if r, err := e.S.Role(roleID); err == nil {
			m.CompanyID = r.CompanyID
		}
	} else {
		m.CompanyID = e.matchMail(m.FromName, m.FromAddr, m.Subject, m.At).companyID
	}
	if e.S.MailSeen(m.MsgID) {
		return 0, errors.New("that message is already here")
	}
	if err := e.takeMail(ctx, m, mailProof{}); err != nil {
		return 0, err
	}
	var id int64
	if list, _, _ := e.S.Mails(store.MailFilter{Limit: 5}); len(list) > 0 {
		for _, x := range list {
			if x.MsgID == m.MsgID {
				id = x.ID
			}
		}
	}
	return id, nil
}
