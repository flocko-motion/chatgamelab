package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"engine/internal/ports"
)

// recorded is the lines a recorder stores for what crosses the wires, those
// still under way last.
func recorded(t *testing.T, passages ...ports.Passage) []string {
	t.Helper()
	var lines []recordLine
	r := newWireRecorder(func(_ context.Context, e SessionEvent) error {
		var l recordLine
		if err := json.Unmarshal([]byte(e.Value), &l); err != nil {
			t.Error(err)
		}
		lines = append(lines, l)
		return nil
	}, func(error) {})
	for _, p := range passages {
		r.wire(p)
	}
	open, err := r.read(context.Background(), func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range append(lines, open...) {
		out = append(out, strings.TrimSpace(l.Parts[0].Text+" "+l.End))
	}
	return out
}

func same(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("recorded %q, want %q", got, want)
	}
}

// Two speakers in quick exchange have a line for each time one spoke, in the
// order they spoke.
func TestAnUtteranceEndsAsTheOtherSpeakerBegins(t *testing.T) {
	said := func(who, text string) ports.Passage {
		return ports.Passage{From: "live", To: "observer", Kind: ports.KindTranscript, Value: ports.Fragment{Speaker: who, Text: text}}
	}
	same(t, recorded(t, said("player", "Hi"), said("character", "Hel"), said("character", "lo"), said("player", "How are you")),
		"player: Hi", "character: Hello", "player: How are you unfinished")
}

// A stream's markers shape its line: withdrawn text is marked, replaced text
// stands as replaced.
func TestAStreamsMarkersShapeItsLine(t *testing.T) {
	piece := func(p ports.Piece) ports.Passage {
		return ports.Passage{From: "expand", To: "out-text", Kind: ports.KindStream, Value: p}
	}
	same(t, recorded(t, piece("bro"), piece(ports.PieceDiscard), piece("one "), piece(ports.PieceReplace+"two"), piece(ports.PieceClose), piece(ports.PieceClose)),
		"bro dropped", "two")
}
