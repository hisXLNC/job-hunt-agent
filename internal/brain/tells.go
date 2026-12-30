package brain

import (
	"regexp"
	"strings"
)

// A letter that reads as machine-written is binned, and the cost falls on the
// person whose name is on it. voice is how Job Hunt is told to write anything
// that goes out under their name; Tells finds what slipped through, so the
// piece can be sent back once.
//
// The signs are the ones readers have learned to spot, as catalogued on
// Wikipedia's page "Signs of AI writing", with the stock phrases of job
// applications added.
const voice = `How it must read: as this person would say it out loud to someone they respect. A reader who suspects a machine wrote it stops reading.
- Say the specific thing: the employer, the system, the number, what changed. If a sentence has no fact in it, cut it.
- Ordinary words: used, built, ran, led, moved, fixed. Never leverage, utilize, spearhead, orchestrate, foster, showcase, delve, robust, seamless, pivotal, crucial, passionate, thrilled, results-driven, "proven track record".
- "is" and "has" are fine. Never "serves as", "stands as", "boasts".
- No contrast for effect: never "not just X but Y", "not only", "more than just", "X rather than Y".
- No clause tacked on to say what a fact shows (", ensuring ...", ", highlighting ...", ", demonstrating ..."). State the fact and stop.
- Do not group things in threes out of habit. Count what is real.
- No dashes used as a pause: a comma, a colon, brackets or two sentences. No exclamation marks. No summing up at the end.
- Uneven rhythm: a long sentence, then a short one. Not a string of clipped fragments either.
- Never "I am writing to", "I hope this finds you well", "thank you for your time and consideration", "I am confident that".
When one of these comes to mind, do not swap in a near word: say plainly what the sentence was trying to claim, or leave it out.`

var tellWords = strings.Fields(`additionally moreover furthermore delve delves delving tapestry testament pivotal crucial vibrant
meticulous meticulously intricate intricacies interplay garner garnered bolster bolstered underscore underscores
underscored underscoring showcase showcases showcased showcasing foster fosters fostered fostering leverage
leverages leveraged leveraging utilize utilizes utilized utilizing spearhead spearheaded spearheading orchestrate
orchestrated synergy synergies seamless seamlessly multifaceted groundbreaking renowned nestled passionate
thrilled results-driven detail-oriented cutting-edge best-in-class fast-paced ever-evolving`)

var tellPhrases = []string{
	"stands as", "serves as", "is a testament", "plays a key role", "plays a crucial role", "plays a pivotal role",
	"plays a vital role", "evolving landscape", "in today's", "setting the stage", "deeply rooted", "diverse array",
	"valuable insights", "deep dive", "align with", "aligns with", "resonate with", "resonates with",
	"not only", "not just", "more than just", "despite these challenges", "in summary", "in conclusion",
	"it is important to note", "it is worth noting", "i hope this helps", "finds you well", "let me know if",
	"i am writing to", "i'm writing to", "express my interest", "thank you for your time and consideration",
	"dear hiring", "to whom it may concern", "proven track record", "wealth of experience", "unique blend",
	"hit the ground running", "ideal candidate", "perfect fit", "team player", "excited to apply",
	"i am confident that", "i'm confident that", "typical applicant", "typical candidate",
}

var (
	tellWord   = regexp.MustCompile(`(?i)(^|[^\w-])(` + strings.Join(tellWords, "|") + `)($|[^\w-])`)
	tellIng    = regexp.MustCompile(`(?i),\s+(highlighting|underscoring|emphasizing|emphasising|ensuring|reflecting|symbolizing|showcasing|fostering|demonstrating|enhancing|cultivating|encompassing)\b`)
	tellPause  = regexp.MustCompile(`[A-Za-z,] – [A-Za-z]`)
	tellBold   = regexp.MustCompile(`\*\*[^*\n]+\*\*`)
	tellBlank  = regexp.MustCompile(`(?i)\[(your|insert|name|company|date)\b[^\]\n]*\]`)
	tellQuoted = regexp.MustCompile(`"[^"\n]{0,400}"|“[^”\n]{0,400}”`)
)

// Tells lists what in a piece of Job Hunt's own writing reads as
// machine-written, each named once in words that can be handed back to the
// writer. Words inside quotation marks are someone else's (a requirement
// quoted from the posting) and are not counted. bold says the layout itself
// asks for bold labels, as the standard letter's bullets do.
func Tells(text string, bold bool) []string {
	text = tellQuoted.ReplaceAllString(text, " ")
	low := strings.ToLower(text)
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, m := range tellWord.FindAllStringSubmatch(low, -1) {
		add(`the word "` + m[2] + `"`)
	}
	for _, p := range tellPhrases {
		if strings.Contains(low, p) {
			add(`"` + p + `"`)
		}
	}
	if m := tellIng.FindStringSubmatch(low); m != nil {
		add(`a clause tacked on with ", ` + m[1] + ` ..."`)
	}
	if strings.Contains(text, "—") || tellPause.MatchString(text) {
		add("a dash used as a pause")
	}
	if strings.Contains(text, "!") {
		add("an exclamation mark")
	}
	if tellBlank.MatchString(text) {
		add("a blank left in square brackets")
	}
	if !bold && tellBold.MatchString(text) {
		add("bold type")
	}
	return out
}

// plainer asks for a piece once more when it has tells: what it was, and what
// to take out. The second go is kept only when it has fewer.
func plainer(text string, tells []string) string {
	return "\n\n# What you wrote, which reads as machine-written in places\n<message>\n" + clip(text, 6000) + "\n</message>\n" +
		"\n# What gives it away\n- " + strings.Join(tells, "\n- ") +
		"\n\nWrite it again: the same facts, the same layout and about the same length, with those gone. Do not swap each for a near word; say plainly what the sentence was claiming, or leave the sentence out."
}
