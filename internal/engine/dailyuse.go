package engine

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"jobhunt/internal/llm"
)

// ---- how much Claude is asked in a day --------------------------------------------------
//
// A subscription has no price per request, so nothing used to stop Job Hunt
// from asking too much: a fault once sent thousands of requests a day, unseen.
// Now a day has a limit. Work Job Hunt starts by itself stops there until
// midnight. What the person asks for, and reading replies in their inbox,
// goes on, up to twice the limit, so that a fault there ends too.

// usualCalls is the limit until the person sets another. A busy day of
// searching stays well under it.
const usualCalls = 400

type byItselfKey struct{}

// goItself runs a job Job Hunt starts on its own, as Go does. Its requests to
// Claude are the ones that stop at the day's limit.
func (e *Engine) goItself(name, doing string, fn func(ctx context.Context) error) bool {
	return e.Go(name, doing, func(ctx context.Context) error {
		return fn(context.WithValue(ctx, byItselfKey{}, true))
	})
}

func byItself(ctx context.Context) bool { b, _ := ctx.Value(byItselfKey{}).(bool); return b }

type unaskedKey struct{}

// unasked marks work that Job Hunt starts by itself and that the day's limit
// doesn't stop, such as reading replies. Like all its own work it asks nothing
// while the sign-in to Claude has run out.
func unasked(ctx context.Context) context.Context { return context.WithValue(ctx, unaskedKey{}, true) }

func ownWork(ctx context.Context) bool {
	b, _ := ctx.Value(unaskedKey{}).(bool)
	return b || byItself(ctx)
}

// signedOut tells the person, once a day, that Claude needs them.
func (e *Engine) signedOut(string) {
	e.S.Changed("connections", "today")
	if day := dayStart(e.Now()).Unix(); e.S.GetInt("usetold:signin") != day {
		e.S.Set("usetold:signin", day)
		e.Say(false, "Job Hunt can't reach Claude", "Sign in to Claude again",
			"Claude doesn't accept the sign-in on this computer any more, so new roles and messages wait unread. Press Sign in to Claude under Settings, Connections, Claude. What waited is read by itself afterwards.", "#/settings/connections?open=claude")
	}
}

// claudeBack starts what waited for the person to sign in again.
func (e *Engine) claudeBack() {
	e.readFresh()
	e.S.Set("usetold:signin", 0)
	for _, chore := range []string{"mail", "leads-read"} {
		e.S.Set("chore:"+chore, 0)
	}
	e.S.Changed("connections", "today")
}

// SigningIn is called when the person opens Claude's sign-in, SignedIn when
// Claude Code says it is signed in.
func (e *Engine) SigningIn() { e.meter.WakeSoon(90 * time.Second) }
func (e *Engine) SignedIn() {
	if out, _ := e.meter.SignInNeeded(); out && e.LLM().Engine == "claude-code" {
		e.meter.Fresh()
		e.claudeBack()
	}
}

// callsLimit is the most requests to Claude in a day; 0 for no limit.
func (set LLMSettings) callsLimit() int {
	if set.Engine == "demo" && set.DailyCalls == 0 {
		return 0 // sample answers cost nothing
	}
	return set.callsSetting()
}

// callsSetting is the limit as the settings page shows it.
func (set LLMSettings) callsSetting() int {
	if set.DailyCalls == 0 {
		return usualCalls
	}
	return max(set.DailyCalls, 0)
}

func (e *Engine) callsToday() int { return e.S.ClaudeUsage(dayStart(e.Now()).Unix()).Calls }

// doneForToday says whether the day's limit is reached, so Job Hunt starts
// nothing more by itself that needs Claude.
func (e *Engine) doneForToday() bool {
	limit := e.LLM().callsLimit()
	return limit > 0 && e.callsToday() >= limit
}

// enoughToday refuses a request that would go over the day's limit.
func (e *Engine) enoughToday(ctx context.Context, req llm.Request) error {
	limit := e.LLM().callsLimit()
	if limit == 0 || req.Task == "test" {
		return nil
	}
	own := byItself(ctx)
	if !own {
		limit *= 2
	}
	if e.callsToday() < limit {
		return nil
	}
	msg := fmt.Sprintf("today's limit of %d requests to Claude is reached. It goes on after midnight", limit)
	if !own {
		msg = fmt.Sprintf("Job Hunt has asked Claude %d times today, twice the limit you set. It goes on after midnight; the limit is under Settings → Connections → Claude", limit)
	}
	return &llm.LimitError{Msg: msg, Until: dayStart(e.Now()).AddDate(0, 0, 1), Quiet: own}
}

const (
	jumpFrom   = 100 // fewer requests than this in a day are never remarked on
	jumpTimes  = 3   // times an ordinary day
	jumpDays   = 3   // days with requests needed before a day can be called ordinary
	failedFrom = 30  // failed requests in a day before they are remarked on
)

// watchUse tells the person, once a day for each, that the day's limit is
// reached, that Claude is asked far more than on an ordinary day, or that
// most requests fail.
func (e *Engine) watchUse(now time.Time) {
	set := e.LLM()
	if set.Engine == "" || set.Engine == "demo" && set.DailyCalls == 0 {
		return
	}
	start := dayStart(now)
	u := e.S.ClaudeUsage(start.Unix())
	page := "#/settings/connections?open=claude"
	once := func(what string) bool {
		key, day := "usetold:"+what, start.Unix()
		if e.S.GetInt(key) == day {
			return false
		}
		e.S.Set(key, day)
		return true
	}
	if limit := set.callsLimit(); limit > 0 && u.Calls >= limit {
		if once("limit") {
			once("jump") // the same news
			e.Say(false, "Job Hunt is done with Claude for today", "Today's limit for Claude is reached",
				fmt.Sprintf("Job Hunt has asked Claude %d times today%s. New roles are still found and are read after midnight. What you press yourself goes on.", u.Calls, e.mostlyFor(start, u.Calls)), page)
		}
		return
	}
	if u.Errors >= failedFrom && u.Errors*2 > u.Calls && once("failed") {
		e.Say(false, "Many of Job Hunt's requests to Claude fail", "Many requests to Claude fail today",
			fmt.Sprintf("%d of %d failed. Press Test it under Settings, Connections, Claude to see why.", u.Errors, u.Calls), page)
	}
	if u.Calls < jumpFrom {
		return
	}
	if usual, ok := e.usualDay(start); ok && u.Calls > jumpTimes*max(usual, 1) && once("jump") {
		e.Say(false, "Job Hunt is asking Claude far more than usual", "Claude is asked far more than usual today",
			fmt.Sprintf("%d requests so far%s. An ordinary day is about %d. If you didn't expect this, pause searching or set a lower limit.", u.Calls, e.mostlyFor(start, u.Calls), usual), page)
	}
}

// usualDay is how many requests an ordinary day of the last two weeks had: the
// middle one, so one runaway day doesn't make another look ordinary.
func (e *Engine) usualDay(today time.Time) (int, bool) {
	var days []int
	for i := 1; i <= 14; i++ {
		from, to := today.AddDate(0, 0, -i), today.AddDate(0, 0, 1-i)
		if n := e.S.ClaudeUsage(from.Unix()).Calls - e.S.ClaudeUsage(to.Unix()).Calls; n > 0 {
			days = append(days, n)
		}
	}
	if len(days) < jumpDays {
		return 0, false
	}
	slices.Sort(days)
	return days[len(days)/2], true
}

// mostlyFor names what took more than half of the requests since a moment:
// ", 310 of them for reading roles"; "" when nothing did.
func (e *Engine) mostlyFor(since time.Time, all int) string {
	most, n := e.S.ClaudeMostly(since.Unix())
	if n*2 <= all {
		return ""
	}
	words := map[string]string{"read_role": "reading roles", "read_roles": "reading roles", "mail": "reading your mail", "tailor": "tailoring your CV",
		"letter": "writing letters", "employer_sites": "employers' websites", "area": "the towns around your city", "about_employers": "describing employers"}[most]
	if words == "" {
		words = strings.ReplaceAll(most, "_", " ")
	}
	return fmt.Sprintf(", %d of them for %s", n, words)
}
