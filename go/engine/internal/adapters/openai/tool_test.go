package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"engine/internal/adapters"
)

// A look at a picture sends the words, then the picture inline, and asks for
// JSON of the schema.
func TestToolShowsAPicture(t *testing.T) {
	var seen map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&seen)
		_, _ = w.Write([]byte(`{"output":[{"content":[]},{"content":[{"text":"{\"ok\":true}"}]}],"usage":{}}`))
	}))
	defer srv.Close()
	old := ResponsesURL
	ResponsesURL = srv.URL
	defer func() { ResponsesURL = old }()

	png := []byte("\x89PNG\r\n\x1a\nrest")
	tool := NewTool(func(context.Context) (string, error) { return "k", nil }, "gpt-test")
	text, _, err := tool.QueryImage(context.Background(), "judge", "the picture:", png, adapters.Schema{Name: "v", Body: map[string]any{"type": "object"}})
	if err != nil || text != `{"ok":true}` {
		t.Fatalf("text %q, err %v", text, err)
	}
	input, _ := seen["input"].([]any)
	if len(input) != 1 {
		t.Fatalf("input = %#v", seen["input"])
	}
	parts, _ := input[0].(map[string]any)["content"].([]any)
	if len(parts) != 2 {
		t.Fatalf("parts = %#v", parts)
	}
	first, _ := parts[0].(map[string]any)
	second, _ := parts[1].(map[string]any)
	if first["type"] != "input_text" || first["text"] != "the picture:" || second["type"] != "input_image" || second["image_url"] != adapters.DataURL(png) {
		t.Errorf("parts = %#v", parts)
	}
	if seen["text"] == nil {
		t.Error("no format asked for")
	}
}

// A reply cut off partway may come through on a retry.
func TestToolReplyCutOffMayPass(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { cutOff(w, `{"output":[{"cont`) }))
	defer srv.Close()
	old := ResponsesURL
	ResponsesURL = srv.URL
	defer func() { ResponsesURL = old }()

	tool := NewTool(func(context.Context) (string, error) { return "k", nil }, "gpt-test")
	if _, _, err := tool.Query(context.Background(), "judge", "hello"); !errors.Is(err, adapters.ErrTransient) {
		t.Errorf("err = %v, want one that may pass", err)
	}
}

// A call's effort goes out through the slot a session holds its tool in; a
// call without one leaves it to the model.
func TestToolSendsTheEffortOfACall(t *testing.T) {
	var seen map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = nil
		_ = json.NewDecoder(r.Body).Decode(&seen)
		_, _ = w.Write([]byte(`{"output":[{"type":"message","content":[{"type":"output_text","text":"900"}]}]}`))
	}))
	defer srv.Close()
	old := ResponsesURL
	ResponsesURL = srv.URL
	defer func() { ResponsesURL = old }()

	var slot adapters.ToolSlot
	slot.Set(NewTool(func(context.Context) (string, error) { return "sk-test", nil }, "gpt-6-luna"))
	if _, _, err := adapters.QueryEffort(context.Background(), &slot, "s", "u", adapters.EffortLow); err != nil {
		t.Fatal(err)
	}
	if got, _ := seen["reasoning"].(map[string]any); got["effort"] != "low" {
		t.Errorf("reasoning sent as %v, want effort low", seen["reasoning"])
	}
	if _, _, err := slot.Query(context.Background(), "s", "u"); err != nil {
		t.Fatal(err)
	}
	if _, sent := seen["reasoning"]; sent {
		t.Errorf("a plain call sent reasoning %v", seen["reasoning"])
	}
}
