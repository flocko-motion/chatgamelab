package blocks

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/ports"
)

// pickyLive refuses the voices it is told to, and opens the mock's
// conversation in any other.
type pickyLive struct {
	refuses []string
	fails   error

	mu    sync.Mutex
	asked []string
}

func (l *pickyLive) Open(ctx context.Context, cfg adapters.LiveConfig) (adapters.LiveConn, error) {
	l.mu.Lock()
	l.asked = append(l.asked, cfg.Voice)
	l.mu.Unlock()
	if l.fails != nil {
		return nil, l.fails
	}
	if slices.Contains(l.refuses, cfg.Voice) {
		return nil, fmt.Errorf("%w: %s was not found", adapters.ErrVoiceRefused, cfg.Voice)
	}
	return mock.Live{}.Open(ctx, cfg)
}

// voicedSession is a conversation built with a voice and given another.
func voicedSession(live adapters.Live) (*LiveSession, *ports.Journal) {
	b := NewLiveSession("live-session", live, adapters.LiveConfig{Voice: "built"}, 0)
	b.VoiceWait = 200 * time.Millisecond
	b.voice = "voice_made"
	journal := ports.NewJournal(100, nil)
	b.UseJournal(journal)
	return b, journal
}

func warnings(j *ports.Journal, kind string) []string {
	var details []string
	for _, e := range j.Entries() {
		if e.Kind == kind && e.Level == ports.LevelWarning {
			details = append(details, e.Detail)
		}
	}
	return details
}

// openOnce opens one conversation as a browser's offer would.
func openOnce(t *testing.T, b *LiveSession) error {
	t.Helper()
	conn, err := b.open(context.Background(), offer{sdp: "v=0", answer: make(chan string, 1), fail: make(chan error, 1)})
	if err == nil {
		_ = conn.Close()
	}
	return err
}

// A refused voice falls back to the one cast for the character, which may
// still be on its way, then to the one it is built with, then to the
// provider's default; each step is journalled with the reason.
func TestARefusedVoiceFallsBackInOrder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cast    string
		refuses []string
		asked   []string
	}{
		{"to the cast voice", "flitz", []string{"voice_made"}, []string{"voice_made", "flitz"}},
		{"to the built one without a cast", "", []string{"voice_made"}, []string{"voice_made", "built"}},
		{"past a cast voice refused too", "flitz", []string{"voice_made", "flitz"}, []string{"voice_made", "flitz", "built"}},
		{"to the default at last", "flitz", []string{"voice_made", "flitz", "built"}, []string{"voice_made", "flitz", "built", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live := &pickyLive{refuses: tc.refuses}
			b, journal := voicedSession(live)
			in := b.FallbackVoiceInPort()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go b.holdFallback(ctx)
			if tc.cast != "" {
				go func() {
					time.Sleep(20 * time.Millisecond)
					in <- tc.cast
				}()
			}

			if err := openOnce(t, b); err != nil {
				t.Fatalf("the conversation did not open: %v", err)
			}
			if !slices.Equal(live.asked, tc.asked) {
				t.Errorf("asked in %q, want %q", live.asked, tc.asked)
			}
			told := warnings(journal, "voice-refused")
			if len(told) != len(tc.refuses) || !strings.Contains(told[0], "voice_made was not found") {
				t.Errorf("journalled %q, want each refusal with its reason", told)
			}

			// The next conversation does not ask in a refused voice again.
			live.asked = nil
			if err := openOnce(t, b); err != nil {
				t.Fatalf("the second conversation did not open: %v", err)
			}
			if want := tc.asked[len(tc.asked)-1:]; !slices.Equal(live.asked, want) {
				t.Errorf("the second asked in %q, want %q", live.asked, want)
			}
		})
	}
}

// A provider that refuses every voice ends the attempt, and a failure that is
// not about the voice is not asked again in another.
func TestAnotherFailureIsNotTakenForTheVoice(t *testing.T) {
	all := &pickyLive{refuses: []string{"voice_made", "built", ""}}
	b, _ := voicedSession(all)
	if err := openOnce(t, b); !errors.Is(err, adapters.ErrVoiceRefused) || len(all.asked) != 3 {
		t.Errorf("asked in %q: %v, want each voice once, then the refusal", all.asked, err)
	}

	rejected := &pickyLive{fails: adapters.ErrKeyRejected}
	b, journal := voicedSession(rejected)
	if err := openOnce(t, b); !errors.Is(err, adapters.ErrKeyRejected) || len(rejected.asked) != 1 {
		t.Errorf("asked in %q: %v, want one attempt", rejected.asked, err)
	}
	if told := warnings(journal, "voice-refused"); len(told) != 0 {
		t.Errorf("a rejected key was told as a refused voice: %q", told)
	}
}
