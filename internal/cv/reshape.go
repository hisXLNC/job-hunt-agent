package cv

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A CV said again: each job whole (its opening line and all of its lines
// together), the skills block whole, and the oldest jobs left off. An address
// in Change can reword one line; it cannot reorder a job or leave one off,
// and switching off half of a reorder would lose or repeat a line. So the
// unit here is the whole part, kept or not.

// Lines is the changeable text of one entry.
type Lines struct {
	Heading string   `json:"heading,omitempty"` // the name of a group of skills
	Text    string   `json:"text"`
	Bullets []string `json:"bullets"`
}

// Part is one part of a CV as it is and as it would be.
type Part struct {
	ID     string  `json:"id"`    // "summary", "s1.i0" (a job) or "s3" (the skills section)
	Kind   string  `json:"kind"`  // summary, job, skills, old
	Title  string  `json:"title"` // what a page calls it
	Before []Lines `json:"before"`
	After  []Lines `json:"after"` // nothing for a job left off
	Why    string  `json:"why"`
	Off    bool    `json:"off,omitempty"`
}

// Joined puts back together an entry whose dates or lines were read as an
// entry of their own, with no heading, right after it.
func Joined(items []Item) []Item {
	var out []Item
	for _, it := range items {
		if n := len(out); n > 0 && strings.TrimSpace(it.Heading) == "" && strings.TrimSpace(it.Org) == "" {
			last := &out[n-1]
			if last.Dates == "" {
				last.Dates = it.Dates
			} else if it.Dates != "" {
				out = append(out, it)
				continue
			}
			if it.Text != "" {
				last.Text = strings.TrimSpace(last.Text + "\n" + it.Text)
			}
			last.Bullets = append(append([]string(nil), last.Bullets...), it.Bullets...)
			continue
		}
		out = append(out, it)
	}
	return out
}

// Tidy is the CV with every job in one piece, so a job has one address.
func Tidy(c CV) CV {
	out := Clone(c)
	for i := range out.Sections {
		if out.Sections[i].Kind == "experience" {
			out.Sections[i].Items = Joined(out.Sections[i].Items)
		}
	}
	return out
}

var (
	yearRe    = regexp.MustCompile(`\b(19|20)\d\d\b`)
	ongoingRe = regexp.MustCompile(`(?i)\b(present|current|currently|now|ongoing|today|to date|till date)\b`)
)

// Ended is the year a job ended. It is false for a job that is still going
// and for dates that cannot be read, so neither is ever taken for an old job.
func Ended(dates string) (int, bool) {
	if strings.TrimSpace(dates) == "" || ongoingRe.MatchString(dates) {
		return 0, false
	}
	all := yearRe.FindAllString(dates, -1)
	if len(all) == 0 {
		return 0, false
	}
	// A range left open ("2019 -") is a job that is still going.
	if rest := strings.TrimSpace(dates[strings.LastIndex(dates, all[len(all)-1])+4:]); rest == "-" || rest == "–" || rest == "—" || strings.EqualFold(rest, "to") {
		return 0, false
	}
	y, _ := strconv.Atoi(all[len(all)-1])
	return y, true
}

// OldJobs are the addresses, in a tidied CV, of the jobs that ended more than
// years before this year. The two most recent jobs always stay.
func OldJobs(c CV, thisYear, years int) []string {
	type job struct {
		id  string
		old bool
	}
	var jobs []job
	for si, s := range c.Sections {
		if s.Kind != "experience" {
			continue
		}
		for ii, it := range s.Items {
			y, ok := Ended(it.Dates)
			jobs = append(jobs, job{"s" + strconv.Itoa(si) + ".i" + strconv.Itoa(ii), ok && thisYear-y > years})
		}
	}
	var out []string
	for i, j := range jobs {
		if j.old && i >= 2 {
			out = append(out, j.id)
		}
	}
	return out
}

// NameOf is how a page names an entry: "Title, Employer (dates)".
func NameOf(it Item) string {
	name := strings.Join(nonEmpty(it.Heading, it.Org), ", ")
	if d := strings.TrimSpace(it.Dates); d != "" {
		if name == "" {
			return d
		}
		name += " (" + d + ")"
	}
	return name
}

func nonEmpty(in ...string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// LinesOf is the changeable text of an entry.
func LinesOf(it Item) Lines {
	return Lines{Text: it.Text, Bullets: append([]string{}, it.Bullets...)}
}

// SkillLines is a skills section, group by group.
func SkillLines(s Section) []Lines {
	out := []Lines{}
	for _, it := range s.Items {
		out = append(out, Lines{Heading: it.Heading, Text: it.Text, Bullets: append([]string{}, it.Bullets...)})
	}
	return out
}

// Words is every word of some lines, as one text.
func Words(ls []Lines) string {
	var b strings.Builder
	for _, l := range ls {
		for _, s := range append([]string{l.Heading, l.Text}, l.Bullets...) {
			if s = strings.TrimSpace(s); s != "" {
				b.WriteString(s)
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

func same(a, b []Lines) bool { return fold(Words(a)) == fold(Words(b)) }

func fold(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// at finds the entry or section a part's address names.
func (c *CV) at(id string) (sec *Section, item *Item, si, ii int, ok bool) {
	parts := strings.Split(id, ".")
	if len(parts) == 0 || len(parts) > 2 || len(parts[0]) < 2 || parts[0][0] != 's' {
		return nil, nil, 0, 0, false
	}
	si, err := strconv.Atoi(parts[0][1:])
	if err != nil || si < 0 || si >= len(c.Sections) {
		return nil, nil, 0, 0, false
	}
	sec = &c.Sections[si]
	if len(parts) == 1 {
		return sec, nil, si, -1, true
	}
	if len(parts[1]) < 2 || parts[1][0] != 'i' {
		return nil, nil, 0, 0, false
	}
	ii, err = strconv.Atoi(parts[1][1:])
	if err != nil || ii < 0 || ii >= len(sec.Items) {
		return nil, nil, 0, 0, false
	}
	return sec, &sec.Items[ii], si, ii, true
}

// Entry is the entry at a part's address, and the kind of its section.
func Entry(c CV, id string) (Item, string, bool) {
	sec, it, _, _, ok := c.at(id)
	if !ok || it == nil {
		return Item{}, "", false
	}
	return *it, sec.Kind, true
}

// SectionAt is the section at a part's address.
func SectionAt(c CV, id string) (Section, bool) {
	sec, it, _, _, ok := c.at(id)
	if !ok || it != nil {
		return Section{}, false
	}
	return *sec, true
}

// Reshape returns a copy of a tidied CV with every switched-on part in place.
// A part whose "before" is no longer what the CV says is skipped and
// returned, never put in blindly. Nothing a skills list held is lost: a term
// that would be found nowhere on the result stays in the skills block.
func Reshape(base CV, parts []Part) (CV, []Part) {
	out := Clone(base)
	var skipped []Part
	type gone struct{ sec, item int }
	var drop []gone
	type skills struct {
		sec   int
		terms []string
	}
	var folded []skills
	for _, p := range parts {
		if p.Off {
			continue
		}
		switch p.Kind {
		case "summary":
			if fold(out.Summary) != fold(Words(p.Before)) || len(p.After) != 1 || strings.TrimSpace(p.After[0].Text) == "" {
				skipped = append(skipped, p)
				continue
			}
			out.Summary = strings.TrimSpace(p.After[0].Text)
		case "job":
			_, it, _, _, ok := out.at(p.ID)
			if !ok || it == nil || len(p.After) != 1 || !same([]Lines{LinesOf(*it)}, p.Before) {
				skipped = append(skipped, p)
				continue
			}
			it.Text, it.Bullets = strings.TrimSpace(p.After[0].Text), tidyLines(p.After[0].Bullets)
		case "old":
			_, it, si, ii, ok := out.at(p.ID)
			if !ok || it == nil || NameOf(*it) != p.Title {
				skipped = append(skipped, p)
				continue
			}
			drop = append(drop, gone{si, ii})
		case "skills":
			sec, it, si, _, ok := out.at(p.ID)
			if !ok || it != nil || sec.Kind != "skills" || !same(SkillLines(*sec), p.Before) {
				skipped = append(skipped, p)
				continue
			}
			var items []Item
			for _, l := range p.After {
				if strings.TrimSpace(l.Heading+l.Text) == "" && len(tidyLines(l.Bullets)) == 0 {
					continue
				}
				items = append(items, Item{Heading: strings.TrimSpace(l.Heading), Text: strings.TrimSpace(l.Text), Bullets: tidyLines(l.Bullets)})
			}
			folded = append(folded, skills{si, Terms(p.Before)})
			sec.Items = items
		default:
			skipped = append(skipped, p)
		}
	}
	// Jobs left off go last and from the end, so the addresses above held.
	sort.Slice(drop, func(a, b int) bool {
		if drop[a].sec != drop[b].sec {
			return drop[a].sec > drop[b].sec
		}
		return drop[a].item > drop[b].item
	})
	for _, g := range drop {
		s := &out.Sections[g.sec]
		s.Items = append(s.Items[:g.item], s.Items[g.item+1:]...)
	}
	// Nothing a skills list held is lost: what would now be found nowhere on
	// the CV goes back into the section it came from.
	all := fold(Text(out))
	for _, sk := range folded {
		var lost []string
		seen := map[string]bool{}
		for _, t := range sk.terms {
			if k := fold(t); !seen[k] && !hasWords(all, k) {
				seen[k] = true
				lost = append(lost, t)
			}
		}
		if len(lost) == 0 {
			continue
		}
		s := &out.Sections[sk.sec]
		// Into a line with no name of its own; never under another group's name.
		if n := len(s.Items); n > 0 && len(s.Items[n-1].Bullets) == 0 && s.Items[n-1].Text != "" && s.Items[n-1].Heading == "" {
			s.Items[n-1].Text = strings.TrimRight(s.Items[n-1].Text, " .,;") + ", " + strings.Join(lost, ", ")
		} else {
			s.Items = append(s.Items, Item{Text: strings.Join(lost, ", ")})
		}
		all += "\n" + fold(strings.Join(lost, "\n"))
	}
	// A section left with nothing in it goes; this is last, so no address moved.
	kept := out.Sections[:0]
	for _, s := range out.Sections {
		if len(s.Items) > 0 {
			kept = append(kept, s)
		}
	}
	out.Sections = kept
	return out, skipped
}

// hasWords says whether text holds the words as whole words: "vat" is not
// found in "private".
func hasWords(text, words string) bool {
	edge := func(r byte) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 0x80)
	}
	for from := 0; words != ""; {
		i := strings.Index(text[from:], words)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(words)
		if (i == 0 || edge(text[i-1])) && (end == len(text) || edge(text[end])) {
			return true
		}
		from = i + 1
	}
	return false
}

func tidyLines(in []string) []string {
	out := []string{}
	for _, s := range in {
		if s = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), "-•*·")); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var termSplit = regexp.MustCompile(`\s*[,;|•·\n]\s*|\s+/\s+`)

// Terms are the separate skills a skills block lists. A group's name is not one.
func Terms(ls []Lines) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range ls {
		for _, s := range append([]string{l.Text}, l.Bullets...) {
			for _, t := range termSplit.Split(s, -1) {
				t = strings.Trim(strings.TrimSpace(t), ".")
				if k := fold(t); t != "" && !seen[k] {
					seen[k] = true
					out = append(out, t)
				}
			}
		}
	}
	return out
}

var (
	numberRe  = regexp.MustCompile(`\d+(?:[.,]\d+)*`)
	acronymRe = regexp.MustCompile(`\b[A-Z][A-Z0-9]+(?:[/&-][A-Z0-9]+)*\b`)
)

// facts are the numbers and the capital-letter names (VAT, SAP, S/4HANA) in a
// text: the things a rewording must neither lose nor make up.
func facts(s string) (numbers, names map[string]bool) {
	numbers, names = map[string]bool{}, map[string]bool{}
	for _, n := range numberRe.FindAllString(s, -1) {
		numbers[strings.ReplaceAll(n, ",", "")] = true
	}
	for _, a := range acronymRe.FindAllString(s, -1) {
		names[a] = true
	}
	return
}

// Lost lists the numbers and capital-letter names of before that after no
// longer has; Added lists the numbers after has that neither before nor also
// (the entry's title, employer and dates) gave it.
func Lost(before, after string) []string {
	bn, ba := facts(before)
	an, aa := facts(after)
	var out []string
	for n := range bn {
		if !an[n] {
			out = append(out, n)
		}
	}
	for a := range ba {
		if !aa[a] {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}

func Added(before, after, also string) []string {
	bn, _ := facts(before + "\n" + also)
	an, _ := facts(after)
	var out []string
	for n := range an {
		if !bn[n] {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}
