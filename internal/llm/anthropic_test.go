package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// fakeAPI answers like Anthropic's service: each request gets the next reply.
type fakeReply struct {
	stop   string
	blocks []string
}

func fakeAPI(t *testing.T, replies ...fakeReply) (*API, *[]map[string]any) {
	t.Helper()
	var seen []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		seen = append(seen, body)
		rep := replies[min(len(seen), len(replies))-1]
		w.Header().Set("Content-Type", "text/event-stream")
		send := func(kind string, v map[string]any) {
			v["type"] = kind
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
		}
		send("message_start", map[string]any{"message": map[string]any{"id": "msg_1", "type": "message", "role": "assistant", "model": body["model"], "content": []any{}, "usage": map[string]any{"input_tokens": 1000000, "output_tokens": 1}}})
		for i, text := range rep.blocks {
			send("content_block_start", map[string]any{"index": i, "content_block": map[string]any{"type": "text", "text": ""}})
			send("content_block_delta", map[string]any{"index": i, "delta": map[string]any{"type": "text_delta", "text": text}})
			send("content_block_stop", map[string]any{"index": i})
		}
		send("message_delta", map[string]any{"delta": map[string]any{"stop_reason": rep.stop}, "usage": map[string]any{"output_tokens": 1000000}})
		send("message_stop", map[string]any{})
	}))
	t.Cleanup(srv.Close)
	c := anthropic.NewClient(option.WithAPIKey("test"), option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	return &API{Key: "test", Model: "claude-opus-5-6", client: &c}, &seen
}

// The models after 5.5 can stop with an answer that doesn't fit the shape
// asked for. That is tried once more, and never read as an answer.
func TestAnswerThatDoesNotFitItsShape(t *testing.T) {
	type ans struct {
		Word string `json:"word"`
	}
	req := Request{Task: "x", System: "s", Prompt: "p", Schema: Obj("word", Str("a word"))}
	bad, good := fakeReply{"schema_enforcement_failed", []string{`{"word":"half`}}, fakeReply{"end_turn", []string{`{"word":"ha`, `{"word":"ready"}`}}

	a, seen := fakeAPI(t, bad, good)
	out, resp, err := JSON[ans](context.Background(), &Metered{Pick: func() (Engine, error) { return a, nil }}, req)
	if err != nil || out.Word != "ready" || len(*seen) != 2 {
		t.Fatalf("%q, %v after %d requests", out.Word, err, len(*seen))
	}
	if (*seen)[0]["model"] != "claude-opus-5-6" || (*seen)[0]["thinking"] != nil {
		t.Errorf("sent %v", (*seen)[0])
	}
	if resp.Text != `{"word":"ready"}` { // the last block alone
		t.Errorf("read %q", resp.Text)
	}
	if resp.Cost != 24 { // a million in at $4 and a million out at $20
		t.Errorf("cost %v", resp.Cost)
	}

	a, seen = fakeAPI(t, bad)
	_, _, err = JSON[ans](context.Background(), &Metered{Pick: func() (Engine, error) { return a, nil }}, req)
	if err == nil || len(*seen) != 2 {
		t.Fatalf("%v after %d requests; it has to end", err, len(*seen))
	}
}

func TestModelsOnOffer(t *testing.T) {
	for _, m := range Models {
		if _, ok := prices[m.ID]; !ok {
			t.Errorf("%s has no price", m.ID)
		}
	}
	for _, id := range []string{"claude-opus-5-6", "claude-sonnet-5-6", "claude-opus-5-5", "claude-sonnet-5-5", DefaultModel, CheapModel} {
		if !KnownModel(id) {
			t.Errorf("%s can't be chosen", id)
		}
	}
	err := classifyCLI("There's an issue with the selected model (claude-opus-5-6). It may not exist or you may not have access to it. Run /model to pick a different model.")
	if a, ok := err.(*AuthError); !ok || !strings.Contains(a.Msg, "claude update") {
		t.Errorf("an old Claude Code: %v", err)
	}
}
