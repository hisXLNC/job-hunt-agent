package store

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Mail is a message that arrived for the person and has to do with the
// search. Job Hunt reads mail; it sends one only when the person presses Send on it.
//
// Kinds: interview, assessment, question, offer, rejection, receipt, person,
// other. States: "new" (needs the person), "done".
type Mail struct {
	ID        int64  `json:"id"`
	MsgID     string `json:"msg_id"`
	FromName  string `json:"from_name"`
	FromAddr  string `json:"from_addr"`
	Subject   string `json:"subject"`
	At        int64  `json:"at"`
	Body      string `json:"body,omitempty"`
	RoleID    int64  `json:"role_id"`
	CompanyID int64  `json:"company_id"`
	PersonID  int64  `json:"person_id"`
	Kind      string `json:"kind"`
	Summary   string `json:"summary"`
	Next      string `json:"next"`
	Draft     string `json:"draft"`
	State     string `json:"state"`
	CreatedAt int64  `json:"created_at"`

	Role    string `json:"role,omitempty"`
	Company string `json:"company,omitempty"`

	Doubts []Doubt `json:"doubts,omitempty"` // the worst first
}

// Doubt is one odd thing about a message.
type Doubt struct {
	Level string `json:"level"` // "stop" or "check"
	Text  string `json:"text"`
}

func doubtsText(ds []Doubt) string {
	if len(ds) == 0 {
		return ""
	}
	b, _ := json.Marshal(ds)
	return string(b)
}

// MailDoubts keeps what is odd about a message.
func (s *Store) MailDoubts(id int64, ds []Doubt) error {
	_, err := s.db.Exec(`UPDATE mails SET doubts = ? WHERE id = ?`, doubtsText(ds), id)
	s.Changed("mail")
	return err
}

// MailSeen reports whether a message was already taken in.
func (s *Store) MailSeen(msgID string) bool {
	if s.Count(`SELECT COUNT(*) FROM mails WHERE msg_id = ?`, msgID) > 0 {
		return true
	}
	if strings.HasPrefix(msgID, "paste:") {
		return false // no inbox brings it back: pasted again, it is wanted again
	}
	var gone []string
	s.Get(mailGoneKey, &gone)
	return slices.Contains(gone, msgID)
}

// mailGoneKey lists the messages the person removed here, so that a second
// look through the inbox doesn't bring them back.
const mailGoneKey = "mail:gone"

// AddMail records a message once.
func (s *Store) AddMail(m Mail) (int64, bool, error) {
	if m.State == "" {
		m.State = "new"
	}
	if m.At == 0 {
		m.At = s.now()
	}
	res, err := s.db.Exec(`INSERT INTO mails(msg_id, from_name, from_addr, subject, at, body, role_id, company_id, person_id, kind, summary, next, draft, state, created_at, doubts)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(msg_id) DO NOTHING`,
		m.MsgID, m.FromName, m.FromAddr, m.Subject, m.At, m.Body, m.RoleID, m.CompanyID, m.PersonID, m.Kind, m.Summary, m.Next, m.Draft, m.State, s.now(), doubtsText(m.Doubts))
	if err != nil {
		return 0, false, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 0, false, nil
	}
	id, _ := res.LastInsertId()
	s.Changed("mail", "today")
	return id, true, nil
}

func (s *Store) SaveMail(m Mail) error {
	_, err := s.db.Exec(`UPDATE mails SET role_id=?, company_id=?, person_id=?, kind=?, summary=?, next=?, draft=?, state=? WHERE id=?`,
		m.RoleID, m.CompanyID, m.PersonID, m.Kind, m.Summary, m.Next, m.Draft, m.State, m.ID)
	s.Changed("mail", "today")
	return err
}

// RefileMail replaces what is on record about a message that is read again,
// its text and warnings included. A draft written for it stays.
func (s *Store) RefileMail(m Mail) error {
	_, err := s.db.Exec(`UPDATE mails SET role_id=?, company_id=?, person_id=?, kind=?, summary=?, next=?, state=?, body=?, doubts=? WHERE id=?`,
		m.RoleID, m.CompanyID, m.PersonID, m.Kind, m.Summary, m.Next, m.State, m.Body, doubtsText(m.Doubts), m.ID)
	s.Changed("mail", "today")
	return err
}

// MailsSaying lists the messages still waiting for the person with exactly
// this summary, oldest first.
func (s *Store) MailsSaying(summary string) []int64 {
	rows, err := s.db.Query(`SELECT id FROM mails WHERE state = 'new' AND summary = ? ORDER BY at, id`, summary)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func (s *Store) DeleteMail(id int64) error {
	var msgID string
	if s.db.QueryRow(`SELECT msg_id FROM mails WHERE id = ?`, id).Scan(&msgID); msgID != "" {
		var gone []string
		s.Get(mailGoneKey, &gone)
		gone = append(gone, msgID)
		s.Set(mailGoneKey, gone[max(0, len(gone)-1000):])
	}
	_, err := s.db.Exec(`DELETE FROM mails WHERE id = ?`, id)
	s.Changed("mail", "today")
	return err
}

const mailCols = `m.id, m.msg_id, m.from_name, m.from_addr, m.subject, m.at, m.role_id, m.company_id, m.person_id, m.kind, m.summary, m.next, m.draft, m.state, m.created_at, m.doubts, COALESCE(r.title, ''), COALESCE(c.name, '')`
const mailFrom = ` FROM mails m LEFT JOIN roles r ON r.id = m.role_id LEFT JOIN companies c ON c.id = CASE WHEN m.company_id != 0 THEN m.company_id ELSE r.company_id END`

func scanMail(sc interface{ Scan(...any) error }, extra ...any) (Mail, error) {
	var m Mail
	var ds string
	dst := append([]any{&m.ID, &m.MsgID, &m.FromName, &m.FromAddr, &m.Subject, &m.At, &m.RoleID, &m.CompanyID, &m.PersonID, &m.Kind, &m.Summary, &m.Next, &m.Draft, &m.State, &m.CreatedAt, &ds, &m.Role, &m.Company}, extra...)
	err := sc.Scan(dst...)
	if ds != "" {
		json.Unmarshal([]byte(ds), &m.Doubts)
	}
	return m, err
}

// Mail returns one message with its text.
func (s *Store) Mail(id int64) (Mail, error) {
	var body string
	m, err := scanMail(s.db.QueryRow(`SELECT `+mailCols+`, m.body`+mailFrom+` WHERE m.id = ?`, id), &body)
	m.Body = body
	return m, notFound(err)
}

// MailFilter picks messages for a list.
type MailFilter struct {
	State  string // "", "new", "done"
	Kinds  []string
	RoleID int64
	Limit  int
	Offset int
}

// Mails lists messages, newest first, without their text.
func (s *Store) Mails(f MailFilter) ([]Mail, int, error) {
	w := []string{"1=1"}
	var args []any
	if f.State != "" {
		w = append(w, `m.state = ?`)
		args = append(args, f.State)
	}
	if f.RoleID != 0 {
		w = append(w, `m.role_id = ?`)
		args = append(args, f.RoleID)
	}
	if len(f.Kinds) > 0 {
		w = append(w, `m.kind IN (`+strings.TrimRight(strings.Repeat("?,", len(f.Kinds)), ",")+`)`)
		for _, k := range f.Kinds {
			args = append(args, k)
		}
	}
	where := strings.Join(w, " AND ")
	total := s.Count(`SELECT COUNT(*) FROM mails m WHERE `+where, args...)
	if f.Limit <= 0 {
		f.Limit = 50
	}
	rows, err := s.db.Query(`SELECT `+mailCols+mailFrom+` WHERE `+where+fmt.Sprintf(` ORDER BY m.at DESC, m.id DESC LIMIT %d OFFSET %d`, f.Limit, max(f.Offset, 0)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Mail
	for rows.Next() {
		m, err := scanMail(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// MailRole files a message under a role found for it afterwards.
func (s *Store) MailRole(id, roleID int64) error {
	_, err := s.db.Exec(`UPDATE mails SET role_id = ? WHERE id = ?`, roleID, id)
	s.Changed("mail")
	return err
}
