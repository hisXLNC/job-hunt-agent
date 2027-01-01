package engine

import (
	"regexp"
	"slices"
	"strings"

	"jobhunt/internal/store"
)

// An employer on the list can also be a shop, a bank or a phone maker the
// person is a customer of. Its orders, receipts, sign-in alerts and app
// notices carry its name and have nothing to do with a job. They are told
// apart here, on this computer.

var (
	// jobWordRe: with one of these a message may be about a job, whatever
	// else it looks like.
	jobWordRe = regexp.MustCompile(`(?i)\b(?:jobs?|careers?|carri[eè]res?|appl(?:ied|ying|icants?|ications?)|candida(?:tes?|cy|tur\w*)|interviews?|entretiens?|entrevues?|entrevistas?|recru\w+|talent\w*|hir(?:e|ed|es|ing)|positions?|postes?|roles?|vacanc(?:y|ies)|vacantes?|emplois?|employment|resume|cv|hr|human resources|requisitions?|\w*workday\w*|onboarding|assessments?|offer letter|bewerbung\w*|stellen\w*|solicitud)\b|r[eé]sum[eé]`)

	// appTestRe: invitations to try an app, which any developer's app can
	// send, one with "job" in its name too.
	appTestRe = regexp.MustCompile(`(?i)\btestflight`)

	customerBoxRe = regexp.MustCompile(`(?i)^(?:apple-?id|accounts?[-_.]?(?:update|info|information|security|alert|notice)s?|(?:your[-_.]?)?orders?(?:[-_.+].*)?|receipts?(?:[-_.+].*)?|invoices?(?:[-_.+].*)?|billing|auto-?confirm|ship(?:ment|ping)(?:[-_.].*)?|digital-?orders?(?:[-_.].*)?|developers?|devprograms|refunds?|newsletter)$`)

	customerNameRe = regexp.MustCompile(`(?i)\b(?:app store|online store|customer (?:service|care|support)|developer (?:support|relations|program)|account (?:protection|security))\b`)

	customerSubjectRe = regexp.MustCompile(`(?i)\b(?:your (?:\S+ ){0,2}(?:account|orders?|purchase|refund|receipt|invoice|subscription|membership|gift cards?|password)|account (?:information|security|settings|alert|notice|data)|security alert|new sign-?in|passkey|password (?:removed|reset|changed)|order (?:confirmation|update)|ordered \d+|shipped|out for delivery|refund|gift cards?|developer program|automatic renewal|free trial|app store connect)\b`)
)

// machineBoxRe is an address nobody writes from by hand. Narrower than
// systemSender, which also takes everybody at Google or Apple for a machine.
var machineBoxRe = regexp.MustCompile(`(?i)no[-_.]?reply|do[-_.]?not[-_.]?reply|notif(?:y|ication)|mailer|bounce|^(?:alerts?|updates?|news(?:letter)?s?|security|auto)(?:[-_.+].*)?$`)

func machineSent(addr string) bool {
	box, _, _ := strings.Cut(addr, "@")
	return machineBoxRe.MatchString(box)
}

func mailDomain(addr string) string {
	return strings.ToLower(addr[strings.LastIndexByte(addr, '@')+1:])
}

// mailWords is a sender and a subject as plain words, for looking through.
func mailWords(parts ...string) string {
	s := strings.NewReplacer(".", " ", "-", " ", "_", " ", "+", " ", "@", " ").Replace(strings.Join(parts, " "))
	return strings.Join(strings.Fields(s), " ") // also the spaces that don't break
}

// customerMail says whether a message that was matched by an employer's name
// alone is plainly one to its customer. When in doubt it is not: then it is
// read like any other.
func customerMail(fromName, fromAddr, subject string) bool {
	if domainIn(mailDomain(fromAddr), mailSenders) {
		return false // a hiring system
	}
	box, _, _ := strings.Cut(fromAddr, "@")
	if appTestRe.MatchString(mailWords(fromName, box)) {
		return true
	}
	if jobWordRe.MatchString(mailWords(fromName, fromAddr, subject)) || receiptRe.MatchString(subject) {
		return false
	}
	if customerBoxRe.MatchString(box) || customerNameRe.MatchString(mailWords(fromName)) {
		return true
	}
	// A subject alone counts only from a machine, or from the company's own
	// name (shop@shop.example): a person there may write about anything.
	return (machineSent(fromAddr) || strings.Contains("."+mailDomain(fromAddr), "."+strings.ToLower(box)+".")) &&
		customerSubjectRe.MatchString(strings.Join(strings.Fields(subject), " "))
}

// quietMail says whether a message Claude couldn't be asked about can wait
// without being shown: a machine sent it, and no word in it is about a job.
// One whose text never came says nothing either way, so it is shown.
func quietMail(m store.Mail) bool {
	return strings.TrimSpace(m.Body) != "" && m.PersonID == 0 && machineSent(m.FromAddr) && !domainIn(mailDomain(m.FromAddr), mailSenders) &&
		!receiptRe.MatchString(m.Subject) && !jobWordRe.MatchString(mailWords(m.FromName, m.FromAddr, m.Subject, m.Body))
}

const mailCustomerSummary = "A notice to you as their customer, not about a job."

// clearCustomerMail takes such messages out of Replies when an earlier
// version, or a check while Claude was away, put them there unread.
func (e *Engine) clearCustomerMail() {
	later := e.mailLater()
	changed := false
	for _, id := range slices.Concat(e.S.MailsSaying(mailUnreadSummary), e.S.MailsSaying(mailAwaySummary)) {
		m, err := e.S.Mail(id)
		if err != nil || m.PersonID != 0 || m.RoleID != 0 {
			continue
		}
		switch {
		case customerMail(m.FromName, m.FromAddr, m.Subject):
			m.Body, m.Summary = "", mailCustomerSummary
			delete(later, id)
		case quietMail(m):
			l := later[id]
			l.Quiet = true
			later[id] = l
		default:
			continue
		}
		m.Kind, m.State = "other", "done"
		if e.S.RefileMail(m) == nil {
			changed = true
			e.dropNotice("#/replies", mailNoticeTitle(m), m.Subject)
		}
	}
	if changed {
		e.S.Set(mailLaterKey, later)
	}
}

func mailNoticeTitle(m store.Mail) string { return firstOf(m.FromName, m.FromAddr) + " wrote to you" }
