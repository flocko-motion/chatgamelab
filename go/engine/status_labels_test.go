package engine_test

import (
	"strings"
	"testing"
	"time"

	"engine"
)

// germanAdventure is an English game with status fields, played in German.
func germanAdventure(id string) engine.SessionSpec {
	return engine.SessionSpec{
		Subgenre: engine.SubgenreAdventureRounds, ID: id, Language: "de",
		Status: map[string]string{"Health": "100", "Gold": "5"},
	}
}

// translated is the cost the translation shows in insights, if any.
func translated(report engine.UsageReport) (engine.UsageRecord, bool) {
	for _, record := range report.ByNode {
		if record.Node == "translate-status" {
			return record, true
		}
	}
	return engine.UsageRecord{}, false
}

// waitForTranslationCost waits until the translation shows in insights, priced:
// its cost travels apart from the labels, and may come after them.
func waitForTranslationCost(t *testing.T, s *engine.Session) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		record, ok := translated(s.Usage())
		if ok && record.Cost > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the translation shows in usage as %+v (found %v), want it priced", record, ok)
		}
	}
}

// A German session of an English game labels its status fields in German:
// the labels are stored with the spec, reach the page live and on its
// topology, and the call shows in insights with its cost.
func TestStatusLabelsAreStoredAndSent(t *testing.T) {
	store := &engine.MemoryPersist{}
	s := launchStored(t, store, germanAdventure("labels"))
	waitFor(t, s, "labels", "{")
	waitForTurn(t, s, "[story turn 2]")

	// The mock translates by echoing what it was asked.
	labels := s.Topology().StatusLabels
	for _, name := range []string{"Health", "Gold"} {
		if !strings.HasPrefix(labels[name], "[mock-tool] ") {
			t.Errorf("the topology labels %s as %q, want the mock's translation", name, labels[name])
		}
	}
	waitForTranslationCost(t, s)

	// Closing writes the last checkpoint.
	s.Close()
	stored, err := store.LoadState(t.Context(), "labels")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Spec.StatusLabels["Health"] != labels["Health"] {
		t.Errorf("the stored spec labels Health %q, want %q", stored.Spec.StatusLabels["Health"], labels["Health"])
	}
}

// A resumed session has its labels from the start and translates nothing
// again.
func TestAResumedSessionKeepsItsLabels(t *testing.T) {
	store := &engine.MemoryPersist{}
	first := launchStored(t, store, germanAdventure("relabel"))
	waitForTurn(t, first, "[story turn 2]")
	spent, _ := translated(first.Usage())
	want := first.Topology().StatusLabels["Health"]
	first.Close()

	resumed := resume(t, store, "relabel")
	if got := resumed.Topology().StatusLabels["Health"]; got != want {
		t.Errorf("the resumed topology labels Health %q, want %q", got, want)
	}
	if err := resumed.Say("I look around"); err != nil {
		t.Fatal(err)
	}
	waitForTurn(t, resumed, "[story turn 4]")
	if again, _ := translated(resumed.Usage()); again.InputTokens != spent.InputTokens {
		t.Errorf("the resumed session spent %d input tokens translating, want the first run's %d", again.InputTokens, spent.InputTokens)
	}
}

// A game without status fields asks for no translation and has no labels.
func TestNoStatusFieldsNoLabels(t *testing.T) {
	spec := germanAdventure("plain")
	spec.Status = nil
	s := launchStored(t, &engine.MemoryPersist{}, spec)
	defer s.Close()
	waitForTurn(t, s, "[story turn 2]")
	if labels := s.Topology().StatusLabels; len(labels) != 0 {
		t.Errorf("a game without status fields is labelled %v", labels)
	}
	if record, ok := translated(s.Usage()); ok && record.InputTokens > 0 {
		t.Errorf("a game without status fields was translated: %+v", record)
	}
}
