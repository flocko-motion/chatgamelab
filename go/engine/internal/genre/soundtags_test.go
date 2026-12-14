package genre

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// soundTool names sounds in German and counts what it was asked; anything
// else, the greeting or the voice brief, the mock answers.
type soundTool struct {
	mock.Tool
	fail bool

	mu    sync.Mutex
	asked []string
}

var germanSounds = map[string]string{"laugh": "[lacht]\n", "lip smack": "schmatzt", "kazoo solo": "„Kazoo-Solo“"}

func (s *soundTool) Query(ctx context.Context, system, user string) (string, adapters.Usage, error) {
	if !strings.HasPrefix(system, translateSoundsPrompt) {
		return s.Tool.Query(ctx, system, user)
	}
	s.mu.Lock()
	s.asked = append(s.asked, user)
	s.mu.Unlock()
	if s.fail {
		return "", adapters.Usage{}, errors.New("down")
	}
	return germanSounds[user], adapters.Usage{Model: "tool-model", InputTokens: 10, OutputTokens: 2}, nil
}

func (s *soundTool) sounds() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.asked...)
}

// pieces streams pieces through the block naming sounds, and reads back the
// utterance they make.
func pieces(t *testing.T, sounds *blocks.StreamToolCall, in ...string) string {
	t.Helper()
	out := sounds.StreamOutPort()
	for _, p := range in {
		sounds.StreamInPort() <- ports.Piece(p)
	}
	sounds.StreamInPort() <- ports.PieceClose
	var got strings.Builder
	for {
		select {
		case p := <-out:
			if p == ports.PieceClose {
				return got.String()
			}
			got.WriteString(string(p))
		case <-time.After(3 * time.Second):
			t.Fatalf("the utterance never ended; read %q", got.String())
		}
	}
}

func startSounds(t *testing.T, tool adapters.Tool) *blocks.StreamToolCall {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	sounds := newCharacterSounds(tool, NPCLivePrompts, "de-DE", "sounds").blocks[0]
	sounds.Backoff = nil
	sounds.Start(ctx)
	return sounds
}

// The transcript names sounds in English whatever the character speaks; the
// player reads them in the game's language, the words around them untouched.
func TestSoundsReadInTheGamesLanguage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		pieces []string
		want   string
	}{
		{"a sound", []string{"Mhm. [lip smack] Ich bin Fliesenleger."}, "Mhm. [schmatzt] Ich bin Fliesenleger."},
		{"a sound split across pieces", []string{"Gut. [la", "u", "gh] Weiter."}, "Gut. [lacht] Weiter."},
		{"brackets that name no sound stay", []string{"Siehe [1] und [Kapitel 3]. Oder [übrigens]."}, "Siehe [1] und [Kapitel 3]. Oder [übrigens]."},
		{"an unclosed bracket is held only so long", []string{"[" + strings.Repeat("x", maxSoundTag+5), " und [laugh]"}, "[" + strings.Repeat("x", maxSoundTag+5) + " und [lacht]"},
		{"the reply is tidied", []string{"[kazoo solo]"}, "[Kazoo-Solo]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := pieces(t, startSounds(t, &soundTool{}), tc.pieces...); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A sound is asked of the model once in a game and billed once; asked again,
// the block answers it from its own memory.
func TestASoundIsAskedOnce(t *testing.T) {
	tool := &soundTool{}
	sounds := startSounds(t, tool)
	usage := sounds.UsageOutPort()

	if got := pieces(t, sounds, "[laugh] Ja. [laugh]"); got != "[lacht] Ja. [lacht]" {
		t.Fatalf("got %q", got)
	}
	if got := pieces(t, sounds, "[laugh]"); got != "[lacht]" {
		t.Fatalf("again: got %q", got)
	}
	if asked := tool.sounds(); len(asked) != 1 {
		t.Errorf("the model was asked %q, want once", asked)
	}
	select {
	case used := <-usage:
		if used.Node != "sounds" || used.Model != "tool-model" || used.InputTokens != 10 {
			t.Errorf("billed %+v", used)
		}
	case <-time.After(time.Second):
		t.Fatal("the call was not billed")
	}
	select {
	case used := <-usage:
		t.Errorf("billed again: %+v", used)
	case <-time.After(50 * time.Millisecond):
	}
}

// When the model fails, the sound stays as the transcript named it, and is
// asked again next time.
func TestAFailedTranslationKeepsTheSound(t *testing.T) {
	tool := &soundTool{fail: true}
	sounds := startSounds(t, tool)
	for range 2 {
		if got := pieces(t, sounds, "[laugh]"); got != "[laugh]" {
			t.Fatalf("got %q, want the sound unchanged", got)
		}
	}
	if n := len(tool.sounds()); n != 2 {
		t.Errorf("the model was asked %d times, want each time", n)
	}
}

// laughingLive is the mock conversation, its character laughing before each
// line, as GPT-Live's transcript names the sound.
type laughingLive struct{ inner adapters.Live }

func (l laughingLive) Open(ctx context.Context, cfg adapters.LiveConfig) (adapters.LiveConn, error) {
	conn, err := l.inner.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	c := &laughingConn{LiveConn: conn, events: make(chan adapters.LiveEvent, 64)}
	go c.laugh()
	return c, nil
}

type laughingConn struct {
	adapters.LiveConn
	events chan adapters.LiveEvent
}

func (c *laughingConn) Events() <-chan adapters.LiveEvent { return c.events }

func (c *laughingConn) laugh() {
	defer close(c.events)
	for e := range c.LiveConn.Events() {
		if e.Kind == adapters.EventText && e.Speaker == adapters.SpeakerCharacter {
			e.Text = "[laugh] " + e.Text
		}
		c.events <- e
	}
}

func inGerman(cfg NPCLiveConfig) NPCLiveConfig {
	cfg.Language = "de"
	return cfg
}

func inGermanDuo(cfg NPCDuoConfig) NPCDuoConfig {
	cfg.Language = "de"
	return cfg
}

// readUntil reads a page's stream until it has carried want, and returns
// what it read.
func readUntil(t *testing.T, stream chan string, want string) string {
	t.Helper()
	var read strings.Builder
	deadline := time.After(5 * time.Second)
	for !strings.Contains(read.String(), want) {
		select {
		case s := <-stream:
			read.WriteString(s)
		case <-deadline:
			t.Fatalf("the page never read %q; it read %q", want, read.String())
		}
	}
	return read.String()
}

// In a German game the player reads the character's laugh in German; the
// director and the conversation's memory keep the transcript's English.
func TestALiveCharactersLaughReadsInGerman(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tool := &soundTool{}
	opener := &recordingLive{opened: make(chan adapters.LiveConfig, 4), inner: laughingLive{mock.Live{}}}
	cfg := inGerman(mockNPCConfig("refuse passage"))
	cfg.Tool, cfg.Live = tool, opener
	cfg.IdleAfter = 150 * time.Millisecond
	n := mustNPCLive(t, cfg)
	if err := n.Graph.Validate(); err != nil {
		t.Fatal(err)
	}

	pauses, invites := n.Live.Pauses(), n.Live.Invitations()
	n.Graph.Start(ctx)
	waitFor(t, invites, "an invitation to connect")
	connect(t, ctx, n)
	opened(t, opener)

	if read := readUntil(t, streamOf(n, "text"), "[lacht]"); strings.Contains(read, "[laugh]") {
		t.Errorf("the page read the English sound: %q", read)
	}

	detail, _ := n.Graph.Inspect("observer")
	heard := ""
	for _, in := range detail.Inputs {
		heard += in.Value
	}
	if !strings.Contains(heard, "[laugh]") || strings.Contains(heard, "[lacht]") {
		t.Errorf("the director read %q, want the transcript's English", heard)
	}

	waitFor(t, pauses, "the conversation to be let go")
	waitFor(t, invites, "a second invitation after the pause")
	connect(t, ctx, n)
	if said := strings.Join(texts(opened(t, opener).History), " "); !strings.Contains(said, "[laugh]") {
		t.Errorf("the resumed conversation remembers %q, want the transcript's English", said)
	}
}

// In a German duo each character's laugh reaches the page in German.
func TestADuosLaughsReadInGerman(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := inGermanDuo(mockDuoConfig("refuse passage"))
	cfg.Tool, cfg.Live, cfg.IdleAfter = &soundTool{}, laughingLive{mock.Live{}}, time.Hour
	n := mustNPCDuo(t, cfg)
	if err := n.Graph.Validate(); err != nil {
		t.Fatal(err)
	}
	invites, partner := n.Live.Invitations(), n.Partner.Invitations()
	n.Graph.Start(ctx)
	waitFor(t, invites, "an invitation to connect the first")
	waitFor(t, partner, "an invitation to connect the second")
	connect(t, ctx, n)
	if _, err := n.Partner.Connect(ctx, "v=0 mock offer"); err != nil {
		t.Fatal(err)
	}

	for _, stream := range []string{"text", "text-b"} {
		if read := readUntil(t, streamOf(n, stream), "[lacht]"); strings.Contains(read, "[laugh]") {
			t.Errorf("%s read the English sound: %q", stream, read)
		}
	}
}

// An English game, or one whose language is left to the model, has no block
// naming sounds, and makes no call for one.
func TestAnEnglishGameMakesNoSoundCalls(t *testing.T) {
	for _, language := range []string{"", "en", "en-GB"} {
		t.Run("language "+language, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			tool := &soundTool{}
			cfg := mockNPCConfig("refuse passage")
			cfg.Language, cfg.Tool, cfg.Live, cfg.IdleAfter = language, tool, laughingLive{mock.Live{}}, time.Hour
			n := mustNPCLive(t, cfg)
			if _, found := n.Graph.Inspect("sounds"); found {
				t.Error("an English game has a block naming sounds")
			}
			if _, found := n.Prompts[PromptTranslateSounds]; found {
				t.Error("an English game shows the prompt naming sounds")
			}

			invites := n.Live.Invitations()
			n.Graph.Start(ctx)
			waitFor(t, invites, "an invitation to connect")
			connect(t, ctx, n)
			readUntil(t, streamOf(n, "text"), "[laugh]")
			if asked := tool.sounds(); len(asked) > 0 {
				t.Errorf("an English game asked for sounds %q", asked)
			}
		})
	}
}
