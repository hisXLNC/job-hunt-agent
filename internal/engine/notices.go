package engine

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Notice is one thing Job Hunt told the person: a fresh strong role, someone
// who wrote, a new version, a problem. The newest fifty are kept so they can
// be read later under the bell, whether or not a notification was shown.
type Notice struct {
	ID    int64  `json:"id"`
	At    int64  `json:"at"`
	Kind  string `json:"kind"` // role, mail, app, problem
	Title string `json:"title"`
	Text  string `json:"text"`
	Page  string `json:"page"` // the part of Job Hunt it opens, like "#/roles/12"
	Read  bool   `json:"read"`
}

const noticesKept = 50

type noticeBook struct {
	Next int64    `json:"next"`
	List []Notice `json:"list"` // newest first
}

var noticeMu sync.Mutex

func (e *Engine) noticeBook() noticeBook {
	var b noticeBook
	e.S.Get("notices", &b)
	return b
}

// Keep puts a notice under the bell. The same notice is not kept twice while
// the first is still unread.
func (e *Engine) Keep(kind, title, text, page string) {
	if !strings.HasPrefix(page, "#/") {
		page = "#/today"
	}
	noticeMu.Lock()
	defer noticeMu.Unlock()
	b := e.noticeBook()
	for _, n := range b.List {
		if !n.Read && n.Title == title && n.Text == text && n.Page == page {
			return
		}
	}
	b.Next++
	b.List = append([]Notice{{ID: b.Next, At: e.Now().Unix(), Kind: kind, Title: title, Text: text, Page: page}}, b.List...)
	if len(b.List) > noticesKept {
		b.List = b.List[:noticesKept]
	}
	e.S.Set("notices", b)
	e.S.Changed("notices")
}

// dropNotice takes back a notice that turned out to be about nothing.
func (e *Engine) dropNotice(page, title, text string) {
	noticeMu.Lock()
	defer noticeMu.Unlock()
	b := e.noticeBook()
	n := len(b.List)
	b.List = slices.DeleteFunc(b.List, func(x Notice) bool { return x.Page == page && x.Title == title && x.Text == text })
	if len(b.List) != n {
		e.S.Set("notices", b)
		e.S.Changed("notices")
	}
}

// Notices lists what is kept under the bell, newest first, and how many are unread.
func (e *Engine) Notices() ([]Notice, int) {
	b := e.noticeBook()
	unread := 0
	for _, n := range b.List {
		if !n.Read {
			unread++
		}
	}
	return b.List, unread
}

// UnreadNotices is the number on the bell.
func (e *Engine) UnreadNotices() int {
	_, n := e.Notices()
	return n
}

// ReadNotices marks one notice as read, or all of them when id is 0.
func (e *Engine) ReadNotices(id int64) {
	noticeMu.Lock()
	defer noticeMu.Unlock()
	b := e.noticeBook()
	changed := false
	for i := range b.List {
		if (id == 0 || b.List[i].ID == id) && !b.List[i].Read {
			b.List[i].Read, changed = true, true
		}
	}
	if changed {
		e.S.Set("notices", b)
		e.S.Changed("notices")
	}
}

// noticeKind says what a notice is about from the page it opens.
func noticeKind(page string) string {
	switch {
	case strings.HasPrefix(page, "#/roles"):
		return "role"
	case strings.HasPrefix(page, "#/replies"), strings.HasPrefix(page, "#/people"):
		return "mail"
	}
	return "app"
}

// keepProblem puts a "Needs attention" problem under the bell, opening the
// page where it can be dealt with.
func (e *Engine) keepProblem(text string) {
	page := "#/settings/computer"
	if strings.Contains(text, "Settings → Connections") || strings.Contains(text, "phone notice") {
		page = "#/settings/connections"
	}
	e.Keep("problem", "Needs attention", text, page)
}

// Theme is how the pages are coloured: "light", "dark", or "system" to
// follow what Windows is set to.
func (e *Engine) Theme() string {
	switch t := e.S.GetString("theme"); t {
	case "dark", "system":
		return t
	}
	return "light"
}

// Look is how the screens are laid out, apart from light or dark: the menu's
// colour, how tall rows are, whether blocks sit in boxes, and the colour of
// buttons and links.
type Look struct {
	Menu   string `json:"menu"`   // light (the menu takes the page's own colours) or dark
	Rows   string `json:"rows"`   // roomy or compact
	Page   string `json:"page"`   // boxes or open
	Colour string `json:"colour"` // blue, green, plum or slate
}

// The parts of a look: where each is kept and what it may be, the first being
// what it is until the person chooses.
var lookParts = []struct {
	key string
	of  func(*Look) *string
	any []string
}{
	{"look_menu", func(l *Look) *string { return &l.Menu }, []string{"light", "dark"}},
	{"look_rows", func(l *Look) *string { return &l.Rows }, []string{"roomy", "compact"}},
	{"look_page", func(l *Look) *string { return &l.Page }, []string{"boxes", "open"}},
	{"look_colour", func(l *Look) *string { return &l.Colour }, []string{"blue", "green", "plum", "slate"}},
}

func (e *Engine) Look() Look {
	var l Look
	for _, x := range lookParts {
		*x.of(&l) = x.any[0]
		if v := e.S.GetString(x.key); slices.Contains(x.any, v) {
			*x.of(&l) = v
		}
	}
	return l
}

// SetLook changes the parts named; an empty part stays as it is. A value it
// does not know is refused, and then nothing is changed.
func (e *Engine) SetLook(in Look) error {
	for _, x := range lookParts {
		if v := *x.of(&in); v != "" && !slices.Contains(x.any, v) {
			return fmt.Errorf("choose one of %s", strings.Join(x.any, ", "))
		}
	}
	for _, x := range lookParts {
		v := *x.of(&in)
		if v == "" {
			continue
		}
		if err := e.S.Set(x.key, v); err != nil {
			return err
		}
	}
	e.S.Changed("status")
	return nil
}

func (e *Engine) SetTheme(t string) error {
	if t != "dark" && t != "system" {
		t = "light"
	}
	err := e.S.Set("theme", t)
	e.S.Changed("status")
	return err
}
