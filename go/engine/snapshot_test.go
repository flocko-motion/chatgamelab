package engine

import (
	"reflect"
	"testing"
)

// Streamed pieces are kept as one text event per finished utterance, followed
// by its close, so the history keeps the story rather than its fragments; a
// discarded utterance is never kept.
func TestRecorderKeepsWholeUtterances(t *testing.T) {
	r := newRecorder()
	var stored []SessionEvent
	for _, e := range []SessionEvent{
		{Stream: "text", Value: "The bri"},
		{Stream: "text", Value: TextDiscard},
		{Stream: "text", Value: "The bridge "},
		{Stream: "image", Value: "<png>"},
		{Stream: "text", Value: "sways."},
		{Stream: "text", Value: ""},
		// A close with nothing open keeps nothing.
		{Stream: "text", Value: ""},
		{Stream: "audio", Value: "<pcm>"},
	} {
		stored = append(stored, r.record(e)...)
	}

	want := []SessionEvent{
		{Stream: "image", Value: "<png>"},
		{Stream: "text", Value: "The bridge sways."},
		{Stream: "text", Value: ""},
	}
	if !reflect.DeepEqual(r.replay(), want) {
		t.Errorf("history = %q, want %q", r.replay(), want)
	}
	if !reflect.DeepEqual(stored, want) {
		t.Errorf("stored = %q, want what the history keeps, in its order", stored)
	}
}

// The player's words in a live conversation arrive in pieces too, and are kept
// as the line they make, which ends the reply it cuts into: what the character
// says after it is an utterance of its own.
func TestRecorderKeepsThePlayersLineWhole(t *testing.T) {
	r := newRecorder()
	for _, e := range []SessionEvent{
		{Stream: "said", Value: "Can I"},
		{Stream: "said", Value: " pass?"},
		{Stream: "said", Value: ""},
		{Stream: "text", Value: "No"},
		{Stream: "said", Value: "Plea"},
	} {
		r.record(e)
	}
	want := []SessionEvent{
		{Stream: "said", Value: "Can I pass?"}, {Stream: "said", Value: ""},
		{Stream: "text", Value: "No"}, {Stream: "text", Value: ""},
	}
	if got := r.replay(); !reflect.DeepEqual(got, want) {
		t.Errorf("history = %q, want %q", got, want)
	}
	r.record(SessionEvent{Stream: "text", Value: ", never."})
	want = []SessionEvent{{Stream: "said", Value: "Plea"}, {Stream: "text", Value: ", never."}}
	if got := r.unfinished(); !reflect.DeepEqual(got, want) {
		t.Errorf("unfinished = %q, want %q", got, want)
	}
}

// An utterance is kept with the name it opened with, through a discard, and
// one still open says its name to a page that reloads meanwhile. A name alone
// is nothing said.
func TestRecorderKeepsAnUtterancesName(t *testing.T) {
	r := newRecorder()
	var stored []SessionEvent
	record := func(values ...string) {
		for _, v := range values {
			stored = append(stored, r.record(SessionEvent{Stream: "text", Value: v})...)
		}
	}
	opening := []SessionEvent{{Stream: "text", Value: TextOpen + "a-1"}}

	record(TextOpen + "a-1")
	if !reflect.DeepEqual(r.replay(), opening) || conversed(r.replay()) || len(stored) != 0 {
		t.Errorf("open: history %q, stored %q; want the name in the history only", r.replay(), stored)
	}
	record("The bri", TextDiscard, "The bridge sways.", "")
	want := append(opening, SessionEvent{Stream: "text", Value: "The bridge sways."}, SessionEvent{Stream: "text", Value: ""})
	if !reflect.DeepEqual(r.replay(), want) || !reflect.DeepEqual(stored, want) {
		t.Errorf("closed: history %q, stored %q; want %q", r.replay(), stored, want)
	}

	// One that failed leaves its name to nobody.
	record(TextOpen+"a-2", TextOpen+"a-3", "On.", "")
	for _, e := range stored {
		if e.Value == TextOpen+"a-2" {
			t.Error("kept the name of an utterance never told")
		}
	}
}

// The history's oldest utterance keeps its name when what came before is let go.
func TestRecorderTrimsNoNameOffItsUtterance(t *testing.T) {
	r := newRecorder()
	for _, v := range []string{TextOpen + "a-1", "The bridge.", ""} {
		r.record(SessionEvent{Stream: "text", Value: v})
	}
	for range historyLimit - 2 {
		r.record(SessionEvent{Stream: "error", Value: "{}"})
	}
	if got := r.replay()[0].Value; got != TextOpen+"a-1" {
		t.Errorf("the history starts with %q", got)
	}
}
