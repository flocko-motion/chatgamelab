package genre

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/blocks"
)

// udoTool casts every character in the voice udo, masculine and German.
type udoTool struct{ mock.Tool }

func (udoTool) QuerySchema(context.Context, string, string, adapters.Schema) (string, adapters.Usage, error) {
	return `{"description":"Adult masculine voice, warm","voice":"udo"}`, adapters.Usage{}, nil
}

// forgetfulLive no longer has the voices made on its account.
type forgetfulLive struct {
	mu    sync.Mutex
	asked []string
}

func (l *forgetfulLive) Open(ctx context.Context, cfg adapters.LiveConfig) (adapters.LiveConn, error) {
	l.mu.Lock()
	l.asked = append(l.asked, cfg.Voice)
	l.mu.Unlock()
	if cfg.Voice == "voice_gone" {
		return nil, fmt.Errorf("%w: voice_gone was not found", adapters.ErrVoiceRefused)
	}
	return mock.Live{}.Open(ctx, cfg)
}

// A character whose own voice, made for an earlier session, is gone from the
// provider speaks in the built-in voice its brief cast it in, though the made
// voice was given ahead of the brief.
func TestACharacterWhoseMadeVoiceIsGoneSpeaksInItsCastVoice(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	const style = "Eros Ramazzotti, a sensual Italian voice."
	store := &adapters.MemoryVoices{}
	hash := blocks.StyleHash(style)
	if _, err := store.Claim(ctx, hash); err != nil {
		t.Fatal(err)
	}
	if err := store.Record(ctx, hash, "voice_gone"); err != nil {
		t.Fatal(err)
	}
	slot := &adapters.VoicesSlot{}
	slot.Set(&mock.Voices{}, store)

	live := &forgetfulLive{}
	w, err := NewNPCLive(NPCLiveConfig{
		Live: live, Tool: udoTool{}, Scenario: "You are Roberto, who teaches Italian.",
		GalleryImage: mock.GalleryImage("lighthouse"), InitPrompt: "Begin.", Language: "de",
		VoiceStyle: style, VoiceChoices: map[string]VoiceChoice{VoiceCharacter: VoiceCustom},
		Voices: slot, BuiltinVoices: castVoices,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Graph.Validate(); err != nil {
		t.Fatal(err)
	}
	invited := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invited)
	connecting, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	if _, err := w.Live.Connect(connecting, "v=0 mock offer"); err != nil {
		t.Fatalf("connect: %v", err)
	}
	live.mu.Lock()
	defer live.mu.Unlock()
	if !slices.Equal(live.asked, []string{"voice_gone", "udo"}) {
		t.Errorf("asked in %q, want the made voice, then udo as cast", live.asked)
	}
}
