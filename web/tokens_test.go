package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The pages' own code: everything that draws, outside the phone's pages.
func pageCode(t *testing.T) string {
	t.Helper()
	var all strings.Builder
	for _, pat := range []string{"*.js", "pages/*.js"} {
		names, err := fs.Glob(FS, pat)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			all.WriteString(read(t, n))
		}
	}
	return all.String()
}

var (
	hexColour = regexp.MustCompile(`#(?:[0-9A-Fa-f]{8}|[0-9A-Fa-f]{6}|[0-9A-Fa-f]{3})\b`)
	rawSize   = regexp.MustCompile(`font-size:\s*[0-9.]`)
	rawFont   = regexp.MustCompile(`font:\s*[0-9]`)
	ownShade  = regexp.MustCompile(`rgba?\(|gradient\(`)
	inline    = regexp.MustCompile(`style="`)
)

// The look is named once, in tokens.css. What is counted here is everything
// that still goes round it: a colour, a text size, a shadow or a gradient
// written out in app.css, and styles written into the pages one at a time.
// Each number is how many are left. It may only go down: when you take some
// out, lower it to the new count; a change that adds one fails here, and the
// answer is to use a name from tokens.css (or add the name there).
func TestTheLookIsNamedOnce(t *testing.T) {
	css, js := read(t, "app.css"), pageCode(t)
	// The phone's pages started on this look, so nothing of theirs goes round it.
	phone, phoneCode := read(t, "phone/phone.css"), read(t, "phone/phone.js")
	for _, c := range []struct {
		what  string
		found int
		most  int
	}{
		{"colours written out in app.css", len(hexColour.FindAllString(css, -1)), 49},
		{"shades and gradients written out in app.css", len(ownShade.FindAllString(css, -1)), 5},
		{"text sizes written out in app.css", len(rawSize.FindAllString(css, -1)) + len(rawFont.FindAllString(css, -1)), 12},
		{"colours written out in the pages", len(hexColour.FindAllString(js, -1)), 12},
		{"text sizes written into the pages", len(rawSize.FindAllString(js, -1)), 6},
		{"styles written into the pages one at a time", len(inline.FindAllString(js, -1)), 371},
		{"colours written out in the phone's pages", len(hexColour.FindAllString(phone, -1)) + len(ownShade.FindAllString(phone, -1)), 0},
		{"text sizes written out in the phone's pages", len(rawSize.FindAllString(phone, -1)) + len(rawFont.FindAllString(phone, -1)), 0},
		{"styles written into the phone's pages one at a time", strings.Count(phoneCode, "style:") + strings.Count(phoneCode, ".style."), 0},
	} {
		if c.found > c.most {
			t.Errorf("%s: %d, and there were %d. Use a name from tokens.css instead of a new one.", c.what, c.found, c.most)
		}
		if c.found < c.most {
			t.Errorf("%s: down to %d from %d. Lower the number in this test to %d so it stays down.", c.what, c.found, c.most, c.found)
		}
	}
}

// "Match Windows" repeats the dark lists inside a media rule, since CSS has
// no way to say it once. The copies must stay the same.
func TestMatchWindowsIsTheSameDark(t *testing.T) {
	css := read(t, "tokens.css")
	body := func(sel string) string {
		i := strings.Index(css, sel+"{")
		if i < 0 {
			t.Fatalf("tokens.css has no %s", sel)
		}
		rest := css[i+len(sel)+1:]
		return rest[:strings.Index(rest, "}")]
	}
	for _, more := range []string{"", "[data-accent=green]", "[data-accent=plum]", "[data-accent=slate]"} {
		dark, system := body(":root[data-theme=dark]"+more), body(":root[data-theme=system]"+more)
		if dark != system {
			t.Errorf("dark%s and match-Windows%s differ:\n%s\n%s", more, more, dark, system)
		}
	}
}

// The typeface is the program's own file: nothing about the look is fetched
// from anywhere else (the pages' rules forbid it, so it would silently fail).
func TestTheTypefaceTravelsWithTheProgram(t *testing.T) {
	css := read(t, "tokens.css")
	urls := regexp.MustCompile(`url\(([^)]+)\)`).FindAllStringSubmatch(css+read(t, "app.css"), -1)
	if len(urls) == 0 {
		t.Fatal("tokens.css names no font file")
	}
	for _, u := range urls {
		name := strings.Trim(u[1], `"'`)
		if _, err := FS.ReadFile(name); err != nil {
			t.Errorf("%s is not a file in the program: %v", name, err)
		}
	}
	if _, err := FS.ReadFile("fonts/OFL.txt"); err != nil {
		t.Error("the typeface's licence (fonts/OFL.txt) must travel with it")
	}
	if !strings.Contains(read(t, "index.html"), `href="tokens.css"`) {
		t.Error("index.html must load tokens.css before app.css")
	}
}
