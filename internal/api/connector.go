package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/connector"
	"jobhunt/internal/trace"
)

// The Claude app's way in. The connector it starts (internal/connector) hands
// every call here, and each is made, held or refused by assistCall: the same
// list, the same rules and the same button as the assistant's own. What has
// to wait appears in the Claude panel with its button.

type connectorState struct {
	mu    sync.Mutex
	known string     // what the Claude app has been shown, so an address from it is not a stranger's
	hold  sync.Mutex // one held action is written down at a time
}

const connectorKnown = 400000 // characters of what was shown that are remembered

func (s *Server) connectorRoutes(h func(string, handler)) {
	h("POST /api/connector", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			Tool string          `json:"tool"`
			Args json.RawMessage `json:"args"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(r.Context(), 170*time.Second)
		defer cancel()
		return s.fromClaudeApp(ctx, in.Tool, in.Args), nil
	})
	h("PUT /api/claudeapp", func(w http.ResponseWriter, r *http.Request) (any, error) {
		var in struct {
			On bool `json:"on"`
		}
		if err := read(r, &in); err != nil {
			return nil, err
		}
		if s.ClaudeApp == nil {
			return nil, bad("Job Hunt can't reach the Claude app's settings here.")
		}
		if err := s.ClaudeApp().Set(in.On); err != nil {
			return nil, bad(sentence(err.Error()))
		}
		s.S.Changed("connections")
		return s.claudeApp(), nil
	})
}

func (s *Server) claudeApp() connector.State {
	if s.ClaudeApp == nil {
		return connector.State{}
	}
	return s.ClaudeApp().State()
}

// claudeAppCall turns a tool and its fields into the call it stands for.
func claudeAppCall(tool string, raw json.RawMessage) (brain.AssistCall, string) {
	var a struct {
		ID          json.Number     `json:"id"`
		Page        json.Number     `json:"page"`
		Words       string          `json:"words"`
		Stage       string          `json:"stage"`
		Closed      string          `json:"closed"`
		Sort        string          `json:"sort"`
		Title       string          `json:"title"`
		Company     string          `json:"company"`
		Description string          `json:"description"`
		Location    string          `json:"location"`
		URL         string          `json:"url"`
		Method      string          `json:"method"`
		Path        string          `json:"path"`
		Body        json.RawMessage `json:"body"`
		Why         string          `json:"why"`
	}
	none := brain.AssistCall{}
	if len(raw) > 0 && json.Unmarshal(raw, &a) != nil {
		return none, "Those fields couldn't be understood."
	}
	switch tool {
	case "job_hunt_today":
		return brain.AssistCall{Method: "GET", Path: "/api/today"}, ""
	case "list_roles":
		q := url.Values{"size": {"30"}}
		for k, v := range map[string]string{"q": a.Words, "stage": a.Stage, "closed": a.Closed, "sort": a.Sort, "page": a.Page.String()} {
			if v = strings.TrimSpace(v); v != "" {
				q.Set(k, v)
			}
		}
		return brain.AssistCall{Method: "GET", Path: "/api/roles?" + q.Encode()}, ""
	case "get_role":
		id, err := strconv.ParseInt(a.ID.String(), 10, 64)
		if err != nil || id <= 0 {
			return none, "Give the role's number, from list_roles."
		}
		return brain.AssistCall{Method: "GET", Path: "/api/roles/" + strconv.FormatInt(id, 10)}, ""
	case "add_role":
		if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Company) == "" || strings.TrimSpace(a.Description) == "" {
			return none, "Give the job title, the employer and the whole text of the posting."
		}
		b, _ := json.Marshal(map[string]string{"title": a.Title, "company": a.Company, "location": a.Location, "url": a.URL, "description": a.Description})
		return brain.AssistCall{Method: "POST", Path: "/api/roles", Body: string(b), Why: a.Why}, ""
	case "job_hunt_look":
		return brain.AssistCall{Method: "GET", Path: strings.TrimSpace(a.Path)}, ""
	case "job_hunt_change":
		m := strings.ToUpper(strings.TrimSpace(a.Method))
		if m != "POST" && m != "PUT" && m != "DELETE" {
			return none, "The method is POST, PUT or DELETE. To read something, use job_hunt_look."
		}
		body := string(bytes.TrimSpace(a.Body))
		if body == "null" {
			body = ""
		}
		// Some callers write the fields as text.
		var inText string
		if json.Unmarshal(a.Body, &inText) == nil {
			body = inText
		}
		return brain.AssistCall{Method: m, Path: strings.TrimSpace(a.Path), Body: body, Why: a.Why}, ""
	}
	return none, "Job Hunt has no tool called " + clipTo(tool, 60) + "."
}

func (s *Server) fromClaudeApp(ctx context.Context, tool string, args json.RawMessage) connector.Reply {
	if tool == "job_hunt_actions" {
		return connector.Reply{Text: assistGuide + "\nA call that takes an attachment can't be made from here: the user does that in Job Hunt.\n"}
	}
	c, wrong := claudeAppCall(tool, args)
	if wrong != "" {
		return connector.Reply{Text: wrong, Failed: true}
	}
	run := &assistRun{files: map[int64]bool{}}
	s.connect.mu.Lock()
	before := s.connect.known
	s.connect.mu.Unlock()
	run.known.WriteString(before)
	note := s.assistCall(ctx, c, run)
	if seen := run.known.String()[len(before):]; seen != "" {
		s.connect.mu.Lock()
		k := s.connect.known + seen
		if len(k) > connectorKnown {
			k = k[len(k)-connectorKnown:]
			if i := strings.IndexByte(k, '\n'); i >= 0 {
				k = k[i+1:] // never the tail of an address
			}
		}
		s.connect.known = k
		s.connect.mu.Unlock()
	}
	for _, d := range run.did {
		trace.Log("claude", "from the Claude app: %s (done %v)", d.Label, d.OK)
	}
	if len(run.held) > 0 {
		if err := s.holdFromClaudeApp(run.held); err != nil {
			return connector.Reply{Text: "Not done, and Job Hunt couldn't write it down to ask the user. Ask them to do it in Job Hunt.", Failed: true}
		}
		return connector.Reply{Text: "Not done yet: it is waiting for the user's OK (" + run.held[0].Label + "). Tell them to open Job Hunt, press Ask Claude at the top right, and press the button there. It waits for a day."}
	}
	return connector.Reply{Text: note.Result, Failed: strings.HasPrefix(note.Result, "Not made: ") || strings.HasPrefix(note.Result, "Failed: ")}
}

// holdFromClaudeApp puts what waits for the person in the Claude panel, with
// its button, and tells them. The same thing asked twice is shown once.
func (s *Server) holdFromClaudeApp(hs []held) error {
	s.connect.hold.Lock()
	defer s.connect.hold.Unlock()
	turns, err := s.S.Chats(60)
	if err != nil {
		return err
	}
	for _, t := range turns {
		var x chatExtra
		if t.Who != "claude" || s.E.Now().Unix()-t.At > 23*3600 || json.Unmarshal(t.Extra, &x) != nil {
			continue
		}
		for _, h := range x.Held {
			if h.State == "waiting" && h.Method == hs[0].Method && h.Path == hs[0].Path && h.Body == hs[0].Body {
				return nil
			}
		}
	}
	if _, err := s.S.AddChat("claude", "You asked for this in the Claude app. It needs your OK.", chatExtra{Held: hs}); err != nil {
		return err
	}
	s.S.Changed("assistant")
	s.E.Tell("Claude needs your OK", hs[0].Label, "#/today?ask=1")
	return nil
}
