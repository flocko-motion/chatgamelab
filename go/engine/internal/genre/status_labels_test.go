package genre

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
)

// labelTool translates status field names as a model would, each name
// prefixed "DE:", and counts the translations asked of it. Every other call
// it answers as the mock does.
type labelTool struct {
	mock.Tool
	asked *atomic.Int32
}

func (l labelTool) QuerySchema(ctx context.Context, system, user string, schema adapters.Schema) (string, adapters.Usage, error) {
	if !strings.HasPrefix(user, statusNamesHeading) {
		return l.Tool.QuerySchema(ctx, system, user, schema)
	}
	l.asked.Add(1)
	reply := map[string]string{}
	props, _ := schema.Body["properties"].(map[string]any)
	for name := range props {
		reply[name] = "DE:" + name
	}
	out, err := json.Marshal(reply)
	return string(out), adapters.Usage{Model: "mock-tool", InputTokens: 10, OutputTokens: 5}, err
}

// labelsOf plays an Adventure's opening and answers the labels that reached
// the player, if any did by the time the opening's prose was done, and what
// the game stores.
func labelsOf(t *testing.T, cfg AdventureConfig, stored map[string]string) (labels map[string]string, state map[string]string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := adventure(t, cfg)
	if err := w.Graph.Validate(); err != nil {
		t.Fatal(err)
	}
	if stored != nil {
		if err := w.Graph.RestoreState(stored); err != nil {
			t.Fatal(err)
		}
	}
	out := streamOf(w, "labels")
	if out == nil {
		t.Fatal("Adventure wires no labels stream")
	}
	text := utterances(streamOf(w, "text"))
	w.Graph.Start(ctx)
	if stored != nil {
		w.Say("I look around")
	}
	receiveLine(t, text, "the prose")
	select {
	case got := <-out:
		if err := json.Unmarshal([]byte(got), &labels); err != nil {
			t.Fatalf("the labels are no JSON object: %q", got)
		}
	case <-time.After(50 * time.Millisecond):
	}
	return labels, w.Graph.ExportState()
}

var healthAndGold = map[string]string{"Health": "100", "Gold": "5"}

// Before the opening, the status field names are translated into the
// player's language and reach the page as labels by the game's keys.
func TestStatusFieldsAreLabelledInThePlayersLanguage(t *testing.T) {
	asked := &atomic.Int32{}
	labels, _ := labelsOf(t, AdventureConfig{Tool: labelTool{asked: asked}, Language: "de", Status: healthAndGold}, nil)
	want := map[string]string{"Health": "DE:Health", "Gold": "DE:Gold"}
	if len(labels) != len(want) || labels["Health"] != want["Health"] || labels["Gold"] != want["Gold"] {
		t.Errorf("labels are %v, want %v", labels, want)
	}
	if asked.Load() != 1 {
		t.Errorf("asked to translate %d times, want once", asked.Load())
	}
}

// A game without status fields, or a session without a language, has
// nothing to translate and asks nothing.
func TestNothingToLabelAsksNothing(t *testing.T) {
	for name, cfg := range map[string]AdventureConfig{
		"no status fields": {Language: "de"},
		"no language":      {Status: healthAndGold},
	} {
		asked := &atomic.Int32{}
		cfg.Tool = labelTool{asked: asked}
		labels, _ := labelsOf(t, cfg, nil)
		if asked.Load() != 0 || len(labels) != 0 {
			t.Errorf("%s: asked %d times, labels %v; want nothing", name, asked.Load(), labels)
		}
	}
}

// A failed translation leaves the page the game's own names, and the game
// goes on: the opening is told.
func TestAFailedTranslationLeavesTheNames(t *testing.T) {
	labels, _ := labelsOf(t, AdventureConfig{Tool: refusingTool{}, Language: "de", Status: healthAndGold}, nil)
	if len(labels) != 0 {
		t.Errorf("a failed translation labelled %v", labels)
	}
}

// A resumed Adventure keeps its labels and translates nothing again.
func TestAResumedAdventureKeepsItsLabels(t *testing.T) {
	cfg := AdventureConfig{Tool: labelTool{asked: &atomic.Int32{}}, Language: "de", Status: healthAndGold}
	_, stored := labelsOf(t, cfg, nil)

	asked := &atomic.Int32{}
	cfg.Tool = labelTool{asked: asked}
	labels, _ := labelsOf(t, cfg, stored)
	if asked.Load() != 0 {
		t.Errorf("the resumed session translated %d times, want none", asked.Load())
	}
	if labels["Health"] != "DE:Health" {
		t.Errorf("the resumed session's labels are %v, want the kept ones", labels)
	}
}
