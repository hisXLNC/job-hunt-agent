package llm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// CLI reaches Claude through the Claude Code program the person is already
// signed in to, so it uses their subscription and needs no key.
type CLI struct {
	Path  string // "" = find it
	Model string // "" = DefaultModel
	Dir   string // an empty folder to run in, so no project files are picked up
}

func (c *CLI) Name() string { return "claude-code" }

// FindCLI looks for the Claude Code program in the usual places.
func FindCLI() (string, error) {
	names := []string{"claude"}
	if runtime.GOOS == "windows" {
		names = []string{"claude.exe", "claude.cmd"}
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	home, _ := os.UserHomeDir()
	var dirs []string
	if runtime.GOOS == "windows" {
		dirs = []string{
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".claude", "local"),
			filepath.Join(os.Getenv("APPDATA"), "npm"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "claude"),
		}
	} else {
		dirs = []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, ".claude", "local"), "/usr/local/bin", "/opt/homebrew/bin"}
	}
	for _, d := range dirs {
		for _, n := range names {
			p := filepath.Join(d, n)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}
	return "", errors.New("Claude Code isn't installed on this computer")
}

type cliResult struct {
	IsError          bool            `json:"is_error"`
	Subtype          string          `json:"subtype"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	TotalCostUSD     float64         `json:"total_cost_usd"`
	APIErrorStatus   *int            `json:"api_error_status"`
	Usage            struct {
		InputTokens         int64 `json:"input_tokens"`
		OutputTokens        int64 `json:"output_tokens"`
		CacheReadTokens     int64 `json:"cache_read_input_tokens"`
		CacheCreationTokens int64 `json:"cache_creation_input_tokens"`
	} `json:"usage"`
	ModelUsage map[string]json.RawMessage `json:"modelUsage"`
}

func (c *CLI) Do(ctx context.Context, req Request) (Response, error) {
	path := c.Path
	if path == "" {
		p, err := FindCLI()
		if err != nil {
			return Response{}, ErrNotConnected
		}
		path = p
	}
	model := c.Model
	if req.Model != "" {
		model = req.Model
	}
	if model == "" {
		model = DefaultModel
	}
	// The system prompt holds the person's CV and profile: it goes in a
	// private file, not on the command line, which Windows caps at 32,767
	// characters and which other programs can read.
	sysFile, err := writeSystem(c.Dir, req.System)
	if err != nil {
		return Response{}, err
	}
	defer os.Remove(sysFile)
	args := cliArgs(model, sysFile, req)
	// Pictures can only go in as a typed message, which needs the streaming
	// formats on both sides. The last line of the stream is the same result.
	var stdin io.Reader = strings.NewReader(req.Prompt)
	if len(req.Images) > 0 {
		var content []map[string]any
		for _, im := range req.Images {
			content = append(content, map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": im.Mime, "data": base64.StdEncoding.EncodeToString(im.Data)}})
		}
		content = append(content, map[string]any{"type": "text", "text": req.Prompt})
		line, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": content}})
		stdin = bytes.NewReader(append(line, '\n'))
	}

	limit := 6 * time.Minute
	if req.Web || len(req.Tools) > 0 {
		limit = 12 * time.Minute
	}
	cctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(cctx, path, args...)
	hideWindow(cmd)
	if c.Dir != "" {
		os.MkdirAll(c.Dir, 0o700)
		cmd.Dir = c.Dir
	}
	// The prompt goes in through standard input: it is long, and it must not
	// be readable in the process list.
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// Job Hunt's own API key, if any, must not leak into the person's sign-in.
	cmd.Env = cleanEnv(os.Environ())
	endWithChildren(cmd)
	runErr := cmd.Run()

	out := Response{Model: model}
	if len(req.Tools) > 0 {
		out.Connectors = connectorsIn(stdout.Bytes())
	}
	var res cliResult
	if jerr := json.Unmarshal(lastJSONLine(stdout.Bytes()), &res); jerr != nil {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if cctx.Err() != nil {
			return out, &TransientError{errors.New("Claude took too long to answer")}
		}
		msg := short(stderr.String() + " " + stdout.String())
		if runErr != nil && msg == "" {
			msg = runErr.Error()
		}
		return out, classifyCLI(msg)
	}
	out.TokensIn = res.Usage.InputTokens + res.Usage.CacheCreationTokens
	out.TokensOut = res.Usage.OutputTokens
	out.TokensCached = res.Usage.CacheReadTokens
	out.Cost = res.TotalCostUSD
	for m := range res.ModelUsage {
		out.Model = m
	}
	if res.IsError || (res.Subtype != "" && res.Subtype != "success") {
		msg := res.Result
		if msg == "" {
			msg = "Claude Code stopped: " + res.Subtype
		}
		return out, classifyCLI(msg)
	}
	if req.Schema != nil && len(res.StructuredOutput) > 0 && string(res.StructuredOutput) != "null" {
		out.Text = string(res.StructuredOutput)
	} else {
		out.Text = res.Result
	}
	return out, nil
}

// letGo is how long is waited, once Claude Code has ended or been stopped, for
// what it started to let go of its output. A program of its own that lives on
// would otherwise hold this request, and one of the few that run at once, for
// good.
var letGo = 10 * time.Second

// endWithChildren makes stopping a request stop everything it started.
func endWithChildren(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return killTree(cmd.Process) }
	cmd.WaitDelay = letGo
}

// cliArgs is the command line for one request. Built-in tools are off; the
// web is allowed only when the request asks for it, and a connector's tools
// only when the request names them. Nothing may skip the permission check:
// in a run without a person, a tool not named here is refused.
func cliArgs(model, sysFile string, req Request) []string {
	effort := req.Effort
	if effort == "" {
		effort = "medium"
	}
	// Without --no-session-persistence Claude Code keeps a record of every
	// request in ~/.claude/projects for 30 days. Job Hunt makes thousands and
	// never goes back to one: they grew to hundreds of thousands of files,
	// which slowed the Claude app itself to a crawl.
	args := []string{"-p", "--output-format", "json", "--model", model, "--effort", effort,
		"--setting-sources", "", "--system-prompt-file", sysFile, "--no-session-persistence"}
	if req.UserSettings {
		args[8] = "user"
	}
	if len(req.Images) > 0 {
		args[2] = "stream-json"
		args = append(args, "--input-format", "stream-json", "--verbose")
	} else if len(req.Tools) > 0 || req.ListConnectors {
		// The stream's first line lists the connectors and their state.
		args[2] = "stream-json"
		args = append(args, "--verbose")
	}
	var allow []string
	if req.Web && req.Own {
		args = append(args, "--tools", "WebSearch")
		allow = append(allow, "WebSearch")
	} else if req.Web {
		args = append(args, "--tools", "WebSearch,WebFetch")
		allow = append(allow, "WebSearch", "WebFetch")
	} else {
		args = append(args, "--tools", "")
	}
	for _, t := range req.Tools {
		if connectorTool.MatchString(t) {
			allow = append(allow, t)
		}
	}
	if len(allow) > 0 {
		args = append(args, "--allowedTools", strings.Join(allow, ","))
	}
	var deny []string
	for _, t := range req.Deny {
		if connectorRule.MatchString(t) {
			deny = append(deny, t)
		}
	}
	if len(deny) > 0 {
		args = append(args, "--disallowedTools", strings.Join(deny, ","))
	}
	if req.UserSettings {
		// The person's settings may not loosen the permission check.
		args = append(args, "--permission-mode", "dontAsk")
	}
	if req.Schema != nil {
		shape, _ := json.Marshal(req.Schema)
		args = append(args, "--json-schema", string(shape))
	}
	return args
}

// connectorsIn reads the connectors and their state from the first line of
// a stream ("system", "init").
func connectorsIn(stream []byte) []Connector {
	for _, line := range bytes.Split(stream, []byte("\n")) {
		var ev struct {
			Type    string   `json:"type"`
			Subtype string   `json:"subtype"`
			Tools   []string `json:"tools"`
			Servers []struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"mcp_servers"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil || ev.Type != "system" || ev.Subtype != "init" {
			continue
		}
		out := []Connector{}
		for _, s := range ev.Servers {
			c := Connector{Name: s.Name, Status: s.Status}
			prefix := "mcp__" + mcpName(s.Name) + "__"
			for _, t := range ev.Tools {
				if strings.HasPrefix(t, prefix) {
					c.Tools = append(c.Tools, t)
				}
			}
			out = append(out, c)
		}
		return out
	}
	return nil
}

// mcpName is a connector's name as it appears in its tools' names: every
// character that isn't a letter, digit, "_" or "-" becomes "_".
func mcpName(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, name)
}

// connectorTool is the shape of a connector's tool name, mcp__server__tool,
// with nothing in it that could widen a permission rule.
var connectorTool = regexp.MustCompile(`^mcp__[A-Za-z0-9_-]+__[A-Za-z0-9_-]+$`)

// connectorRule is a whole connector ("mcp__server") or one of its tools.
var connectorRule = regexp.MustCompile(`^mcp__[A-Za-z0-9_-]+(__[A-Za-z0-9_-]+)?$`)

// Rule is the permission rule that names every tool of the connector.
func (c Connector) Rule() string { return "mcp__" + mcpName(c.Name) }

func lastJSONLine(b []byte) []byte {
	b = bytes.TrimSpace(b)
	if i := bytes.LastIndexByte(b, '\n'); i >= 0 && json.Valid(b[i+1:]) {
		return b[i+1:]
	}
	return b
}

// resetRe reads when a plan's usage comes back: "resets 6am", and for the
// weekly limit "resets Jan 3, 6am" or "resets Thu 6am".
var resetRe = regexp.MustCompile(`(?i)resets?\s+(?:at\s+|on\s+)?(?:(mon|tue|wed|thu|fri|sat|sun)[a-z]*,?\s+(?:at\s+)?)?(?:(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*\.?\s+(\d{1,2}),?\s+(?:at\s+)?)?(\d{1,2})(?::(\d{2}))?\s*(am|pm)`)

var (
	weekdays = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	months   = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
)

// signedOutRe is how Claude Code says it isn't signed in. "Failed to
// authenticate: OAuth session expired and could not be refreshed" once went by
// unrecognised, and hundreds of thousands of requests failed with it.
var signedOutRe = regexp.MustCompile(`/login|not logged in|logged out|invalid api key|authenticat|\boauth\b|session (has )?expired|token (has )?(expired|been revoked)|unauthorized|\b401\b`)

func classifyCLI(msg string) error {
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "limit") && (strings.Contains(low, "reset") || strings.Contains(low, "usage") || strings.Contains(low, "hit your")):
		return &LimitError{Msg: "Your Claude plan is out of usage for now: " + short(msg), Until: resetTime(msg, time.Now())}
	case signedOutRe.MatchString(low):
		return &AuthError{Msg: "Claude Code isn't signed in, or its sign-in ran out (it said: " + short(msg) + "). Press Sign in to Claude under Settings, Connections, Claude", SignedOut: true}
	case strings.Contains(low, "selected model") || strings.Contains(low, "model") && strings.Contains(low, "may not exist"):
		return &AuthError{Msg: "Claude Code on this computer can't use the model you chose. The newest models need the newest Claude Code: run \"claude update\", or pick another model under Settings, Connections, Claude"}
	case strings.Contains(low, "overloaded") || strings.Contains(low, "529") || strings.Contains(low, "timeout") || strings.Contains(low, "econnreset"):
		return &TransientError{fmt.Errorf("Claude is busy: %s", short(msg))}
	}
	return fmt.Errorf("Claude Code: %s", short(msg))
}

// resetTime reads "resets 6am" style text, with or without a day; zero when
// it can't.
func resetTime(msg string, now time.Time) time.Time {
	m := resetRe.FindStringSubmatch(msg)
	if m == nil {
		return time.Time{}
	}
	var h, min int
	fmt.Sscan(m[4], &h)
	if m[5] != "" {
		fmt.Sscan(m[5], &min)
	}
	if strings.EqualFold(m[6], "pm") && h < 12 {
		h += 12
	}
	if strings.EqualFold(m[6], "am") && h == 12 {
		h = 0
	}
	loc := now.Location()
	if strings.Contains(strings.ToLower(msg), "utc") {
		loc = time.UTC
	}
	n := now.In(loc)
	at := func(y int, mo time.Month, d int) time.Time { return time.Date(y, mo, d, h, min, 0, 0, loc) }
	if m[2] != "" {
		var d int
		fmt.Sscan(m[3], &d)
		mo := time.Month(slices.Index(months, strings.ToLower(m[2])) + 1)
		t := at(n.Year(), mo, d)
		if n.Sub(t) > 30*24*time.Hour {
			t = at(n.Year()+1, mo, d) // said in December about January
		}
		return t
	}
	t := at(n.Year(), n.Month(), n.Day())
	if m[1] != "" {
		ahead := (slices.Index(weekdays, strings.ToLower(m[1])) - int(n.Weekday()) + 7) % 7
		t = at(n.Year(), n.Month(), n.Day()+ahead)
		if !t.After(n) {
			t = at(n.Year(), n.Month(), n.Day()+ahead+7)
		}
		return t
	}
	if !t.After(n) {
		t = at(n.Year(), n.Month(), n.Day()+1)
	}
	return t
}

func cleanEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k := strings.SplitN(kv, "=", 2)[0]
		switch strings.ToUpper(k) {
		case "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT":
			continue
		}
		out = append(out, kv)
	}
	return out
}

// CheckCLI reports the installed version, proving the program runs.
func CheckCLI(ctx context.Context, path string) (string, error) {
	if path == "" {
		p, err := FindCLI()
		if err != nil {
			return "", err
		}
		path = p
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, path, "--version")
	hideWindow(cmd)
	endWithChildren(cmd)
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("Claude Code is installed but didn't start: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

// SignedIn asks Claude Code whether it is signed in ("claude auth status").
// known is false when it couldn't say (an older Claude Code, or it didn't
// start); how names the kind of sign-in ("claude.ai", "oauth_token", ...).
func SignedIn(ctx context.Context, path string) (in, known bool, how string) {
	if path == "" {
		p, err := FindCLI()
		if err != nil {
			return false, false, ""
		}
		path = p
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, path, "auth", "status")
	hideWindow(cmd)
	endWithChildren(cmd)
	cmd.Env = cleanEnv(os.Environ())
	b, _ := cmd.Output() // it exits 1 when signed out, with the same JSON
	var st struct {
		LoggedIn   *bool  `json:"loggedIn"`
		AuthMethod string `json:"authMethod"`
	}
	if i := bytes.IndexByte(b, '{'); i < 0 || json.Unmarshal(b[i:], &st) != nil || st.LoggedIn == nil {
		return false, false, ""
	}
	return *st.LoggedIn, true, st.AuthMethod
}

// writeSystem puts a system prompt in a file only this user can read.
func writeSystem(dir, text string) (string, error) {
	if dir == "" {
		dir = os.TempDir()
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "system-*.txt")
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
