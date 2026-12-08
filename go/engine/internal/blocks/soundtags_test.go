package blocks

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"engine/internal/adapters"
)

// countingTool answers a sound in its own words and counts the calls, so a
// test sees what the model was asked and how often.
type countingTool struct {
	answer string
	err    error
	calls  atomic.Int32
}

func (c *countingTool) Query(_ context.Context, _, user string) (string, adapters.Usage, error) {
	c.calls.Add(1)
	return c.answer, adapters.Usage{Model: "tool-model", InputTokens: 10, OutputTokens: 2}, c.err
}

func pass(s *SoundTags, pieces ...string) (string, int) {
	var out strings.Builder
	held, charged := "", 0
	for _, p := range pieces {
		shown, h := s.Pass(context.Background(), held+p, func(adapters.Usage) { charged++ })
		out.WriteString(shown)
		held = h
	}
	return out.String() + held, charged
}

// The provider names sounds in English whatever the character speaks; the
// player reads them in the game's language, the words around them untouched.
func TestSoundsReadInTheGamesLanguage(t *testing.T) {
	de := NewSoundTags("de-DE", "German", nil)
	for _, tc := range []struct {
		name   string
		pieces []string
		want   string
	}{
		{"a listed sound", []string{"Mhm. [lip smack] Ich bin Fliesenleger."}, "Mhm. [schmatzt] Ich bin Fliesenleger."},
		{"several sounds", []string{"[mouth noise] Ich wusste es. [laugh] Ähm."}, "[Mundgeräusch] Ich wusste es. [lacht] Ähm."},
		{"a sound split across pieces", []string{"Gut. [lip", " sm", "ack] Weiter."}, "Gut. [schmatzt] Weiter."},
		{"case and spacing do not matter", []string{"[Clears  Throat]"}, "[räuspert sich]"},
		{"brackets that name no sound stay", []string{"Siehe [1] und [Kapitel 3]."}, "Siehe [1] und [Kapitel 3]."},
		{"an unknown sound without a model stays English", []string{"[kazoo solo]"}, "[kazoo solo]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := pass(de, tc.pieces...); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A bracket opened and never closed is no sound: it is shown as it came
// rather than held for ever.
func TestAnUnclosedBracketIsNotHeldForEver(t *testing.T) {
	de := NewSoundTags("de", "German", nil)
	long := "[" + strings.Repeat("x", maxSound+5)
	shown, held := de.Pass(context.Background(), long, func(adapters.Usage) {})
	if shown != long || held != "" {
		t.Errorf("shown %q, held %q; want all of it shown", shown, held)
	}
}

// A sound the list lacks is asked of the model once, billed, and read the
// same way in every game after.
func TestAnUnlistedSoundIsLearnedOnce(t *testing.T) {
	tool := &countingTool{answer: "[Kazoo-Solo]\n"}
	fr := NewSoundTags("fr", "French", tool)
	other := NewSoundTags("fr-CA", "French", tool)

	got, charged := pass(fr, "Alors [kazoo solo test] voilà.")
	if got != "Alors [Kazoo-Solo] voilà." || charged != 1 {
		t.Fatalf("got %q, %d calls billed; want the model's word, billed once", got, charged)
	}
	if got, charged := pass(other, "[Kazoo Solo Test]"); got != "[Kazoo-Solo]" || charged != 0 {
		t.Errorf("again: got %q, %d calls billed; want the learned word, nothing billed", got, charged)
	}
	if n := tool.calls.Load(); n != 1 {
		t.Errorf("the model was asked %d times, want once", n)
	}
}

// When the model fails, the sound stays as the provider named it, and nothing
// is learned, so the next game asks again.
func TestAFailedTranslationKeepsTheSound(t *testing.T) {
	tool := &countingTool{err: errors.New("down")}
	de := NewSoundTags("de", "German", tool)
	for range 2 {
		if got, _ := pass(de, "[kazoo failure test]"); got != "[kazoo failure test]" {
			t.Fatalf("got %q, want the sound unchanged", got)
		}
	}
	if n := tool.calls.Load(); n != 2 {
		t.Errorf("the model was asked %d times, want each time", n)
	}
}

// An English game, or one of no known language, needs nothing written.
func TestEnglishNeedsNoSounds(t *testing.T) {
	for _, tag := range []string{"", "en", "en-GB"} {
		if NewSoundTags(tag, "English", nil) != nil {
			t.Errorf("%q: want no translation", tag)
		}
	}
}

// Through the live block: the player reads the character's text in order,
// sounds written, an utterance's end after the words it ends.
func TestTheCharacterSoundsReachThePlayerInOrder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := NewLiveSession("live", nil, adapters.LiveConfig{}, 0)
	b.Sounds = NewSoundTags("de", "German", &countingTool{answer: "Tröte"})
	out := b.TextOutPort()
	b.Start(ctx)

	for _, piece := range []string{"Ich wusste es. [la", "ugh] Und ", "[toot whistle test]", " so."} {
		b.handle(adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerCharacter, Text: piece})
	}
	b.endUtterance()

	var got []string
	for {
		select {
		case s := <-out:
			if s == "" {
				if want := "Ich wusste es. [lacht] Und [Tröte] so."; strings.Join(got, "") != want {
					t.Fatalf("the player read %q, want %q", strings.Join(got, ""), want)
				}
				return
			}
			got = append(got, s)
		case <-time.After(2 * time.Second):
			t.Fatalf("the utterance never ended; read %q", got)
		}
	}
}
