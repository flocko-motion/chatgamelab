package engine

import (
	"context"
	"strings"
	"testing"
)

// Each setting falls back on its own.
func TestTextFallsBackPerSetting(t *testing.T) {
	got := Text{Style: StyleSimple}.Or(Text{Length: LengthShort, Style: StyleLiterary}).Or(NormalText())
	if want := (Text{Length: LengthShort, Style: StyleSimple}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := (Text{}).Or(NormalText()); got != NormalText() {
		t.Errorf("nothing set gives %+v, want normal", got)
	}
}

func TestTextRefusesWhatThereIsNoneOf(t *testing.T) {
	for _, ok := range []Text{{}, NormalText(), {Length: LengthLong}, {Style: StyleLiterary}} {
		if err := ok.Check(); err != nil {
			t.Errorf("%+v is refused: %v", ok, err)
		}
	}
	for _, bad := range []Text{{Length: "huge"}, {Style: "long"}} {
		if bad.Check() == nil {
			t.Errorf("%+v is taken", bad)
		}
	}
}

func chosen(length TextLength, style TextStyle) TextChange {
	return TextChange{Length: &length, Style: &style}
}

// The player's choice holds before the default, each part on its own; ended
// during play, the default holds again. It is stored, and a resumed session
// keeps it.
func TestTextChangedDuringPlayIsKept(t *testing.T) {
	store := &MemoryPersist{}
	spec := SessionSpec{
		Subgenre: SubgenreAdventureRounds, ID: "text", Persist: store,
		Text: Text{Length: LengthLong}, TextDefault: Text{Length: LengthShort, Style: StyleSimple},
	}
	s, err := Launch(context.Background(), spec, []Offer{MockOffer()})
	if err != nil {
		t.Fatal(err)
	}
	narrates := func(s *Session, count, style string) {
		t.Helper()
		if got := s.Prompts()["expand"]; !strings.Contains(got, count+" words") || !strings.Contains(got, style) {
			t.Errorf("the game narrates by %q, want %s words and %q", got, count, style)
		}
	}
	narrates(s, "100-140", "simple language")

	got, err := s.SetText(chosen("", StyleLiterary))
	if err != nil {
		t.Fatal(err)
	}
	want := SessionText{Own: Text{Style: StyleLiterary}, Default: Text{Length: LengthShort, Style: StyleSimple}}
	if got != want || s.Snapshot().Text != want {
		t.Errorf("after the change the session has %+v, its snapshot %+v, want %+v", got, s.Snapshot().Text, want)
	}
	narrates(s, "15-30", "literary voice")

	if _, err := s.SetText(chosen("huge", "")); err == nil {
		t.Error("a length there is none of was taken")
	}
	s.Close()

	resumed, err := Resume(context.Background(), "text", store, []Offer{MockOffer()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	if resumed.Text() != want {
		t.Errorf("the resumed session has %+v, want %+v", resumed.Text(), want)
	}
	narrates(resumed, "15-30", "literary voice")
}

// A prompt set back to the genre's own is no override any more, so a resumed
// session's follows the text.
func TestAPromptSetBackIsNoOverride(t *testing.T) {
	store := &MemoryPersist{}
	s, err := Launch(context.Background(), SessionSpec{Subgenre: SubgenreAdventureRounds, ID: "back", Persist: store}, []Offer{MockOffer()})
	if err != nil {
		t.Fatal(err)
	}
	own := s.Prompts()["expand"]
	for _, text := range []string{"Tell it in rhyme.", own} {
		if err := s.SetPrompt("expand", text); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()
	stored, err := store.LoadState(context.Background(), "back")
	if err != nil {
		t.Fatal(err)
	}
	if text, kept := stored.Spec.PromptOverride["expand"]; kept {
		t.Errorf("the override is still stored: %q", text)
	}
}
