// Package sources fetches job postings from places that need no login: the
// public endpoints of applicant tracking systems (Greenhouse, Lever, Ashby,
// SmartRecruiters, Workday, Workable, BambooHR, Recruitee), title searches
// (LinkedIn's public guest search, Canada's Job Bank, FreeHire), the job
// search services that take a key (Adzuna, Jooble, Google for Jobs), and any
// careers page or job site the person points it at. It also reads the
// postings out of job-alert e-mails, and works out which of those systems an
// employer uses.
//
// Everything a posting carries is untrusted text from the internet. The
// package only ever converts it to plain text: nothing in it is executed.
// Follow-up requests go to hosts derived from a Board or a job id; for a page
// the person pointed at, they stay on that page's own site. No request is
// ever made to this computer or to a private network (see dial.go).
package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The systems this package knows, as they appear in Posting.Source and Board.Kind.
const (
	kindGreenhouse      = "greenhouse"
	kindLever           = "lever"
	kindAshby           = "ashby"
	kindSmartRecruiters = "smartrecruiters"
	kindWorkday         = "workday"
	kindLinkedIn        = "linkedin"
	kindWorkable        = "workable"
	kindBambooHR        = "bamboohr"
	kindRecruitee       = "recruitee"
	kindPage            = "page" // a careers page read as it stands; the token is its address
	kindJobBank         = "jobbank"
	kindFreeHire        = "freehire"
	kindAdzuna          = "adzuna"
	kindJooble          = "jooble"
	kindJSearch         = "jsearch"     // "Google for Jobs"
	kindSerpApi         = "serpapi"     // Google for Jobs through SerpApi
	kindApify           = "apify"       // LinkedIn, through a scraper on Apify
	kindApifyIndeed     = "apifyindeed" // Indeed, through a scraper on Apify
	kindCareers         = "careerfeed"  // employers' career sites, through a feed on Apify
)

const (
	defaultTimeout   = 20 * time.Second
	defaultPageDelay = 300 * time.Millisecond
	maxBody          = 20 << 20 // largest response body read, in bytes
	defaultUA        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

	acceptJSON = "application/json"
	acceptHTML = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"
)

// ErrNoBoard is returned by Detect when an employer has no job board on any
// supported system.
var ErrNoBoard = errors.New("sources: no public job board found")

// Posting is one job advert.
type Posting struct {
	Source      string    // "greenhouse" | "lever" | "ashby" | "smartrecruiters" | "workday" | "linkedin"
	Key         string    // globally unique and stable: Source + ":" + board token + ":" + posting id (linkedin: "linkedin:" + job id)
	Company     string    // employer name as shown ("" for board sources where the caller already knows it)
	Title       string    //
	Location    string    // human text, e.g. "Toronto, ON"; several places are joined with " · "
	Workplace   string    // "remote" | "hybrid" | "onsite" | ""
	URL         string    // the page a person reads
	ApplyURL    string    // where to apply ("" if same as URL / unknown)
	Description string    // plain text: paragraphs separated by blank lines, list items prefixed "- "
	Pay         string    // human text if the source gives one, else ""
	PostedAt    time.Time // zero if unknown
	Applicants  int       // -1 if unknown
	NeedsDetail bool      // true when Description must be fetched with Detail
	Logo        string    // the employer's logo picture as the source shows it, "" if none
	Site        string    // the employer's own website if the source names it, else ""
}

// Board identifies one employer's job board on one system.
type Board struct {
	Kind  string // "greenhouse" | "lever" | "ashby" | "smartrecruiters" | "workday"
	Token string // greenhouse/lever/ashby/smartrecruiters: the company slug. workday: "tenant.wdN/site", e.g. "td.wd3/TD_Bank_Careers"
}

// Query is one search for a job title. Each source uses the parts it understands.
type Query struct {
	Keywords      string
	Location      string        // e.g. "Toronto, Ontario, Canada"
	Province      string        // two letters, e.g. "ON" (Job Bank)
	Country       string        // two letters, e.g. "CA" (FreeHire)
	Miles         int           // how far from Location to look (0 = LinkedIn's usual 25)
	Within        time.Duration // only postings newer than this (0 = any)
	Remote        bool          // remote jobs only
	FewApplicants bool          // LinkedIn's "under 10 applicants"
	Start         int           // paging offset
	Max           int           // most results wanted, for the searches that take a key (0 = a full page)
}

// Client talks to the job sources. The zero value is ready to use.
type Client struct {
	HTTP *http.Client // nil = a default with a 20s timeout
	UA   string       // "" = a normal desktop browser user agent

	// Base lets tests point each system at an httptest server. Keys:
	// "greenhouse", "lever", "ashby", "smartrecruiters", "linkedin", "workday".
	// For workday the base replaces "https://{tenant}.{wdN}.myworkdayjobs.com".
	// Empty or missing = the real host.
	Base map[string]string

	// Render, when set, loads a page in a real browser and returns what it
	// shows. It is used for pages that turn a plain request away or build
	// their list with scripts.
	Render func(ctx context.Context, url string) (string, error)

	// Country, when set, gives the two letters of the country the person
	// works in: it decides which web addresses are an employer's own, and
	// the language pages are asked for in.
	Country func() string

	// Via, when set, gives a way to connect that one kind of source's
	// requests go through instead of the computer's own network (a VPN
	// tunnel for Adzuna), or nil for the usual way.
	Via func(kind string) Tunnel

	httpOnce sync.Once
	http     *http.Client
	paceMu   sync.Mutex
	paced    map[string]time.Time
	liRest   time.Time // no LinkedIn requests before this
	feeds    feedCache
	markMu   sync.Mutex
	marks    map[string]string // the ETag each board answered with last, by address

	// pageDelay is the pause between the pages of one listing. Zero means
	// defaultPageDelay against a real host and no pause against a Base
	// override (a test server needs no courtesy); negative means never.
	pageDelay time.Duration
	// workdayMax caps how many postings List reads from one Workday board;
	// zero means defaultWorkdayMax.
	workdayMax int
	// now replaces time.Now in tests.
	now func() time.Time
}

// HTTPError is returned for non-2xx answers so callers can tell "blocked or
// rate limited" (403, 429, 999) from "gone" (404).
type HTTPError struct {
	Status int
	URL    string
	Body   string // the start of what came back, to tell a refusal's kind; only Apify's reason for refusing a search is shown
	// Wait is how long the site asked to be left alone (its Retry-After),
	// zero when it did not say.
	Wait time.Duration
	// NoResults is set on a 404 whose page says the search found nothing:
	// some sites answer that way when they have no such job today.
	NoResults bool
}

// noResultsRe is how a site's search page says it found nothing.
var noResultsRe = regexp.MustCompile(`(?i)(search|query) (has )?(returned|found) (no|0) (results|jobs)|no (matching )?(jobs|vacancies) (were )?found`)

func (e *HTTPError) Error() string {
	return fmt.Sprintf("sources: HTTP %d from %s", e.Status, e.URL)
}

// List returns every open posting on a company board, following the
// system's paging. Workday boards are capped (see ListWorkday for searching
// a very large tenant instead of walking it).
func (c *Client) List(ctx context.Context, b Board) ([]Posting, error) {
	if strings.TrimSpace(b.Token) == "" {
		return nil, fmt.Errorf("sources: %s board has no token", b.Kind)
	}
	switch b.Kind {
	case kindGreenhouse:
		return c.listGreenhouse(ctx, b)
	case kindLever:
		return c.listLever(ctx, b)
	case kindAshby:
		return c.listAshby(ctx, b)
	case kindSmartRecruiters:
		return c.listSmartRecruiters(ctx, b)
	case kindWorkday:
		return c.ListWorkday(ctx, b, "", c.workdayMax)
	case kindWorkable:
		return c.listWorkable(ctx, b)
	case kindBambooHR:
		return c.listBambooHR(ctx, b)
	case kindRecruitee:
		return c.listRecruitee(ctx, b)
	case kindPage:
		return c.ReadSite(ctx, Site{URL: b.Token, Board: true}, "", "")
	}
	return nil, fmt.Errorf("sources: unknown board kind %q", b.Kind)
}

// Detail fills in what a list or search result leaves out (Description, and
// where the source has them Applicants, Pay and ApplyURL) and clears
// NeedsDetail. It is a no-op for a posting that does not need it.
//
// Only Source, Key and URL are read to find the posting, so a Posting
// rebuilt from storage works as well as a fresh one.
func (c *Client) Detail(ctx context.Context, p *Posting) error {
	if p == nil || !p.NeedsDetail {
		return nil
	}
	switch p.Source {
	case kindSmartRecruiters:
		return c.detailSmartRecruiters(ctx, p)
	case kindWorkday:
		return c.detailWorkday(ctx, p)
	case kindLinkedIn:
		return c.detailLinkedIn(ctx, p)
	case kindBambooHR:
		return c.detailBambooHR(ctx, p)
	case kindJobBank:
		return c.detailJobBank(ctx, p)
	case kindEluta:
		return c.detailEluta(ctx, p)
	case kindPage, kindSite, kindAdzuna, kindJooble, kindJSearch, kindSerpApi, kindHimalayas, kindWWR, kindCareers:
		return c.detailPage(ctx, p)
	case alertPrefix + kindLinkedIn:
		return c.detailLinkedIn(ctx, p)
	case alertPrefix + kindJobBank:
		return c.detailJobBank(ctx, p)
	}
	if strings.HasPrefix(p.Source, alertPrefix) {
		return c.detailPage(ctx, p)
	}
	return fmt.Errorf("%w for source %q", ErrNoDetail, p.Source)
}

// ErrNoDetail says a source has no way of its own to fetch a posting's text.
var ErrNoDetail = errors.New("sources: no detail lookup")

// DetailIsPage says whether Detail reads the posting's own page for a source,
// so that DetailFromPage would only open the same page again.
func DetailIsPage(source string) bool {
	switch source {
	case kindPage, kindSite, kindAdzuna, kindJooble, kindJSearch, kindSerpApi, kindHimalayas, kindWWR, kindCareers:
		return true
	}
	return strings.HasPrefix(source, alertPrefix) && source != alertPrefix+kindLinkedIn && source != alertPrefix+kindJobBank
}

// ---- shared HTTP ----

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	c.httpOnce.Do(func() { c.http = c.publicOnly() })
	return c.http
}

// wait keeps at least gap between two requests to one source, however many
// searches are running. A test server (a Base override) is never waited for.
func (c *Client) wait(ctx context.Context, kind string, gap time.Duration) error {
	if c.Base[kind] != "" || gap <= 0 {
		return ctx.Err()
	}
	c.paceMu.Lock()
	if c.paced == nil {
		c.paced = map[string]time.Time{}
	}
	now := time.Now()
	at := c.paced[kind].Add(gap)
	if at.Before(now) {
		at = now
	}
	c.paced[kind] = at
	c.paceMu.Unlock()
	if d := time.Until(at); d > 0 {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
	return ctx.Err()
}

func (c *Client) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// base returns where a system's API lives: the test override, or the real host.
func (c *Client) base(kind, real string) string {
	if b := strings.TrimRight(c.Base[kind], "/"); b != "" {
		return b
	}
	return real
}

// pause waits between two pages of one listing, or until ctx ends.
func (c *Client) pause(ctx context.Context, kind string) error {
	d := c.pageDelay
	if d == 0 && c.Base[kind] == "" {
		d = defaultPageDelay
	}
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// rest waits this long before something is asked for again, or until ctx
// ends. A test server is not waited for.
func (c *Client) rest(ctx context.Context, kind string, d time.Duration) error {
	if c.Base[kind] != "" {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// fetch performs one request and returns the body (at most maxBody bytes)
// and the URL that finally answered, after redirects. A non-2xx answer is an
// *HTTPError. There are no retries: a throttled caller must back off.
func (c *Client) fetch(ctx context.Context, method, rawURL, accept string, body []byte) ([]byte, *url.URL, error) {
	return c.do(ctx, method, rawURL, accept, body, nil, "")
}

// shownKey carries, in a request's context, what the debugging record may
// say about an address that holds a key.
type shownKey struct{}

// do is fetch with extra headers, for the sources that take a key. When the
// address itself holds a key, shown is what errors and the debugging record
// say in its place. The headers are never written anywhere.
func (c *Client) do(ctx context.Context, method, rawURL, accept string, body []byte, headers map[string]string, shown string) ([]byte, *url.URL, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	if shown != "" {
		ctx = context.WithValue(ctx, shownKey{}, shown)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, rd)
	if err != nil {
		if shown != "" {
			return nil, nil, fmt.Errorf("sources: %s could not be asked", shown)
		}
		return nil, nil, fmt.Errorf("sources: %w", err)
	}
	if shown != "" {
		rawURL = shown // from here on only used in messages
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	ua := c.UA
	if ua == "" {
		ua = defaultUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "en-"+firstNonEmpty(c.home(), "CA")+",en;q=0.9")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// LinkedIn: one request at a time from the whole program, a few seconds
	// apart, and none at all for a while after it asks to slow down.
	linkedIn := c.Base[kindLinkedIn] == "" && isLinkedIn(req.URL.Hostname())
	if linkedIn {
		if c.linkedInResting() {
			return nil, nil, &HTTPError{Status: http.StatusTooManyRequests, URL: rawURL}
		}
		if err := c.wait(ctx, "linkedin-any", linkedInGap+time.Duration(rand.Int64N(int64(linkedInJitter)))); err != nil {
			return nil, nil, err
		}
	}
	hc := c.httpClient()
	if c.Via != nil {
		kind, _ := ctx.Value(viaKey{}).(string)
		if kind == "" {
			kind = SourceOf(req.URL.Hostname())
		}
		if t := c.Via(kind); kind != "" && t != nil {
			hc = c.through(t)
		}
	}
	resp, err := hc.Do(req)
	if err != nil {
		// The error names the address asked; one that holds a key is left out.
		var ue *url.Error
		if shown != "" && errors.As(err, &ue) {
			return nil, nil, fmt.Errorf("sources: %s: %w", shown, ue.Err)
		}
		return nil, nil, fmt.Errorf("sources: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		most := int64(400)
		if resp.StatusCode == http.StatusNotFound && accept == acceptHTML {
			most = 1 << 20 // the whole page, to see whether it is a search that found nothing
		}
		head, _ := io.ReadAll(io.LimitReader(resp.Body, most))
		none := resp.StatusCode == http.StatusNotFound && noResultsRe.Match(head)
		head = head[:min(len(head), 400)]
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10)) // lets the connection be reused
		if linkedIn && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 999) {
			c.restLinkedIn(linkedInRest)
		}
		return nil, nil, &HTTPError{Status: resp.StatusCode, URL: rawURL, Body: string(head), Wait: retryAfter(resp.Header.Get("Retry-After"), c.clock()), NoResults: none}
	}
	if mark, _ := ctx.Value(markKey{}).(*string); mark != nil {
		*mark = resp.Header.Get("ETag")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, nil, fmt.Errorf("sources: reading %s: %w", rawURL, err)
	}
	if len(data) > maxBody {
		return nil, nil, fmt.Errorf("sources: answer from %s is larger than %d MB", rawURL, maxBody>>20)
	}
	return data, resp.Request.URL, nil
}

// viaKey marks a request with the kind of source it is for, so that a
// tunnel set for that kind carries it.
type viaKey struct{}

func withVia(ctx context.Context, kind string) context.Context {
	return context.WithValue(ctx, viaKey{}, kind)
}

// Tunnel is another way out to the internet, such as a VPN, that some
// sources' requests take.
type Tunnel interface {
	DialContext(ctx context.Context, network, addr string) (net.Conn, error)
	LookupContextHost(ctx context.Context, host string) ([]string, error)
}

// SourceOf names the source a host belongs to, for the ones a VPN can be
// chosen for: "linkedin", "jobbank", "freehire", "eluta", "himalayas",
// "wwr", "adzuna", "jooble",
// "jsearch", "serpapi", "apify". Anything else is "".
func SourceOf(host string) string {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	in := func(d string) bool { return h == d || strings.HasSuffix(h, "."+d) }
	switch {
	case in("linkedin.com"):
		return kindLinkedIn
	case in("jobbank.gc.ca"), in("guichetemplois.gc.ca"):
		return kindJobBank
	case in("freehire.me"):
		return kindFreeHire
	case in("eluta.ca"):
		return kindEluta
	case in("himalayas.app"):
		return kindHimalayas
	case in("weworkremotely.com"):
		return kindWWR
	case in("adzuna.com"):
		return kindAdzuna
	case in("jooble.org"):
		return kindJooble
	case h == "jsearch.p.rapidapi.com", in("openwebninja.com"):
		return kindJSearch
	case in("serpapi.com"):
		return kindSerpApi
	case in("apify.com"):
		return kindApify
	}
	return ""
}

// through is a client whose connections go through a tunnel. Names are
// looked up through it too, and, as on the computer's own network, only
// public addresses are connected to. Connections are not kept between
// requests: the tunnel closes when it is quiet.
func (c *Client) through(t Tunnel) *http.Client {
	base := c.httpClient()
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips := []string{host}
		if _, perr := netip.ParseAddr(host); perr != nil {
			if ips, err = t.LookupContextHost(ctx, host); err != nil {
				return nil, err
			}
		}
		for _, ip := range ips {
			if a, perr := netip.ParseAddr(ip); perr == nil && publicAddr(a) {
				return t.DialContext(ctx, network, net.JoinHostPort(ip, port))
			}
		}
		return nil, ErrPrivateAddress
	}
	tr := &http.Transport{DialContext: dial, ForceAttemptHTTP2: true, DisableKeepAlives: true, TLSClientConfig: olderSitesTLS(),
		TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: 30 * time.Second}
	return &http.Client{Timeout: base.Timeout + 20*time.Second, Transport: traced{tr}, CheckRedirect: base.CheckRedirect}
}

func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	data, _, err := c.fetch(ctx, http.MethodGet, rawURL, acceptJSON, nil)
	if err != nil {
		return err
	}
	return decodeJSON(rawURL, data, v)
}

// ErrUnchanged says a board is as it was the last time it was read whole.
var ErrUnchanged = errors.New("sources: nothing changed on this board")

type onlyChangedKey struct{}

// OnlyChanged makes List answer ErrUnchanged for a board that says it has not
// changed since it was last read, instead of downloading all of it again.
func OnlyChanged(ctx context.Context) context.Context {
	return context.WithValue(ctx, onlyChangedKey{}, true)
}

// getBoard is getJSON for a board that comes whole in one answer. It keeps
// the mark (ETag) such an answer carries, to ask with the next time.
func (c *Client) getBoard(ctx context.Context, rawURL string, v any) error {
	c.markMu.Lock()
	mark := c.marks[rawURL]
	c.markMu.Unlock()
	var ask map[string]string
	if only, _ := ctx.Value(onlyChangedKey{}).(bool); only && mark != "" {
		ask = map[string]string{"If-None-Match": mark}
	}
	got := ""
	data, _, err := c.do(context.WithValue(ctx, markKey{}, &got), http.MethodGet, rawURL, acceptJSON, nil, ask, "")
	var he *HTTPError
	if ask != nil && errors.As(err, &he) && he.Status == http.StatusNotModified {
		return ErrUnchanged
	}
	if err == nil {
		err = decodeJSON(rawURL, data, v)
	}
	if err != nil {
		return err
	}
	c.markMu.Lock()
	if c.marks == nil {
		c.marks = map[string]string{}
	}
	c.marks[rawURL] = got
	c.markMu.Unlock()
	return nil
}

// markKey carries, in a request's context, where its answer's ETag goes.
type markKey struct{}

func (c *Client) postJSON(ctx context.Context, rawURL string, in, v any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("sources: %w", err)
	}
	data, _, err := c.fetch(ctx, http.MethodPost, rawURL, acceptJSON, body)
	if err != nil {
		return err
	}
	return decodeJSON(rawURL, data, v)
}

func (c *Client) getHTML(ctx context.Context, rawURL string) (string, *url.URL, error) {
	data, final, err := c.fetch(ctx, http.MethodGet, rawURL, acceptHTML, nil)
	if err != nil {
		return "", nil, err
	}
	return string(data), final, nil
}

func decodeJSON(rawURL string, data []byte, v any) error {
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("sources: unreadable answer from %s: %w", rawURL, err)
	}
	return nil
}

// ---- shared field helpers ----

// flexID reads a JSON id that may be written as a number or as a string.
type flexID string

func (f *flexID) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	switch {
	case s == "" || s == "null" || s[0] == '{' || s[0] == '[':
		*f = ""
	case s[0] == '"':
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*f = flexID(strings.TrimSpace(v))
	default:
		*f = flexID(s) // a number, kept exactly as written
	}
	return nil
}

// postingKey builds the stable identity of a board posting.
func postingKey(b Board, id string) string {
	return b.Kind + ":" + b.Token + ":" + id
}

// splitKey takes a board posting's Key apart again.
func splitKey(p *Posting) (token, id string, err error) {
	rest, ok := strings.CutPrefix(p.Key, p.Source+":")
	if ok {
		// The id is last and the token never holds a colon.
		token, id, ok = strings.Cut(rest, ":")
	}
	if !ok || token == "" || id == "" {
		return "", "", fmt.Errorf("sources: posting key %q is not %s:<board>:<id>", p.Key, p.Source)
	}
	return token, id, nil
}

var timeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999Z0700",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
}

// parseTime reads the timestamp formats the sources use. A bare date means
// the start of that day here. Anything unreadable is the zero time.
func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t
	}
	return time.Time{}
}

// joinLocations joins the distinct, non-empty places with " · ".
func joinLocations(places ...string) string {
	var out []string
	seen := make(map[string]bool, len(places))
	for _, p := range places {
		p = strings.Join(strings.Fields(p), " ")
		if k := strings.ToLower(p); p != "" && !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

// workplaceOf maps a source's own wording ("Hybrid", "on-site", "OnSite",
// "Remote - Canada") to "remote", "hybrid", "onsite" or "".
func workplaceOf(s string) string {
	found := ""
	for _, m := range workplaceRE.FindAllString(strings.ToLower(s), -1) {
		switch {
		case m == "hybrid":
			return "hybrid" // "hybrid remote" is hybrid
		case m == "remote":
			found = "remote"
		case found == "":
			found = "onsite"
		}
	}
	return found
}

// firstNonEmpty returns the first argument that is not blank.
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// webURL returns s when it is an absolute http(s) address, and "" otherwise,
// so a posting can never smuggle in a javascript: or file: link.
func webURL(s string) string {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return s
}

// joinSections joins the non-empty blocks of a description with blank lines.
func joinSections(blocks ...string) string {
	var out []string
	for _, b := range blocks {
		if b = strings.TrimSpace(b); b != "" {
			out = append(out, b)
		}
	}
	return strings.Join(out, "\n\n")
}

// How LinkedIn is asked: at most one request every few seconds (searches and
// posting pages together), and a quiet spell after it says "too many".
const (
	linkedInGap    = 3 * time.Second
	linkedInJitter = 2 * time.Second
	linkedInRest   = 20 * time.Minute
)

func isLinkedIn(host string) bool {
	h := strings.ToLower(host)
	return h == "linkedin.com" || strings.HasSuffix(h, ".linkedin.com")
}

func (c *Client) restLinkedIn(d time.Duration) {
	c.paceMu.Lock()
	defer c.paceMu.Unlock()
	if until := time.Now().Add(d); until.After(c.liRest) {
		c.liRest = until
	}
}

func (c *Client) linkedInResting() bool {
	c.paceMu.Lock()
	defer c.paceMu.Unlock()
	return time.Now().Before(c.liRest)
}

// retryAfter reads a Retry-After header: seconds, or a date. Anything
// unreadable, past or over two days away is zero.
func retryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	var d time.Duration
	if n, err := strconv.Atoi(v); err == nil {
		d = time.Duration(n) * time.Second
	} else if t, err := http.ParseTime(v); err == nil {
		d = t.Sub(now)
	}
	if d <= 0 || d > 48*time.Hour {
		return 0
	}
	return d
}

func (c *Client) home() string {
	if c.Country == nil {
		return ""
	}
	return c.Country()
}
