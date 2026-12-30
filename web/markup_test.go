package web

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// html`…` gives markup; a plain `…` gives text. A helper that returns markup (rel, employer, tile…)
// put inside a plain one turns into its text, and the page then shows the tags themselves:
// "Connected <span class="rel" …>11 days ago</span>". This reads every page and fails on any
// markup helper, or any html`…`, that sits directly inside a plain template string.
func TestMarkupIsNeverPutInsideAPlainString(t *testing.T) {
	app, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"html"}
	for _, m := range regexp.MustCompile(`export const (\w+) = [^\n]{0,60}?=> \(?[^\n]{0,40}?html\x60`).FindAllStringSubmatch(string(app), -1) {
		names = append(names, m[1])
	}
	// Helpers written over several lines, which the pattern above does not see.
	for _, n := range []string{"tile", "stageChip", "rings", "ring", "fitPair", "freshness", "findTabs", "sortHead", "endless", "nextStep"} {
		if regexp.MustCompile(`export (?:const|function) ` + n + `\b`).Match(app) {
			names = append(names, n)
		}
	}
	for _, must := range []string{"rel", "soon", "employer"} {
		if !strings.Contains(" "+strings.Join(names, " ")+" ", " "+must+" ") {
			t.Fatalf("%s was not recognised as a helper that returns markup; the pattern above no longer matches app.js", must)
		}
	}
	call := regexp.MustCompile(`(^|[^\w.])(` + strings.Join(names, "|") + `)[(\x60]`)
	files, _ := filepath.Glob("*.js")
	more, _ := filepath.Glob("pages/*.js")
	for _, f := range append(files, more...) {
		b, _ := os.ReadFile(f)
		s := string(b)
		// 'Synced ' + rel(at) is the same mistake written with a plus.
		joined := regexp.MustCompile(`['"\x60]\s*\+\s*(` + strings.Join(names[1:], "|") + `)\(|[^\w.](` + strings.Join(names[1:], "|") + `)\([^()\n]*\)\s*\+\s*['"\x60]`)
		for n, l := range strings.Split(s, "\n") {
			if m := joined.FindString(l); m != "" {
				t.Errorf("%s:%d: %q joins markup to text with +, which would show the tags; use html`…${…}…`", f, n+1, m)
			}
		}
		type frame struct {
			tpl, html, plain bool // a template; tagged html; an expression directly inside a plain template
			depth, from      int
		}
		var st []frame
		line := 1
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c == '\n' {
				line++
			}
			var top *frame
			if len(st) > 0 {
				top = &st[len(st)-1]
			}
			if top != nil && top.tpl {
				switch {
				case c == '\\':
					i++
				case c == '`':
					st = st[:len(st)-1]
				case c == '$' && i+1 < len(s) && s[i+1] == '{':
					st = append(st, frame{plain: !top.html, from: i + 2})
					i++
				}
				continue
			}
			switch {
			case c == '\'' || c == '"':
				for i++; i < len(s) && s[i] != c && s[i] != '\n'; i++ {
					if s[i] == '\\' {
						i++
					}
				}
			case c == '/' && i+1 < len(s) && s[i+1] == '/' && (i == 0 || s[i-1] != ':' && s[i-1] != '\\'):
				for i < len(s) && s[i] != '\n' {
					i++
				}
				line++
			case c == '`':
				if top != nil && top.plain {
					if m := call.FindString(s[top.from : i+1]); m != "" {
						t.Errorf("%s:%d: %q inside a plain template string would show as text; make the outer string html`…`", f, line, strings.TrimSpace(m))
					}
				}
				st = append(st, frame{tpl: true, html: i >= 4 && s[i-4:i] == "html"})
			case top != nil && c == '{':
				top.depth++
			case top != nil && c == '}':
				if top.depth > 0 {
					top.depth--
					break
				}
				if top.plain {
					if m := call.FindString(s[top.from:i]); m != "" {
						t.Errorf("%s:%d: %q inside a plain template string would show as text; make the outer string html`…`", f, line, strings.TrimSpace(m))
					}
				}
				st = st[:len(st)-1]
			}
		}
	}
}
