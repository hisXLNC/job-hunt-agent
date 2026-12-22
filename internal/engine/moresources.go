package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"jobhunt/internal/sources"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
	"jobhunt/internal/vpn"
)

// More places to find jobs: the three job searches that take a key the
// person gets for themselves (Adzuna, Jooble, Google for Jobs), and the
// job-alert e-mails that job sites send to the person's inbox.
//
// The keys are kept under "sourcekeys" and never leave this file except to
// be handed to the service they belong to: what the pages are shown says
// only whether a key is there.

const (
	sourceKeysKey  = "sourcekeys"
	sourceStateKey = "sourcestate"

	// The kinds of source Radar lists, beside the ids of the title searches.
	srcBoards = "boards"
	srcSites  = "sites"
	srcAlerts = "alerts"
)

// SourceKeys is what the person saved for the searches that take a key.
type SourceKeys struct {
	AdzunaID    string   `json:"adzuna_id,omitempty"`
	AdzunaKey   string   `json:"adzuna_key,omitempty"`
	AdzunaPaid  bool     `json:"adzuna_paid,omitempty"` // a paid licence, not the test key
	Jooble      string   `json:"jooble,omitempty"`
	VPN         string   `json:"vpn,omitempty"`        // a WireGuard file (vpn.go)
	Through     []string `json:"through,omitempty"`    // the sources whose requests go through it
	OldVPN      string   `json:"adzuna_vpn,omitempty"` // 26.11.55 kept the file for Adzuna alone
	JSearch     string   `json:"jsearch,omitempty"`
	JSearchFrom string   `json:"jsearch_from,omitempty"` // "rapidapi" or "openwebninja"
	SerpApi     string   `json:"serpapi,omitempty"`      // a SerpApi private key, for Google for Jobs
	Apify       string   `json:"apify,omitempty"`        // an Apify API token
	ApifyActor  string   `json:"apify_actor,omitempty"`  // the scraper; empty means the default
	ApifyIndeed string   `json:"apify_indeed,omitempty"` // the Apify token Indeed is searched with
	IndeedActor string   `json:"indeed_actor,omitempty"` // the Indeed scraper; empty means the default
	// ApifyCareers is the Apify token the feed of employers' career sites is read with.
	ApifyCareers string `json:"apify_careers,omitempty"`
	// ApifyMonth is the most to spend on Apify a month, in US dollars; 0 = the usual.
	ApifyMonth float64        `json:"apify_month,omitempty"`
	Off        []string       `json:"off,omitempty"`   // sources switched off: "adzuna", "jooble", "jsearch", "serpapi", "alerts"
	Limit      map[string]int `json:"limit,omitempty"` // most requests a day, where the person set one
	// Indeed: search Indeed through the person's Claude connector. Off
	// unless the person turns it on (see indeed.go).
	Indeed bool `json:"indeed,omitempty"`
}

func (k SourceKeys) forSources() sources.Keys {
	return sources.Keys{AdzunaID: k.AdzunaID, AdzunaKey: k.AdzunaKey, Jooble: k.Jooble, JSearch: k.JSearch, JSearchFrom: k.JSearchFrom, SerpApi: k.SerpApi, Apify: k.Apify, ApifyActor: k.ApifyActor, ApifyIndeed: k.ApifyIndeed, IndeedActor: k.IndeedActor, ApifyCareers: k.ApifyCareers}
}

func (k SourceKeys) off(id string) bool {
	for _, x := range k.Off {
		if x == id {
			return true
		}
	}
	return false
}

func (k SourceKeys) limit(id string) int {
	if n := k.Limit[id]; n > 0 {
		return n
	}
	return k.usual(id)
}

// adzunaPaidPerDay is how often Adzuna is asked on a paid licence, unless the
// person says otherwise: what it was asked before its test key was known to run out.
const adzunaPaidPerDay = 200

// usual is how often a source is asked a day when the person set no number.
func (k SourceKeys) usual(id string) int {
	if id == "adzuna" && k.AdzunaPaid {
		return adzunaPaidPerDay
	}
	return keyedSources[id].perDay
}

func (e *Engine) sourceKeys() SourceKeys {
	var k SourceKeys
	e.S.Get(sourceKeysKey, &k)
	if k.OldVPN != "" && k.VPN == "" {
		k.VPN, k.Through, k.OldVPN = k.OldVPN, append(k.Through, "adzuna"), ""
	}
	return k
}

// keyedSource is what Job Hunt knows about one search that takes a key.
type keyedSource struct {
	name   string
	about  string
	get    string // where a key comes from, in plain words
	link   string // the page that gives one
	perDay int    // requests a day that fit the free plan
	fast   bool   // can be asked for today's postings only, so a quick check may use it
}

var keyedSources = map[string]keyedSource{
	// The developer key is for testing: a few hundred requests, then Adzuna asks for a paid licence.
	"adzuna": {name: "Adzuna", perDay: 25, fast: true,
		about: "A job search engine that gathers postings from job boards and employers' sites in 19 countries.",
		get:   "Free to try, not free to keep: the developer key gives a few hundred requests for testing, then Adzuna asks for a paid licence. Sign up on Adzuna's developer page and copy the Application ID and the Application Key. On the test key Job Hunt asks it at most 25 times a day; if you bought a licence, choose Paid licence under Plan.",
		link:  "https://developer.adzuna.com/signup"},
	"jooble": {name: "Jooble", perDay: 60,
		about: "Gathers listings from thousands of job sites. It shows a few lines of each posting; Job Hunt opens the posting for the rest.",
		get:   "Free. Fill in the short form on Jooble's API page and the key arrives by e-mail.",
		link:  "https://jooble.org/api/about"},
	"jsearch": {name: "Google for Jobs", perDay: 6, fast: true,
		about: "What Google shows when you search for jobs: postings from LinkedIn, Indeed, Glassdoor, ZipRecruiter and employers' own sites, read through a service called JSearch.",
		get:   "Subscribe to JSearch on RapidAPI (the free plan gives about 200 requests a month) and copy the key it shows as X-RapidAPI-Key. A key bought from OpenWeb Ninja works too.",
		link:  "https://rapidapi.com/letscrape-6bRBa3QguO5/api/jsearch"},
	// 250 searches a month on SerpApi's free plan: 8 a day keeps inside it. Google
	// for Jobs can't be asked for today's postings only, so quick checks leave it alone.
	"serpapi": {name: "Google for Jobs through SerpApi", perDay: 8,
		about: "The same Google for Jobs listings (LinkedIn, Indeed, Glassdoor, ZipRecruiter and employers' own sites), read through SerpApi instead of JSearch. Use either, or both.",
		get:   "SerpApi's free plan gives 250 searches a month; a search SerpApi already has from the last hour isn't counted. Sign up, then copy the private API key from your dashboard.",
		link:  "https://serpapi.com/manage-api-key"},
	// The number of requests is not what holds the searches on Apify back: what
	// they cost is (apifyspend.go).
	"apify": {name: "LinkedIn through Apify", perDay: 48, fast: true,
		about: "LinkedIn's own job search, run for you by a scraper on Apify: every posting comes with its whole description, and LinkedIn never sees Job Hunt asking. A full search asks for one title at a time; a quick check asks for all your titles in one request, about once an hour, and only for what is new since the last.",
		get:   "Apify charges per posting after its monthly credit (with the usual scraper, about $1 for 1,000 on a paid plan and $2 on the free one). Sign up, then copy your API token from Settings, API & Integrations.",
		link:  "https://console.apify.com/settings/integrations"},
	"apifyindeed": {name: "Indeed through Apify", perDay: 120, fast: true,
		about: "Indeed's own job search, run for you by a scraper on Apify: every posting comes with its whole description, and it needs nothing from your Claude account. One request is one title; a quick check asks for three, about once an hour.",
		get:   "The same Apify account and token as LinkedIn through Apify: leave the token empty here to use that one. Apify charges per posting after its free monthly credit (about 10 cents for 1,000 with the usual scraper).",
		link:  "https://console.apify.com/settings/integrations"},
	"careerfeed": {name: "Employers' career sites through Apify", perDay: 2,
		about: "A feed of postings taken straight from employers' own career sites (Workday, Greenhouse, iCIMS and many more), including employers you don't follow. It is asked once a day, for all your titles together, for at most 50 postings.",
		get:   "The same Apify account and token as LinkedIn through Apify: leave the token empty here to use that one. This one costs more, about 1.2 cents a posting, so at most 60 cents a day. Try it for two weeks, then see on Progress whether it finds good roles nothing else does.",
		link:  "https://console.apify.com/settings/integrations"},
}

// onApify says whether a source is a scraper run on Apify: slow to answer,
// paid per posting, and checked without a run when its token is saved.
func onApify(id string) bool { return id == "apify" || id == "apifyindeed" || id == "careerfeed" }

// SourceState is what happened the last time one of these was asked.
type SourceState struct {
	At        int64  `json:"at,omitempty"`         // when it last answered
	Seen      int    `json:"seen,omitempty"`       // postings it showed then
	New       int    `json:"new,omitempty"`        // of those, new
	Error     string `json:"error,omitempty"`      // why it did not answer, since
	ErrorAt   int64  `json:"error_at,omitempty"`   //
	RestUntil int64  `json:"rest_until,omitempty"` // left alone until then
	// Asked: the rest is the source's own doing (it has no requests left for
	// now), not a fault to mend such as a refused key or a country turned away.
	Asked  bool   `json:"asked,omitempty"`
	Day    string `json:"day,omitempty"`     // the day Used counts
	Used   int    `json:"used,omitempty"`    // requests made that day
	FastAt int64  `json:"fast_at,omitempty"` // the last quick check that asked it
	Turn   int    `json:"turn,omitempty"`    // which title is next, when not all fit in a day
	// Last is when each title was last searched on Apify, so that the next
	// search asks, and pays, only for what is new since.
	Last map[string]int64 `json:"last,omitempty"`
}

func (e *Engine) sourceStates() map[string]SourceState {
	st := map[string]SourceState{}
	e.S.Get(sourceStateKey, &st)
	return st
}

// setSourceState changes one source's state. The rest is read again first,
// since a search and the person's Test button may both be writing.
func (e *Engine) setSourceState(id string, change func(*SourceState)) SourceState {
	e.srcMu.Lock()
	defer e.srcMu.Unlock()
	st := e.sourceStates()
	s := st[id]
	if day := e.Now().Format("2006-01-02"); s.Day != day {
		s.Day, s.Used = day, 0
	}
	change(&s)
	st[id] = s
	e.S.Set(sourceStateKey, st)
	return s
}

// SourceKeyInput is what the Connections page sends for one source. An empty
// key or app ID keeps the saved one.
type SourceKeyInput struct {
	AppID string `json:"app_id"`
	Key   string `json:"key"`
	From  string `json:"from"`
	On    *bool  `json:"on"`
	Limit *int   `json:"limit"`
	// Month is the most to spend on Apify a month, in US dollars.
	Month *float64 `json:"month"`
}

func tidyKey(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) > 300 || strings.ContainsAny(s, " \t\r\n\"'<>") {
		return "", errors.New("that doesn't look like a key. Copy it again, without spaces around it")
	}
	return s, nil
}

// SetSource saves what the person entered for one of the keyed searches, or
// switches job-alert e-mails on or off. A new key is tried first, with one
// small search: a key the service refuses is not saved (the one saved before
// stays). When the service cannot be reached the key is saved all the same,
// and warning says so.
func (e *Engine) SetSource(ctx context.Context, id string, in SourceKeyInput) (warning string, err error) {
	_, keyed := keyedSources[id]
	if !keyed && id != srcAlerts && id != srcIndeed {
		return "", store.ErrNotFound
	}
	if id == srcIndeed {
		if in.On == nil {
			return "", nil
		}
		if *in.On {
			if why := e.indeedReady(); why != "" {
				return "", errors.New(strings.TrimSuffix(why, "."))
			}
		}
		e.srcMu.Lock()
		k := e.sourceKeys()
		k.Indeed = *in.On
		err := e.S.Set(sourceKeysKey, k)
		e.srcMu.Unlock()
		if *in.On {
			e.setSourceState(id, func(s *SourceState) { s.Error, s.ErrorAt, s.RestUntil = "", 0, 0 })
		}
		e.S.Changed("connections", "runs", "status")
		return "", err
	}
	key, err := tidyKey(in.Key)
	if err != nil {
		return "", err
	}
	appID, err := tidyKey(in.AppID)
	if err != nil {
		return "", err
	}
	// apply puts what was entered into k; it reports whether the key changed.
	apply := func(k *SourceKeys) (bool, error) {
		changed := key != "" || appID != ""
		switch id {
		case "adzuna":
			// The plan: a paid licence is asked more often than the test key.
			// The number the page showed for the other plan is not taken as the person's own.
			if in.From == "paid" || in.From == "test" {
				if was := k.usual(id); (in.From == "paid") != k.AdzunaPaid {
					k.AdzunaPaid = in.From == "paid"
					if in.Limit != nil && *in.Limit == was {
						in.Limit = nil
						delete(k.Limit, id)
					}
				}
			}
			k.AdzunaID, k.AdzunaKey = firstOf(appID, k.AdzunaID), firstOf(key, k.AdzunaKey)
			if k.AdzunaID == "" || k.AdzunaKey == "" {
				return false, errors.New("Adzuna needs both its Application ID and its Application Key")
			}
		case "jooble":
			k.Jooble = firstOf(key, k.Jooble)
		case "serpapi":
			k.SerpApi = firstOf(key, k.SerpApi)
		case "apify":
			k.Apify = firstOf(key, k.Apify)
			if appID != "" {
				k.ApifyActor = appID
			}
		case "apifyindeed":
			// With nothing typed, the token saved for LinkedIn through Apify is used.
			k.ApifyIndeed = firstOf(key, k.ApifyIndeed, k.Apify)
			if appID != "" {
				k.IndeedActor = appID
			}
		case "careerfeed":
			k.ApifyCareers = firstOf(key, k.ApifyCareers, k.Apify, k.ApifyIndeed)
		case "jsearch":
			k.JSearch = firstOf(key, k.JSearch)
			// Nothing said (a switch or a limit only): the key stays with the
			// service it was saved for, and is never tried at the other.
			from := firstOf(k.JSearchFrom, sources.FromRapidAPI)
			if in.From == sources.FromRapidAPI {
				from = sources.FromRapidAPI
			}
			if in.From == sources.FromOpenWebNinja {
				from = sources.FromOpenWebNinja
			}
			changed = changed || (k.JSearch != "" && from != firstOf(k.JSearchFrom, sources.FromRapidAPI))
			k.JSearchFrom = from
		}
		if keyed && !k.forSources().Has(id) {
			return false, errors.New("paste the key first")
		}
		if in.On != nil {
			var off []string
			for _, x := range k.Off {
				if x != id {
					off = append(off, x)
				}
			}
			if !*in.On {
				off = append(off, id)
			}
			k.Off = off
		}
		if in.Month != nil && onApify(id) && *in.Month > 0 {
			k.ApifyMonth = min(max(*in.Month, 1), 1000)
		}
		if in.Limit != nil && keyed {
			if k.Limit == nil {
				k.Limit = map[string]int{}
			}
			delete(k.Limit, id)
			if n := *in.Limit; n > 0 && n != k.usual(id) {
				k.Limit[id] = min(n, 5000)
			}
		}
		return changed, nil
	}
	e.srcMu.Lock()
	try := e.sourceKeys()
	changed, err := apply(&try)
	e.srcMu.Unlock()
	if err != nil {
		return "", err
	}
	tried := false
	if keyed && changed && !(onApify(id) && key == "") {
		// Tried before it is kept. This happens outside the lock: trying
		// writes the source's state, which takes it too.
		before := e.sourceStates()[id]
		_, terr := e.tryKey(ctx, id, try.forSources(), false)
		switch {
		case terr == nil:
			tried = true
		case errors.Is(terr, sources.ErrKeyRefused):
			// The key saved before, if any, is untouched, and so is what is
			// known about it.
			e.setSourceState(id, func(s *SourceState) { s.Error, s.ErrorAt = before.Error, before.ErrorAt })
			why, _ := keyedPlain(id, terr)
			return "", errors.New(strings.Replace(why, "refused the key", "refused this key, so it was not saved", 1))
		case errors.Is(terr, sources.ErrOutOfRequests), errors.Is(terr, sources.ErrNoCountry):
			// The service accepted the key itself.
		default:
			why, _ := keyedPlain(id, terr)
			warning = "Saved, but Job Hunt could not try it just now (" + why + "). It is tried again on the next search"
		}
	}
	e.srcMu.Lock()
	k := e.sourceKeys()
	if _, err := apply(&k); err != nil {
		e.srcMu.Unlock()
		return "", err
	}
	err = e.S.Set(sourceKeysKey, k)
	e.srcMu.Unlock()
	if err != nil {
		return "", err
	}
	if tried || (!keyed && changed) || (in.On != nil && *in.On && !changed) {
		// A key that works, or being switched on again, is asking to try again.
		e.setSourceState(id, func(s *SourceState) { s.Error, s.ErrorAt, s.RestUntil = "", 0, 0 })
	}
	if keyed && changed {
		e.S.Log(store.Activity{Kind: "source", Text: "Saved a key for " + keyedSources[id].name})
	}
	e.S.Changed("connections", "runs", "status")
	return warning, nil
}

// ForgetSource removes the key saved for one search. Roles found there stay.
func (e *Engine) ForgetSource(id string) error {
	if _, ok := keyedSources[id]; !ok {
		return store.ErrNotFound
	}
	e.srcMu.Lock()
	k := e.sourceKeys()
	switch id {
	case "adzuna":
		k.AdzunaID, k.AdzunaKey = "", ""
	case "jooble":
		k.Jooble = ""
	case "jsearch":
		k.JSearch, k.JSearchFrom = "", ""
	case "serpapi":
		k.SerpApi = ""
	case "apify":
		k.Apify, k.ApifyActor = "", ""
	case "apifyindeed":
		k.ApifyIndeed, k.IndeedActor = "", ""
	case "careerfeed":
		k.ApifyCareers = ""
	}
	delete(k.Limit, id)
	err := e.S.Set(sourceKeysKey, k)
	st := e.sourceStates()
	delete(st, id)
	e.S.Set(sourceStateKey, st)
	e.srcMu.Unlock()
	e.S.Changed("connections", "runs", "status")
	return err
}

// keyedPlain says in plain words why a keyed search did not answer, and how
// long to leave it alone.
func keyedPlain(id string, err error) (string, time.Duration) {
	name := keyedSources[id].name
	switch {
	case errors.Is(err, sources.ErrKeyRefused):
		hint := "Copy it again from where you got it and save it here"
		if id == "adzuna" {
			hint = "The Application ID and the Application Key go together: copy both again"
		} else if onApify(id) {
			hint = "Copy the API token again from Apify's Settings, API & Integrations"
		} else if id == "serpapi" {
			hint = "Copy the private API key again from SerpApi's dashboard"
		} else if id == "jsearch" {
			hint = "Check that you are subscribed to JSearch, and that the right place is chosen under \"Key from\""
		}
		return name + " refused the key. " + hint, 24 * time.Hour
	case errors.Is(err, sources.ErrOutOfRequests):
		return name + " has no requests left for now on this key's plan. Job Hunt will try again later", 6 * time.Hour
	case errors.Is(err, sources.ErrBlockedHere):
		return name + " turns away requests from the country you are in now, whatever the key. Job Hunt tries again every three days. The other sources find the same postings meanwhile", 72 * time.Hour
	case errors.Is(err, sources.ErrNoCountry):
		// Nothing was asked of the service, so there is nothing to rest from.
		return name + " has no listings for the country in your profile. Check Country under You: it should be the country of the city you want to work in", 0
	case errors.Is(err, sources.ErrNoKey):
		return name + " has no key saved", 0
	}
	var ve *vpn.Error
	if errors.As(err, &ve) {
		return vpnDown(name, ve), time.Hour
	}
	var se *sources.ScraperError
	if errors.As(err, &se) {
		return name + ": " + se.Why, 0
	}
	var he *sources.HTTPError
	if errors.As(err, &he) || errors.Is(err, context.DeadlineExceeded) {
		return name + " " + plainErr(err), 0
	}
	return name + " couldn't be reached from this computer just now", 0
}

// keyedQuery is the search asked of a keyed source for one title in one town.
func keyedQuery(p store.Profile, title, town string, within time.Duration) sources.Query {
	return sources.Query{Keywords: title, Location: town, Country: searchCountry(p), Within: within}
}

// TestSource runs one tiny search with the saved key, so the person knows
// now whether it works. It reports how many postings came back.
func (e *Engine) TestSource(ctx context.Context, id string) (int, error) {
	if id == srcIndeed {
		return e.testIndeed(ctx)
	}
	if _, ok := keyedSources[id]; !ok {
		return 0, store.ErrNotFound
	}
	keys := e.sourceKeys().forSources()
	if !keys.Has(id) {
		return 0, errors.New("save the key first")
	}
	n, err := e.tryKey(ctx, id, keys, true)
	if err != nil {
		why, _ := keyedPlain(id, err)
		return 0, errors.New(why)
	}
	return n, nil
}

// tryKey runs one tiny search with these keys and notes what happened in the
// source's state. It reports how many postings came back; the error is the
// service's own (sources.ErrKeyRefused and the like). Real is the person's
// Test button: for Apify that runs the scraper for a few postings (about half
// a cent), the only way to know LinkedIn answers; saving a key only checks it.
func (e *Engine) tryKey(ctx context.Context, id string, keys sources.Keys, real bool) (int, error) {
	p := e.S.Profile()
	title := "manager"
	if all := p.Titles.All(); len(all) > 0 {
		title = all[0].Title
	}
	if onApify(id) && !real {
		// Checked without running a scraper, which would cost.
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if err := e.Src.TestApify(cctx, keys.ApifyToken(id)); err != nil {
			why, _ := keyedPlain(id, err)
			e.setSourceState(id, func(s *SourceState) { s.Error, s.ErrorAt = why, e.Now().Unix() })
			e.S.Changed("connections", "runs")
			return 0, err
		}
		e.setSourceState(id, func(s *SourceState) { s.Error, s.ErrorAt, s.RestUntil = "", 0, 0 })
		e.S.Changed("connections", "runs")
		return 0, nil
	}
	q := keyedQuery(p, title, searchedPlaces(p)[0].Town, 7*24*time.Hour)
	q.Max = 5
	if onApify(id) {
		q.Max = 10 // some scrapers will not run for fewer; about a cent
	}
	if id == "adzuna" && !sources.AdzunaCovers(q.Country) {
		// The key can still be tried, somewhere Adzuna does have listings.
		q.Country, q.Location = "GB", ""
	}
	wait := 40 * time.Second
	if onApify(id) {
		wait = 5 * time.Minute // a scraper run starts, works and finishes
	}
	cctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	posts, err := e.Src.FindKeyed(cctx, id, keys, q)
	if err != nil && e.throughByItself(id, err) {
		posts, err = e.Src.FindKeyed(cctx, id, keys, q) // once more, through the VPN
	}
	now := e.Now().Unix()
	if err != nil {
		why, rest := keyedPlain(id, err)
		why = e.blockedPlain(id, err, why)
		// Out of requests means the key itself was accepted.
		if errors.Is(err, sources.ErrOutOfRequests) {
			e.setSourceState(id, func(s *SourceState) {
				s.Used++
				s.Error, s.ErrorAt, s.RestUntil, s.Asked = why, now, now+int64(rest/time.Second), true
			})
			e.S.Changed("connections", "runs")
			return 0, err
		}
		e.setSourceState(id, func(s *SourceState) { s.Used++; s.Error, s.ErrorAt = why, now })
		e.S.Changed("connections", "runs")
		trace.Log("search", "test of %s failed: %v", id, err)
		return 0, err
	}
	e.setSourceState(id, func(s *SourceState) {
		s.Used++
		s.Error, s.ErrorAt, s.RestUntil = "", 0, 0
		s.At, s.Seen, s.New = now, len(posts), 0
	})
	e.S.Changed("connections", "runs")
	return len(posts), nil
}

// perSearch is how many titles (each in one place) one search asks a source
// for: a share of its daily allowance, so a bigger plan reaches further. Quick
// checks may spend half the day's allowance, so the full searches share the
// other half; never fewer than 8 on a full search or 3 on a quick check.
func perSearch(limit, fullSearches int, fast bool) int {
	if fast {
		return max(3, limit/40)
	}
	return max(8, limit/(2*max(fullSearches, 1)))
}

// searchKeyed asks the keyed searches for the person's titles. A full search
// asks each for its share of the daily allowance (perSearch); a quick check
// asks only those that can be told "today's postings only", at most once an
// hour, and never spends more than half the day's allowance, so the full
// searches always have some left. When the titles do not all fit, the next
// search carries on where this one stopped.
func (e *Engine) searchKeyed(ctx context.Context, kind string, p store.Profile, within time.Duration, stats *RunStats, fresh *[]int64, note func(place string, seen, added int)) {
	k := e.sourceKeys()
	keys := k.forSources()
	// Every title in every place the person named, taken in turn.
	places := searchedPlaces(p)
	titles := titlesAt(p.Titles.All(), places)
	if len(titles) == 0 {
		return
	}
	now := e.Now()
	slow := e.Src.Base == nil // tests answer at once
	fulls := len(e.Schedule().Full)
	for _, id := range sources.Keyed {
		src := keyedSources[id]
		if !keys.Has(id) || k.off(id) || ctx.Err() != nil {
			continue
		}
		if kind == "fast" && !src.fast {
			continue
		}
		st := e.setSourceState(id, func(*SourceState) {}) // rolls the day's count over
		if st.RestUntil > now.Unix() {
			if kind == "full" {
				stats.Problems = append(stats.Problems, firstOf(st.Error, src.name+" is resting"))
				stats.missed(id, firstOf(st.Error, src.name+" is resting"))
			}
			continue
		}
		limit := k.limit(id)
		n, w := min(len(titles), perSearch(limit, fulls, false), limit-st.Used), within
		if kind == "fast" {
			if now.Unix()-st.FastAt < 3600 {
				continue
			}
			n, w = min(len(titles), perSearch(limit, fulls, true), limit/2-st.Used), 2*time.Hour
		}
		if onApify(id) {
			e.searchApify(ctx, id, kind, k, titles, within, stats, fresh, note)
			continue
		}
		if n <= 0 {
			continue // today's allowance is spent; not a problem
		}
		seen, added, answered, misses, used := 0, 0, false, 0, 0
		why, rest := "", time.Duration(0)
		asked := false
		for i := 0; i < n && ctx.Err() == nil; i++ {
			if i > 0 && slow {
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
			ta := titles[(st.Turn+i)%len(titles)]
			title := ta.label(places[0])
			e.Report(ctx, i, n, src.name+": "+title)
			stats.Looked++
			stats.reading(id, title)
			used++
			cctx, cancel := context.WithTimeout(ctx, 40*time.Second)
			posts, err := e.Src.FindKeyed(cctx, id, keys, keyedQuery(p, ta.Title, ta.At.Town, w))
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					break
				}
				why, rest = keyedPlain(id, err)
				asked = errors.Is(err, sources.ErrOutOfRequests)
				if e.throughByItself(id, err) {
					// Refused by country, and there is a VPN: the next titles go through it.
					why, rest = "", 0
					trace.Log("search", "%s turned away this country; it goes through the VPN from now on", id)
					continue
				}
				why = e.blockedPlain(id, err, why)
				stats.missed(id, why)
				trace.Log("search", "%s, %q: %v", id, title, err)
				if misses++; rest > 0 || misses >= 2 {
					break // a refused key or no answer at all: no point asking for every title
				}
				continue
			}
			answered = true
			got := e.takeFound(posts, src.name, p, stats, fresh)
			stats.saw(id, len(posts), got)
			seen, added = seen+len(posts), added+got
			note(src.name+": "+title, len(posts), got)
		}
		if why != "" {
			stats.Problems = append(stats.Problems, why)
		}
		e.setSourceState(id, func(s *SourceState) {
			s.Used += used
			s.Turn = (s.Turn + used) % len(titles)
			if kind == "fast" {
				s.FastAt = now.Unix()
			}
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
	}
}

// ---- what the Connections page shows -----------------------------------------------

// MoreSource is one row of the "More job sources" card. It says whether a
// key is saved, never what it is.
type MoreSource struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	About  string `json:"about"`
	Get    string `json:"get,omitempty"`
	Link   string `json:"link,omitempty"`
	HasKey bool   `json:"has_key"`
	From   string `json:"from,omitempty"`  // jsearch: where the key is from; adzuna: "test" or "paid"
	Actor  string `json:"actor,omitempty"` // apify: the scraper chosen, if not the usual one
	On     bool   `json:"on"`
	State  string `json:"state"` // "working" | "problem" | "off" | "none" | "waiting"
	Note   string `json:"note,omitempty"`
	At     int64  `json:"at,omitempty"`
	Seen   int    `json:"seen"`
	New    int    `json:"new"`
	Limit  int    `json:"limit,omitempty"` // requests a day
	Used   int    `json:"used"`            // made today
	Fast   bool   `json:"fast,omitempty"`  // also asked on quick checks
	// On Apify: the most to spend a month, and what Apify said was spent.
	Month  float64 `json:"month,omitempty"`
	Spent  float64 `json:"spent"`
	SpentS string  `json:"spent_said,omitempty"`
	VPN    string  `json:"vpn,omitempty"` // the VPN server its requests go through
}

// MoreSources lists the keyed searches and job-alert e-mails for the
// Connections page.
func (e *Engine) MoreSources() []MoreSource {
	k, states := e.sourceKeys(), e.sourceStates()
	keys := k.forSources()
	today := e.Now().Format("2006-01-02")
	var out []MoreSource
	for _, id := range sources.Keyed {
		src, st := keyedSources[id], states[id]
		m := MoreSource{ID: id, Name: src.name, About: src.about, Get: src.get, Link: src.link, HasKey: keys.Has(id), On: !k.off(id), At: st.At, Seen: st.Seen, New: st.New,
			Limit: k.limit(id), Fast: src.fast}
		if st.Day == today {
			m.Used = st.Used
		}
		if id == "apify" {
			m.Actor = k.ApifyActor
		}
		if id == "apifyindeed" {
			m.Actor = k.IndeedActor
		}
		if onApify(id) {
			m.Month = k.apifyMonth()
			m.Spent, m.SpentS = e.apifySaid(keys.ApifyToken(id))
		}
		m.VPN = vpnName(k, id)
		if id == "jsearch" {
			m.From = firstOf(k.JSearchFrom, sources.FromRapidAPI)
		}
		if id == "adzuna" {
			m.From = "test"
			if k.AdzunaPaid {
				m.From = "paid"
				m.Get = fmt.Sprintf("On your paid licence, Job Hunt asks Adzuna up to %d times a day unless you change the number below. Put in what your licence allows: each search then covers more of your titles and places. The Application ID and Key are on Adzuna's developer page.", adzunaPaidPerDay)
			}
		}
		switch {
		case !m.HasKey:
			m.State = "none"
		case !m.On:
			m.State = "off"
		case st.Error != "":
			m.State, m.Note = "problem", st.Error
		case st.At > 0:
			m.State = "working"
		default:
			m.State = "waiting"
		}
		out = append(out, m)
	}
	out = append(out, e.indeedRow(k, states[srcIndeed]))
	mail, st := e.MailSet(), states[srcAlerts]
	a := MoreSource{ID: srcAlerts, Name: "Job-alert e-mails", On: !k.off(srcAlerts), At: st.At, Seen: st.Seen, New: st.New,
		About: "The lists of new postings that LinkedIn, Indeed, Glassdoor, Job Bank, Eluta, Workopolis and ZipRecruiter send you. Job Hunt takes the postings out of them on this computer; the e-mails themselves are not passed to Claude."}
	switch {
	case !mail.On:
		a.State, a.Note = "none", "Needs your inbox connected, under Settings."
	case !a.On:
		a.State = "off"
	case mail.Note != "":
		a.State, a.Note = "problem", mail.Note
	case st.At > 0:
		a.State = "working"
	default:
		a.State, a.Note = "waiting", "No job alert has arrived since the inbox was connected. Set alerts up on the job sites themselves."
	}
	return append(out, a)
}

// ---- what Radar shows ----------------------------------------------------------------

// SourceRow is one line of Radar's list of every kind of place Job Hunt looks.
type SourceRow struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	What  string `json:"what,omitempty"`  // how much of it there is: "42 employers", "5 sites"
	State string `json:"state"`           // "working" | "problem" | "off" | "none" | "waiting"
	Note  string `json:"note,omitempty"`  // the last error or why it is off, in plain words
	At    int64  `json:"at,omitempty"`    // when it was last asked
	Seen  int    `json:"seen"`            // postings it showed then
	New   int    `json:"new"`             // of those, new
	Setup string `json:"setup,omitempty"` // where it is set up, when it needs setting up
	// Until is set while the source is being left alone because it asked for
	// that: it is resting, not broken, and is tried again by itself then.
	Until int64 `json:"until,omitempty"`
	// Failed names each place of this kind that didn't answer last time:
	// for employers' boards, "Maple Ledger: the board was not found".
	Failed []string `json:"failed,omitempty"`
}

// lastRun is what one kind of source gave in the newest search that asked it.
type lastRun struct {
	SourceRun
	At       int64
	Problems []string // every place that search found not answering
}

// lastBySource finds, for each kind of source, the newest finished search
// that asked it.
func (e *Engine) lastBySource() map[string]lastRun {
	out := map[string]lastRun{}
	full, _ := e.S.Runs("search:full", 6)
	fast, _ := e.S.Runs("search:fast", 12)
	runs := append(full, fast...)
	sort.Slice(runs, func(i, j int) bool { return runs[i].ID > runs[j].ID })
	for _, r := range runs {
		if r.EndedAt == 0 || len(r.Stats) == 0 {
			continue
		}
		var st RunStats
		if json.Unmarshal(r.Stats, &st) != nil {
			continue
		}
		for kind, sr := range st.BySource {
			if _, have := out[kind]; !have {
				out[kind] = lastRun{sr, r.EndedAt, st.Problems}
			}
		}
	}
	return out
}

// Sources lists every kind of place Job Hunt looks, with how each did the
// last time it was asked.
func (e *Engine) Sources() []SourceRow {
	p, ps, now := e.S.Profile(), e.placeSet(), e.Now().Unix()
	last := e.lastBySource()
	// fromRun fills a row from the last search that asked this kind.
	fromRun := func(r *SourceRow, kind string) {
		l, ok := last[kind]
		if !ok {
			r.State = "waiting"
			return
		}
		r.At, r.Seen, r.New = l.At, l.Seen, l.New
		switch {
		case l.Failed > 0 && l.Failed >= l.Looked:
			r.State, r.Note = "problem", l.Error
		case l.Failed > 0:
			r.State, r.Note = "working", fmt.Sprintf("%d of %d didn't answer last time. The last: %s", l.Failed, l.Looked, l.Error)
		default:
			r.State = "working"
		}
	}
	var rows []SourceRow

	boards := e.S.Count(`SELECT COUNT(*) FROM companies WHERE state = 'following' AND board_kind != ''`)
	b := SourceRow{ID: srcBoards, Name: "Employers' own job boards", What: countWord(boards, "employer")}
	if boards == 0 {
		b.What, b.State, b.Note = "", "none", "No employer you watch has a job board Job Hunt can read yet. Add employers under Employers."
	} else {
		fromRun(&b, srcBoards)
		if l, ok := last[srcBoards]; ok && l.Failed > 0 {
			names := map[string]bool{}
			if cs, err := e.S.Companies("following"); err == nil {
				for _, c := range cs {
					names[c.Name] = true
				}
			}
			for _, p := range l.Problems {
				if name, _, ok := strings.Cut(p, ": "); ok && names[name] {
					b.Failed = append(b.Failed, p)
				}
			}
		}
	}
	rows = append(rows, b)

	for _, id := range finders(p) {
		r := SourceRow{ID: id, Name: finderNames[id][0]}
		if id == "linkedin" {
			r.Name = "LinkedIn public search"
		}
		if ps.off(id) {
			r.State = "off"
			if l, ok := last[id]; ok {
				r.At, r.Seen, r.New = l.At, l.Seen, l.New
			}
		} else {
			fromRun(&r, id)
			if rest, ok := ps.Rest[id]; ok && rest.Until > now {
				r.State, r.Note = "problem", rest.Note
				if rest.Asked {
					r.Until = rest.Until
				}
			}
			if st := e.searchState(); id == "linkedin" && st.LinkedInUntil > now {
				r.State, r.Note, r.Until = "problem", firstOf(st.LinkedInNote, "LinkedIn is resting"), st.LinkedInUntil
			}
		}
		rows = append(rows, r)
	}

	on, resting := 0, 0
	for _, s := range ps.Sites {
		if !s.Off {
			on++
			if rest, ok := ps.Rest[s.ID]; ok && rest.Until > now {
				resting++
			}
		}
	}
	s := SourceRow{ID: srcSites, Name: "Recruiters and job sites", What: countWord(on, "site")}
	switch {
	case len(ps.Sites) == 0:
		s.What, s.State, s.Note = "", "none", "None added yet. Add one with the button above this list."
	case on == 0:
		s.What, s.State = "", "off"
	default:
		fromRun(&s, srcSites)
		if resting > 0 && s.State == "working" && s.Note == "" {
			s.Note = fmt.Sprintf("%d of %d are being left alone for a while", resting, on)
		}
	}
	rows = append(rows, s)

	states := e.sourceStates()
	for _, m := range e.MoreSources() {
		r := SourceRow{ID: m.ID, Name: m.Name, State: m.State, Note: m.Note, At: m.At, Seen: m.Seen, New: m.New}
		if st := states[m.ID]; m.State == "problem" && st.Asked && st.RestUntil > now {
			r.Until = st.RestUntil
		}
		if m.ID != srcAlerts && m.ID != srcIndeed {
			// A search says more than the Test button did.
			if l, ok := last[m.ID]; ok && l.At >= m.At && l.Failed < l.Looked {
				r.At, r.Seen, r.New = l.At, l.Seen, l.New
			}
			if m.State == "none" {
				r.Note = "Needs a key."
			}
			if m.State == "waiting" {
				r.Note = "Asked on the next full search."
			}
		}
		if m.State == "none" {
			r.Setup = "#/settings/search?open=sources"
			if m.ID == srcAlerts {
				r.Setup = "#/settings/connections?open=mail"
			}
		}
		rows = append(rows, r)
	}
	return rows
}

// ---- job-alert e-mails ---------------------------------------------------------------

// alertsOn reports whether job alerts in the inbox are read for postings.
func (e *Engine) alertsOn() bool { return !e.sourceKeys().off(srcAlerts) }

// takeAlert records the postings read out of one job-alert e-mail, like the
// postings of any other source. It reports how many were new. Reading them
// against the CV is left to the usual pass over unread roles.
func (e *Engine) takeAlert(site string, posts []sources.Posting) (seen, added int) {
	p := e.S.Profile()
	stats := RunStats{Kind: "alert", ByPlace: map[string][2]int{}, ClearedBy: map[string]int{}}
	var fresh []int64
	var named []sources.Posting
	for _, post := range posts {
		// An alert that does not say who the employer is cannot be filed.
		if strings.TrimSpace(post.Company) != "" {
			named = append(named, post)
		}
	}
	added = e.takeFound(named, "", p, &stats, &fresh)
	trace.Log("search", "job alert from %s: %d postings, %d named, %d new, %d worth reading", site, len(posts), len(named), added, len(fresh))
	return len(named), added
}
