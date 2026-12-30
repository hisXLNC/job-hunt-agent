package brain

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"jobhunt/internal/cv"
	"jobhunt/internal/store"
)

var (
	anyMail  = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	anyLink  = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+|\b(?:linkedin|github)\.com/\S+`)
	anyPhone = regexp.MustCompile(`\+\d[\d ().\-]{7,}\d`) // written with its country, so years are never taken for one
)

// forWeb is the person as Claude is told of them when it may also search the
// web: what they do, without who they are. Name, address of any kind and
// phone number say nothing about which employers or people suit them.
func (p Person) forWeb() Person {
	name := strings.TrimSpace(p.Profile.Name)
	p.Profile.Name = ""
	p.CVs = slices.Clone(p.CVs)
	hide := func(text string, m cv.CV) string {
		for _, s := range append([]string{m.Contact.Email, m.Contact.Phone, name, m.Name}, m.Contact.Links...) {
			if s = strings.TrimSpace(s); len(s) >= 4 {
				text = regexp.MustCompile(`(?i)`+regexp.QuoteMeta(s)).ReplaceAllString(text, "")
			}
		}
		for _, re := range []*regexp.Regexp{anyMail, anyLink, anyPhone} {
			text = re.ReplaceAllString(text, "")
		}
		return text
	}
	for i := range p.CVs {
		var m cv.CV
		json.Unmarshal(p.CVs[i].Model, &m)
		p.CVs[i].Text = hide(p.CVs[i].Text, m)
		p.CVs[i].Name = hide(p.CVs[i].Name, m)
	}
	p.Profile.Headline, p.Profile.Summary = hide(p.Profile.Headline, cv.CV{}), hide(p.Profile.Summary, cv.CV{})
	facts := []store.Fact{}
	for _, f := range p.Facts {
		if f.Text = strings.TrimSpace(hide(f.Text, cv.CV{})); f.Text != "" {
			facts = append(facts, f)
		}
	}
	p.Facts = facts
	return p
}
