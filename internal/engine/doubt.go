package engine

import (
	"bytes"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/publicsuffix"

	"jobhunt/internal/sources"
	"jobhunt/internal/store"
)

// Somebody looking for work is a target: a "recruiter" on an address one
// letter off the employer's, an offer that needs a fee first, a form that
// wants a passport before there was an interview. Job Hunt looks for the
// common signs on this computer, without Claude, and says what it saw and why
// it is odd. It never hides a message and never says one is safe.

const (
	doubtStop  = "stop"  // hardly ever honest: don't answer, pay or send anything
	doubtCheck = "check" // often honest: look it up first
)

// mailProof is what a message's own head says beyond who it is from.
type mailProof struct {
	replyTo string // where an answer would go, when that is another address
	failed  bool   // the person's mail service could not confirm the sender
}

var dmarcFailRe = regexp.MustCompile(`(?i)\bdmarc\s*=\s*fail\b`)

func proofOf(rawMsg []byte) mailProof {
	var p mailProof
	msg, err := mail.ReadMessage(bytes.NewReader(rawMsg))
	if err != nil {
		return p
	}
	if a, err := mail.ParseAddress(msg.Header.Get("Reply-To")); err == nil {
		p.replyTo = strings.ToLower(a.Address)
	}
	// The first one is the receiving mail service's own; the ones under it came with the message.
	if rs := msg.Header["Authentication-Results"]; len(rs) > 0 {
		p.failed = dmarcFailRe.MatchString(rs[0])
	}
	return p
}

// ownDomain is the part of an address or site its owner registered:
// "careers.example.co.uk" gives "example.co.uk".
func ownDomain(host string) string {
	host = strings.Trim(strings.ToLower(host), ". ")
	d, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return host
	}
	return d
}

func domainOf(addr string) string {
	if i := strings.LastIndexByte(addr, '@'); i >= 0 {
		return ownDomain(addr[i+1:])
	}
	return ""
}

// label is a domain's name without its ending: "example" of example.co.uk.
func label(domain string) string { l, _, _ := strings.Cut(domain, "."); return l }

// plainLetters writes a name the way it looks at a glance.
var plainLetters = strings.NewReplacer("0", "o", "1", "l", "3", "e", "5", "s", "rn", "m", "vv", "w", "cl", "d", "-", "", "i", "l")

// oneOff says whether two names differ by one letter added, left out,
// changed or swapped with its neighbour.
func oneOff(a, b string) bool {
	if a == b {
		return false
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return a[i+1:] == b[i+1:] || i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
	}
	return a[i:] == b[i+1:]
}

// cheapEndings are ones employers hardly use and throwaway sites do.
var cheapEndings = map[string]bool{"xyz": true, "top": true, "online": true, "site": true, "live": true, "click": true, "icu": true, "buzz": true, "vip": true, "shop": true, "work": true, "website": true, "space": true, "fun": true, "cfd": true, "sbs": true}

// theirSites are the sites Job Hunt knows as an employer's own.
func (e *Engine) theirSites(id int64) []string {
	c, err := e.S.Company(id)
	if err != nil {
		return nil
	}
	var out []string
	add := func(host string) {
		if d := ownDomain(host); d != "" && strings.Contains(d, ".") && !domainIn(d, mailSenders) && !domainIn(d, systemDomains) && !domainIn(d, freeMail) {
			out = append(out, d)
		}
	}
	if u, err := url.Parse(c.Site); err == nil && u.Host != "" && sources.SpellsName(c.Name, ownDomain(u.Hostname())) {
		add(u.Hostname())
	}
	if k := e.keptSite(id); k.Domain != "-" {
		add(k.Domain)
	}
	add(sources.HomeOf(c.Name, e.Country()))
	return out
}

// Sentences that ask for what no honest employer asks for. A sentence that
// warns about such a thing ("we never ask for money") is let be.
var (
	sentenceRe = regexp.MustCompile(`[^.!?\n]+[.!?]?`)
	warnsRe    = regexp.MustCompile(`(?i)\b(?:never|not|won't|don't|doesn't|cannot|can't|beware|fraud\w*|scam\w*|phishing|free of charge|no (?:fee|cost|charge|payment)s?|without (?:a )?(?:fee|cost|payment))\b`)

	feeRe    = regexp.MustCompile(`(?i)\b(?:(?:registration|processing|application|training|onboarding|security|visa|background[- ]check|administrative|admin|equipment|starter[- ]kit|refundable) (?:fee|deposit|payment|charge)|pay (?:a|the|an) (?:small |one-time |refundable )?(?:fee|deposit)|(?:fee|deposit) of (?:[$€£]|[A-Z]{3} ?)?\d|send (?:us |me )?(?:the )?(?:money|payment|funds)|wire transfer|western union|moneygram|e-?transfer (?:us|me|the)|purchase (?:your|the) (?:own )?(?:equipment|laptop|software|starter kit))\b`)
	giftRe   = regexp.MustCompile(`(?i)\b(?:(?:buy|purchase|send|pay|transfer|deposit)\b[^,;]{0,40}\b(?:gift ?cards?|bitcoin|crypto(?:currency)?|usdt|tether|itunes cards?|steam cards?)|(?:gift ?cards?|itunes cards?|steam cards?)\b[^,;]{0,40}\b(?:codes?|numbers?|photos?)|your (?:crypto |bitcoin )?wallet address)\b`)
	chequeRe = regexp.MustCompile(`(?i)\b(?:(?:send|mail|issue|e-?mail|receive)\b.{0,40}\bche(?:que|ck)\b|deposit (?:the|this|our|a) che(?:que|ck)|mobile deposit)`)
	idRe     = regexp.MustCompile(`(?i)\b(?:social (?:insurance|security) (?:number|no|#)|(?:your|the) (?:SIN|SSN)\b|national insurance number|(?:copy|photo|scan|picture|image|front and back) of (?:your |the )?(?:passport|driver'?s licen[cs]e|driving licen[cs]e|id card|id|national id|civil id|health card)|your (?:full |own )?(?:bank(?:ing)?|online banking|account|card) (?:account|details?|information|info|login|number)|bank details|your (?:credit|debit) card|routing number|void(?:ed)? che(?:que|ck))\b`)
	askRe    = regexp.MustCompile(`(?i)\b(?:send|provide|reply|need|require[ds]?|share|attach|submit|confirm|give|fill|e-?mail|upload|forward|text)\b`)
	codeRe   = regexp.MustCompile(`(?i)\b(?:send|give|tell|share|forward|text|reply with|provide)\b.{0,30}\b(?:verification|one[- ]time|security|confirmation|6[- ]digit|six[- ]digit) (?:code|pin|password)\b`)
	chatRe   = regexp.MustCompile(`(?i)\b(?:telegram|whats ?app|signal app|google (?:chat|hangouts)|hangouts|wechat|discord|teams chat)\b`)
	chatUse  = regexp.MustCompile(`(?i)\b(?:interview|contact|message|text|reach|add|chat|write to|hiring manager|download|install|continue)\b`)
	hiredRe  = regexp.MustCompile(`(?i)\b(?:no interview (?:is )?(?:required|needed|necessary)|hired (?:immediately|on the spot|without)|you(?:'ve| have) been (?:selected|hired|shortlisted) (?:for|as)\b.{0,60}\b(?:remote|work from home|data entry|assistant)|earn (?:up to )?(?:[$€£]|[A-Z]{3} ?)?\d[\d,]* (?:per|a|every) (?:day|week|hour) (?:from home|working from home|part[- ]time)|like and subscribe|optimi[sz]ation tasks?)\b`)
)

// says finds a sentence that matches all of the patterns and isn't a warning
// about the very thing.
func says(text string, all ...*regexp.Regexp) string {
next:
	for _, s := range sentenceRe.FindAllString(text, 2000) {
		for _, re := range all {
			if !re.MatchString(s) {
				continue next
			}
		}
		if warnsRe.MatchString(s) {
			continue
		}
		return clipText(strings.Join(strings.Fields(s), " "), 160)
	}
	return ""
}

func onlyASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// Doubts lists what is odd about a message, the worst first.
func (e *Engine) doubts(m store.Mail, p mailProof) []store.Doubt {
	var stop, check []store.Doubt
	add := func(level, format string, args ...any) {
		d := store.Doubt{Level: level, Text: fmt.Sprintf(format, args...)}
		if level == doubtStop {
			stop = append(stop, d)
		} else {
			check = append(check, d)
		}
	}
	from := domainOf(m.FromAddr)
	host := ""
	if i := strings.LastIndexByte(m.FromAddr, '@'); i >= 0 {
		host = m.FromAddr[i+1:]
	}
	free := domainIn(from, freeMail)
	service := domainIn(from, mailSenders) || domainIn(from, systemDomains)
	company := ""
	if c, err := e.S.Company(m.CompanyID); m.CompanyID != 0 && err == nil {
		company = c.Name
	}

	// ---- who it is from ----
	switch {
	case from == "" || service:
	case strings.Contains(host, "xn--") || !onlyASCII(host):
		add(doubtStop, "The address uses letters that only look like ordinary ones: %s.", host)
	case free:
		if company != "" && m.PersonID == 0 {
			add(doubtCheck, "It speaks for %s from a free address (%s). Employers nearly always write from their own.", company, from)
		}
	default:
		// Against the employer it names first, then every other one in the list.
		ids := []int64{m.CompanyID}
		others, _ := e.S.Pairs(`SELECT c.name, c.id FROM companies c WHERE EXISTS (SELECT 1 FROM roles r WHERE r.company_id = c.id AND r.stage IN ('ready','applied','reply','interview','offer') AND r.closed != 'no')`)
		for _, o := range others {
			if int64(o.N) != m.CompanyID {
				ids = append(ids, int64(o.N))
			}
		}
		known := map[string]int64{}
		var order []string
		for _, id := range ids {
			if id == 0 {
				continue
			}
			for _, d := range e.theirSites(id) {
				if _, have := known[d]; !have {
					known[d] = id
					order = append(order, d)
				}
			}
		}
		if _, own := known[from]; own {
			break
		}
		mine := label(from)
		for _, d := range order {
			theirs, name := label(d), e.companyName(known[d])
			suffix := from[strings.LastIndexByte(from, '.')+1:]
			switch {
			case mine == theirs && cheapEndings[suffix],
				mine != theirs && len(theirs) >= 5 && (plainLetters.Replace(mine) == plainLetters.Replace(theirs) || len(theirs) >= 6 && oneOff(mine, theirs)):
				add(doubtStop, "It comes from %s, which looks like %s's own site, %s, but isn't.", from, name, d)
			case known[d] == m.CompanyID && mine != theirs && len(theirs) >= 4 && strings.Contains(strings.ReplaceAll(mine, "-", ""), strings.ReplaceAll(theirs, "-", "")):
				add(doubtCheck, "It comes from %s. The site Job Hunt knows for %s is %s. Some employers write from a second address, so look on their own site first.", from, name, d)
			default:
				continue
			}
			break
		}
	}
	if p.failed && from != "" {
		add(doubtStop, "Your mail service could not confirm that this really came from %s.", from)
	}
	if to := domainOf(p.replyTo); to != "" && to != from && domainIn(to, freeMail) && !service && !free {
		add(doubtStop, "An answer would go to %s, not to the address it came from.", p.replyTo)
	}

	// ---- what it asks for ----
	text := m.Subject + "\n" + m.Body
	if s := says(text, feeRe); s != "" {
		add(doubtStop, "It asks you to pay: “%s” Employers don't charge for a job.", s)
	}
	if s := says(text, giftRe); s != "" {
		add(doubtStop, "It brings up gift cards or crypto: “%s”", s)
	}
	if s := says(text, chequeRe); s != "" {
		add(doubtStop, "It sends you a cheque to deposit: “%s” These bounce after you have passed the money on.", s)
	}
	if s := says(text, codeRe); s != "" {
		add(doubtStop, "It asks for a code sent to you: “%s” Such a code lets them into your account.", s)
	}
	if s := says(text, idRe, askRe); s != "" {
		if m.Kind == "offer" {
			add(doubtCheck, "It asks for identity or bank details: “%s” That is normal after you sign, through the employer's own site, not by e-mail.", s)
		} else {
			add(doubtStop, "It asks for identity or bank details before there is an offer: “%s”", s)
		}
	}
	if s := says(text, chatRe, chatUse); s != "" {
		add(doubtCheck, "It moves the talk to a chat app: “%s”", s)
	}
	if s := says(text, hiredRe); s != "" {
		add(doubtCheck, "It promises the job, or the money, very easily: “%s”", s)
	}
	return append(stop, check...)
}

// doubtNext takes the place of what the message would have the person do.
const doubtNext = "Don't answer yet. Ask the employer, through their own site, whether they wrote to you."

func isStop(ds []store.Doubt) bool { return len(ds) > 0 && ds[0].Level == doubtStop }

// doubtOld looks once at the messages that came before Job Hunt did this and
// still wait for the person.
func (e *Engine) doubtOld() {
	var done bool
	if e.S.Get("doubts_looked", &done); done {
		return
	}
	list, _, _ := e.S.Mails(store.MailFilter{State: "new", Limit: 300})
	for _, m := range list {
		if full, err := e.S.Mail(m.ID); err == nil {
			if ds := e.doubts(full, mailProof{}); len(ds) > 0 {
				if isStop(ds) {
					full.Next = doubtNext
					e.S.SaveMail(full)
				}
				e.S.MailDoubts(m.ID, ds)
			}
		}
	}
	e.S.Set("doubts_looked", true)
}
