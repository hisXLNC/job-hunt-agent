package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"jobhunt/internal/sources"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// The searches run on Apify cost money for every posting they bring. What
// holds them back is therefore what they cost: Apify is asked what the
// account has used this month, every search asks for only as much as the
// month so far has room for, and at the person's limit nothing more is asked.

const (
	apifyMonthUSD = 25 // the most a month, unless the person says otherwise
	apifyAtOnce   = 3  // runs going at the same time
	// A search reaches a little past the last one: postings can show up late.
	// A quick check, which runs often and pays each time, reaches less far, and
	// never back over a night: that is the full search's work.
	apifyOverlap      = 2 * time.Hour
	apifyQuickOverlap = 30 * time.Minute
	apifyQuickMost    = 6 * time.Hour
	careerEvery       = 20 * time.Hour
	careerWaits       = 3 * 24 * time.Hour // after this long the feed's cost is kept back for it
	apifyLeastCap     = 0.05               // a run is not started with less than this to spend
	apifySpendKey     = "apify_spend"
)

func (k SourceKeys) apifyMonth() float64 {
	if k.ApifyMonth > 0 {
		return k.ApifyMonth
	}
	return apifyMonthUSD
}

// apifyPace says what may be asked of Apify, given what was spent, the limit
// and how much of the month is gone (0 to 1): how long to leave between quick
// checks (0 = none for now) and whether a full search may ask.
func apifyPace(spent, limit, gone float64) (quickEvery time.Duration, full bool) {
	if spent >= limit {
		return 0, false
	}
	// A tenth of the limit is a head start for the first days.
	switch ahead := spent / (limit * min(0.1+gone, 1)); {
	case ahead <= 1:
		return time.Hour, true
	case ahead <= 1.25:
		return 2 * time.Hour, true
	case ahead <= 1.5:
		return 4 * time.Hour, true
	}
	return 0, true
}

// apifyRoom is what may be spent now, in US dollars, for the limit to last the
// month: the part of it that has come due, less what was spent.
func apifyRoom(spent, limit, gone float64) float64 {
	return limit*min(0.1+gone, 1) - spent
}

// spendSaid is what Apify last said one account had used.
type spendSaid struct {
	USD  float64 `json:"usd"`
	From int64   `json:"from"`
	To   int64   `json:"to"`
	At   int64   `json:"at"`
	Fail bool    `json:"fail,omitempty"` // it would not say, since
}

// spendID names an account in the stored figures without holding its token.
func spendID(token string) string {
	h := sha256.Sum256([]byte("spend:" + token))
	return hex.EncodeToString(h[:6])
}

func (e *Engine) spends() map[string]spendSaid {
	m := map[string]spendSaid{}
	e.S.Get(apifySpendKey, &m)
	return m
}

// apifySaid is the figure for the settings page, in words too.
func (e *Engine) apifySaid(token string) (float64, string) {
	s, ok := e.spends()[spendID(token)]
	switch {
	case token == "" || !ok:
		return 0, ""
	case s.Fail:
		return s.USD, "Apify didn't say what has been spent this month, so quick checks leave it alone and the limit can't be kept on full searches."
	case e.Now().Unix() > s.To:
		return 0, ""
	}
	return s.USD, fmt.Sprintf("$%.2f used on Apify since %s.", s.USD, time.Unix(s.From, 0).Format("2 January"))
}

// askSpend asks Apify what the account has used this month, and keeps it.
func (e *Engine) askSpend(ctx context.Context, token string) (spendSaid, bool) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	got, err := e.Src.SpentOnApify(cctx, token)
	if ctx.Err() != nil {
		return spendSaid{}, false
	}
	e.srcMu.Lock()
	defer e.srcMu.Unlock()
	m := e.spends()
	s := m[spendID(token)]
	if err != nil {
		trace.Log("search", "apify did not say what was spent: %v", err)
		s.Fail = true
	} else {
		s = spendSaid{USD: got.USD, From: got.From.Unix(), To: got.To.Unix(), At: e.Now().Unix()}
	}
	m[spendID(token)] = s
	e.S.Set(apifySpendKey, m)
	return s, err == nil
}

// apifyAsk is one run: the titles in it and what came back.
type apifyAsk struct {
	titles []titleAt
	posts  []sources.Posting
	err    error
}

// lastKey marks up to when everything about a title has been asked for;
// quickKey, when a quick check last asked for it.
func lastKey(t titleAt) string  { return strings.ToLower(t.Title + "|" + t.At.Town) }
func quickKey(t titleAt) string { return "quick:" + lastKey(t) }

// apifyWithin is how far back a title is asked for.
func apifyWithin(kind string, t titleAt, last map[string]int64, now time.Time, within time.Duration) time.Duration {
	ago := func(at int64) time.Duration { return now.Sub(time.Unix(at, 0)) }
	if kind == "fast" {
		if at := max(last[lastKey(t)], last[quickKey(t)]); at > 0 {
			return min(ago(at)+apifyQuickOverlap, apifyQuickMost)
		}
		return apifyQuickMost
	}
	// A search told to look a week back or more does.
	if at := last[lastKey(t)]; at > 0 && within < 7*24*time.Hour {
		return min(ago(at)+apifyOverlap, 14*24*time.Hour)
	}
	return within
}

// searchApify asks one of the searches on Apify for the person's titles. Each
// title is asked only for what is new since it was last searched there, which
// is both sooner and cheaper than asking for a whole day each time.
func (e *Engine) searchApify(ctx context.Context, id, kind string, k SourceKeys, titles []titleAt, within time.Duration, stats *RunStats, fresh *[]int64, note func(place string, seen, added int)) {
	src, keys, now, p := keyedSources[id], k.forSources(), e.Now(), e.S.Profile()
	st := e.sourceStates()[id]
	if id == "careerfeed" && now.Unix()-st.Last["*"] < int64(careerEvery/time.Second) {
		return // once a day
	}

	// How many runs: the day's requests first, then what the month allows.
	limit := k.limit(id)
	perFull := perSearch(limit, len(e.Schedule().Full), false)
	n := min(len(titles), perFull, limit-st.Used)
	if kind == "fast" {
		n = min(len(titles), perSearch(limit, 1, true), limit-st.Used-perFull) // a full search's share is kept back
	}
	if n <= 0 {
		return
	}
	spent, known := e.askSpend(ctx, keys.ApifyToken(id))
	if ctx.Err() != nil {
		return
	}
	every, full := time.Duration(0), true // not known: full searches only
	if known {
		every, full = apifyPace(spent.USD, k.apifyMonth(), float64(now.Unix()-spent.From)/float64(spent.To-spent.From))
	}
	room := apifyRoom(spent.USD, k.apifyMonth(), float64(now.Unix()-spent.From)/float64(max(spent.To-spent.From, 1)))
	if kind == "fast" && (every == 0 || now.Unix()-st.FastAt < int64(every/time.Second)) {
		return
	}
	if !full {
		stats.missed(id, fmt.Sprintf("%s is left alone: the $%.0f a month you allow for Apify is used until %s", src.name, k.apifyMonth(), time.Unix(spent.To, 0).Format("2 January")))
		return
	}

	// As many titles as there is room for. The rest keep their turn.
	if known {
		cost := keys.ApifyCost(id)
		if id != "careerfeed" && keys.Has("careerfeed") && !k.off("careerfeed") && keys.ApifyToken("careerfeed") == keys.ApifyToken(id) &&
			now.Unix()-e.sourceStates()["careerfeed"].Last["*"] >= int64(careerWaits/time.Second) {
			room -= keys.ApifyCost("careerfeed") // it costs more at once, and would never get its turn
		}
		if kind == "fast" {
			room -= float64(perFull) * cost // the next full search comes first
		}
		left := k.apifyMonth() - spent.USD
		n = min(n, int(max(room, 0)/cost), int(left/apifyLeastCap))
		if n <= 0 {
			trace.Log("search", "%s waits: $%.2f of $%.0f spent on Apify", id, spent.USD, k.apifyMonth())
			if kind == "full" {
				stats.missed(id, fmt.Sprintf("%s waits, so that the $%.0f a month you allow for Apify lasts until %s", src.name, k.apifyMonth(), time.Unix(spent.To, 0).Format("2 January")))
			}
			return
		}
		// All the runs of this search together stay inside the limit.
		runs := n
		if id == "careerfeed" || kind == "fast" && keys.OneRun(id) {
			runs = 1
		}
		keys.ApifyCap = left / float64(runs)
	}

	// How far back each title is asked for: to when it last was.
	query := func(t titleAt) sources.Query {
		q := keyedQuery(p, t.Title, t.At.Town, apifyWithin(kind, t, st.Last, now, within))
		if id == "careerfeed" {
			q.Within = 7 * 24 * time.Hour
			if since := st.Last["*"]; since > 0 && now.Unix()-since < 25*3600 {
				q.Within = 24 * time.Hour
			}
		}
		return q
	}
	var asks []*apifyAsk
	switch pick := turnOf(titles, st.Turn, n); {
	case id == "careerfeed", kind == "fast" && keys.OneRun(id):
		asks = []*apifyAsk{{titles: titles}}
	default:
		for _, t := range pick {
			asks = append(asks, &apifyAsk{titles: []titleAt{t}})
		}
	}

	run := func(a *apifyAsk) {
		var qs []sources.Query
		for _, t := range a.titles {
			qs = append(qs, query(t))
		}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Minute) // a run takes a minute or two
		defer cancel()
		a.posts, a.err = e.Src.FindKeyedAll(cctx, id, keys, qs)
	}
	places := searchedPlaces(p)
	seen, added, used, misses, answered := 0, 0, 0, 0, false
	why, rest, asked := "", time.Duration(0), false
	last := map[string]int64{}
	for at := 0; at < len(asks) && ctx.Err() == nil && misses < 2 && rest == 0; at += apifyAtOnce {
		batch := asks[at:min(at+apifyAtOnce, len(asks))]
		e.Report(ctx, at, len(asks), src.name)
		var wg sync.WaitGroup
		for _, a := range batch {
			stats.Looked++
			used++
			wg.Add(1)
			go func() { defer wg.Done(); run(a) }()
		}
		wg.Wait()
		for _, a := range batch {
			label := "all your titles"
			if len(a.titles) == 1 {
				label = a.titles[0].label(places[0])
			}
			stats.reading(id, label)
			if a.err != nil {
				if ctx.Err() != nil {
					break
				}
				w, r := keyedPlain(id, a.err)
				if e.throughByItself(id, a.err) {
					trace.Log("search", "%s turned away this country; it goes through the VPN from now on", id)
					continue
				}
				why, rest, asked = e.blockedPlain(id, a.err, w), max(rest, r), asked || errors.Is(a.err, sources.ErrOutOfRequests)
				stats.missed(id, why)
				trace.Log("search", "%s, %q: %v", id, label, a.err)
				misses++
				if len(a.posts) == 0 {
					continue
				}
			} else {
				answered = true
				for _, t := range a.titles {
					if kind == "fast" {
						last[quickKey(t)] = now.Unix()
						// All of it is asked for up to now only if this reached back to the mark.
						if at := st.Last[lastKey(t)]; at == 0 || now.Sub(time.Unix(at, 0)) > apifyQuickMost {
							continue
						}
					}
					last[lastKey(t)] = now.Unix()
				}
			}
			got := e.takeFound(a.posts, src.name, p, stats, fresh)
			stats.saw(id, len(a.posts), got)
			seen, added = seen+len(a.posts), added+got
			note(src.name+": "+label, len(a.posts), got)
		}
	}
	if why != "" {
		stats.Problems = append(stats.Problems, why)
	}
	e.setSourceState(id, func(s *SourceState) {
		s.Used += used
		if len(asks) > 1 || len(titles) == 1 {
			s.Turn = (s.Turn + used) % len(titles)
		}
		if kind == "fast" {
			s.FastAt = now.Unix()
		}
		// Only the titles still searched are remembered.
		keep := map[string]int64{}
		for _, t := range titles {
			for _, k := range []string{lastKey(t), quickKey(t)} {
				if at := max(s.Last[k], last[k]); at > 0 {
					keep[k] = at
				}
			}
		}
		if id == "careerfeed" {
			keep = map[string]int64{"*": s.Last["*"]}
			if answered {
				keep["*"] = now.Unix()
			}
		}
		s.Last = keep
		if answered {
			s.At, s.Seen, s.New = now.Unix(), seen, added
		}
		if why != "" {
			s.Error, s.ErrorAt = why, now.Unix()
			if rest > 0 {
				s.RestUntil, s.Asked = now.Add(rest).Unix(), asked
			}
		} else if answered {
			s.Error, s.ErrorAt, s.RestUntil = "", 0, 0
		}
	})
	if used > 0 && id == "careerfeed" && answered {
		e.S.Log(store.Activity{Kind: "source", Text: fmt.Sprintf("Read employers' career sites through Apify: %d postings, %d new", seen, added)})
	}
}
