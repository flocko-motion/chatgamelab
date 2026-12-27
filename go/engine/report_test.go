package engine_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"engine"
)

const testKey = "sk-proj-averylongsecretvalue-a1b2"

// report is the session's two texts.
func report(t *testing.T, s *engine.Session) engine.Report {
	t.Helper()
	r, err := s.Report(context.Background(), "2.7.1")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// timeline is a log's lines below its header, each with its content.
func timeline(t *testing.T, log string) string {
	t.Helper()
	_, lines, found := strings.Cut(log, "\n== Timeline ==\n")
	if !found {
		t.Fatalf("the log has no timeline:\n%s", log)
	}
	return lines
}

// inOrder checks that the texts stand in the log one after the other.
func inOrder(t *testing.T, text string, wants ...string) {
	t.Helper()
	rest := text
	for _, want := range wants {
		at := strings.Index(rest, want)
		if at < 0 {
			t.Fatalf("%q is missing, or stands before the ones ahead of it, in:\n%s", want, text)
		}
		rest = rest[at+len(want):]
	}
}

// played is an adventure after its opening and one action.
func played(t *testing.T, store engine.Persist, spec engine.SessionSpec) *engine.Session {
	t.Helper()
	spec.Subgenre = engine.SubgenreAdventureRounds
	s := launchStored(t, store, spec)
	t.Cleanup(s.Close)
	waitForTurn(t, s, "[story turn 2]")
	if err := s.Say("I try to cross the bridge"); err != nil {
		t.Fatal(err)
	}
	waitForTurn(t, s, "[story turn 4]")
	return s
}

// The log follows a turn from block to block: who sent what to whom, with the
// prompts the models were given, in the order it happened.
func TestTheLogFollowsATurnAcrossEveryWire(t *testing.T) {
	s := played(t, &engine.MemoryPersist{}, engine.SessionSpec{ID: "session-wires", Scenario: "A bridge."})
	lines := timeline(t, report(t, s).Log)

	inOrder(t, lines,
		"launched",
		"message  start-game → outline",
		"player-input-text → rephrase (text)\n    I try to cross the bridge",
		"prompt  rephrase → tooling model",
		"    I try to cross the bridge",
		"reply  tooling model → rephrase",
		"message  rephrase → outline (text)\n    [mock-tool] ",
		"prompt  outline → story model",
		"reply  story model → outline",
		"message  outline → expand (text",
		"prompt  expand → story model",
		"utterance  expand → out-text (stream)\n    [story turn 4]",
	)
}

// A wire that carries nothing yet is no gap: each wire that carried something
// has its line. Checked against what insights saw on each wire.
func TestEveryWireThatCarriedSomethingIsInTheLog(t *testing.T) {
	s := played(t, &engine.MemoryPersist{}, engine.SessionSpec{ID: "session-every"})
	// The wires first: a picture may still arrive while the test reads.
	var carried []engine.TopologyEdge
	for _, e := range s.Topology().Edges {
		seen, _ := s.InspectEdge(e.From, e.To, e.Kind)
		if e.Kind != "audio" && e.Kind != "setting" && len(seen.Recent) > 0 {
			carried = append(carried, e)
		}
	}
	lines := timeline(t, report(t, s).Log)
	for _, e := range carried {
		if !strings.Contains(lines, "  "+e.From+" → "+e.To+" (") {
			t.Errorf("%s → %s (%s) carried something and has no line", e.From, e.To, e.Kind)
		}
	}
}

// Streamed text is one line however many pieces it came in, with its start
// and its end; the narration's audio has none.
func TestStreamedTextIsOneLineAndAudioNone(t *testing.T) {
	s := played(t, &engine.MemoryPersist{}, engine.SessionSpec{ID: "session-stream"})
	lines := timeline(t, report(t, s).Log)

	utterances := regexp.MustCompile(`(?m)^(\S+ \S+) – (\S+)  utterance  expand → out-text \(stream\)$`).FindAllString(lines, -1)
	if len(utterances) != 2 {
		t.Errorf("%d utterances of the opening and one turn, want 2: %q", len(utterances), utterances)
	}
	if strings.Contains(lines, "(audio)") || strings.Contains(lines, "out-audio") {
		t.Error("the log holds audio")
	}
}

// A prompt is logged whole, however long.
func TestALongPromptIsLoggedWhole(t *testing.T) {
	scenario := "A bridge. " + strings.Repeat("It is a very long bridge. ", 2000) + "It ends here."
	s := launchStored(t, &engine.MemoryPersist{}, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "session-long", Scenario: scenario})
	defer s.Close()
	waitForTurn(t, s, "[story turn")
	if !strings.Contains(timeline(t, report(t, s).Log), scenario) {
		t.Error("the scenario in the story model's system message was shortened")
	}
}

// The log outlives a restart: what came before stands before the mark, what
// comes after it after.
func TestTheLogSurvivesAResumeAndMarksIt(t *testing.T) {
	store := &engine.MemoryPersist{}
	first := played(t, store, engine.SessionSpec{ID: "session-restart"})
	first.Close()

	resumed := resume(t, store, "session-restart")
	if err := resumed.Say("I keep going"); err != nil {
		t.Fatal(err)
	}
	waitForTurn(t, resumed, "[story turn 6]")
	inOrder(t, timeline(t, report(t, resumed).Log), "launched", "I try to cross the bridge", "resumed", "I keep going")
	if resumed.Journal() == nil || strings.Contains(textOf(resumed.History()), "tooling model") {
		t.Error("the recorder's entries reached the history a page reads")
	}
}

// A page that detaches and attaches again leaves its marks, and the header
// says where and on what the player plays.
func TestAPageReloadIsMarked(t *testing.T) {
	s := launchStored(t, &engine.MemoryPersist{}, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "session-reload"})
	defer s.Close()
	page := engine.Page{Server: "https://play.example.org", Device: "Mozilla/5.0 (iPad) Safari/18"}
	s.PageAttached(page)()
	defer s.PageAttached(page)()

	log := report(t, s).Log
	inOrder(t, timeline(t, log), "attached", "detached", "attached")
	header, _, _ := strings.Cut(log, "== Timeline ==")
	for _, want := range []string{page.Server, page.Device} {
		if !strings.Contains(header, want) {
			t.Errorf("the header lacks %q:\n%s", want, header)
		}
	}
}

// The header holds what debugging needs, and of the key only its name and ends.
func TestTheLogsHeaderHoldsTheDebugDetails(t *testing.T) {
	offer := engine.MockOffer()
	offer.KeyName = "Workshop key"
	offer.Keys = func(context.Context) (string, error) { return testKey, nil }
	s, err := engine.Launch(context.Background(), engine.SessionSpec{
		Subgenre: engine.SubgenreAdventureRounds, ID: "session-header", GameID: "game-17", Title: "The Bridge",
		Scenario: "A troll guards a bridge.\nIt is " + testKey + ".", Language: "de",
		Guardrail: "Keep it gentle.", GuardrailSource: &engine.GuardrailSource{Level: "workshop", Name: "Summer camp"},
		Status: map[string]string{"Mood": "grumpy"}, Persist: &engine.MemoryPersist{},
	}, []engine.Offer{offer})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitForTurn(t, s, "[story turn 2]")

	r := report(t, s)
	header, _, _ := strings.Cut(r.Log, "== Timeline ==")
	for _, want := range []string{
		engine.PublicSessionID("session-header"), "game-17", "The Bridge", "A troll guards a bridge.", "grumpy", "adventure-rounds",
		"version: 2.7.1", "platform: mock", "tier: medium", "story: ", "tooling: ", "language: de",
		"Keep it gentle.", "level: workshop", "name: Workshop key", "sk-…a1b2",
	} {
		if !strings.Contains(header, want) {
			t.Errorf("the header lacks %q:\n%s", want, header)
		}
	}
	if strings.Contains(r.Log, testKey) || strings.Contains(r.Transcript, testKey) {
		t.Error("the whole key appears")
	}
}

// Each text says what it is, and the log's legend explains every kind of line
// and wire its timeline holds.
func TestBothTextsExplainThemselves(t *testing.T) {
	store := &engine.MemoryPersist{}
	first := played(t, store, engine.SessionSpec{ID: "session-legend"})
	first.PageAttached(engine.Page{})()
	first.Close()
	r := report(t, resume(t, store, "session-legend"))

	for name, text := range map[string]string{"transcript": r.Transcript, "log": r.Log} {
		head := strings.Join(strings.SplitN(text, "\n", 6)[:5], "\n")
		if !strings.Contains(head, "ChatGameLab "+name) || !strings.Contains(head, engine.PublicSessionID("session-legend")) {
			t.Errorf("the %s does not begin with what it is and its session: %q", name, head)
		}
	}
	_, rest, _ := strings.Cut(r.Log, "== Legend ==")
	legend, lines, _ := strings.Cut(rest, "== Timeline ==")
	// Also what this session had no occasion for.
	for _, word := range strings.Fields("launched resumed attached detached message utterance prompt reply " +
		"text stream transcript injection props state failure image dropped unfinished") {
		if !regexp.MustCompile(`(?m)^  ` + word + ` +\S`).MatchString(legend) {
			t.Errorf("the legend does not explain %q", word)
		}
	}
	kinds := regexp.MustCompile(`(?m)^\d{4}-\S+ \S+(?: – \S+)?  (\w+)(?:  .* → .* \((\w+)[^)]*\))?`).FindAllStringSubmatch(lines, -1)
	if len(kinds) == 0 {
		t.Fatalf("no lines read in:\n%s", lines)
	}
	for _, m := range kinds {
		for _, word := range m[1:] {
			if word != "" && !regexp.MustCompile(`(?m)^  `+word+` +\S`).MatchString(legend) {
				t.Errorf("the legend does not explain %q:\n%s", word, legend)
			}
		}
	}
}

// The transcript is what the player saw, in order, both sides, readable.
func TestTheTranscriptReadsAsThePlayerSawIt(t *testing.T) {
	s := played(t, &engine.MemoryPersist{}, engine.SessionSpec{
		ID: "session-seen", Title: "The Bridge", Status: map[string]string{"Mood": "grumpy"},
	})
	for deadline := time.Now().Add(3 * time.Second); !hasStream(s.History(), "image") && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	transcript := report(t, s).Transcript
	inOrder(t, transcript, "The Bridge", "[story turn 2]", "Player:\nI try to cross the bridge", "[story turn 4]")
	for _, not := range []string{"base64", "tooling model", `{"`} {
		if strings.Contains(transcript, not) {
			t.Errorf("the transcript holds %q, which no player saw:\n%s", not, transcript)
		}
	}
	for _, want := range []string{"[Picture]", "Mood: "} {
		if !strings.Contains(transcript, want) {
			t.Errorf("the transcript lacks %q:\n%s", want, transcript)
		}
	}
}

// A live conversation's both sides are in the log, with what was put into it
// from the side, even while a line is still being said.
func TestTheLogHoldsALiveConversation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := launchStored(t, &engine.MemoryPersist{}, engine.SessionSpec{
		Subgenre: engine.SubgenreNPCLive, ID: "session-live", Scenario: "You keep a bridge.", Guardrail: "Keep it gentle.",
	})
	defer s.Close()
	if err := awaitConnection(ctx, s); err != nil {
		t.Fatal(err)
	}
	// The character has begun, so the direction does not overtake its cue.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if detail, _ := s.Inspect("live-session"); len(detail.Transcript) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the character never spoke")
		}
	}
	if err := s.Inject("observer", "direction", "Keep the bridge closed."); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		lines := timeline(t, report(t, s).Log)
		if strings.Contains(lines, "steered: Keep the bridge closed.") {
			inOrder(t, lines, "prompt  live-session → live model", "[guardrail]\n    Keep it gentle.",
				"observer → live-session (injection)\n    direction: Keep the bridge closed.")
			if !strings.Contains(lines, "utterance  live-session → observer (transcript)") {
				t.Errorf("the conversation's transcript is missing:\n%s", lines)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the steered line never reached the log:\n%s", lines)
		}
	}
}

// A key that has stopped paying is blotted out as well as the one that pays.
func TestAReplacedKeyStaysBlottedOut(t *testing.T) {
	keyed := func(key string) []engine.Offer {
		offer := engine.MockOffer()
		offer.Keys = func(context.Context) (string, error) { return key, nil }
		return []engine.Offer{offer}
	}
	const newKey = "sk-proj-anotherlongsecretvalue-c3d4"
	s, err := engine.Launch(context.Background(), engine.SessionSpec{
		Subgenre: engine.SubgenreAdventureRounds, ID: "session-rotated", Scenario: "It is " + testKey + ".", Persist: &engine.MemoryPersist{},
	}, keyed(testKey))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	waitForTurn(t, s, "[story turn 2]")
	report(t, s)
	if err := s.Adapt(keyed(newKey)); err != nil {
		t.Fatal(err)
	}
	r := report(t, s)
	if !strings.Contains(r.Log, "sk-…c3d4") {
		t.Error("the header does not show the key that pays")
	}
	for _, key := range []string{testKey, newKey} {
		if strings.Contains(r.Log+r.Transcript, key) {
			t.Errorf("the whole key %s appears", shortened(key))
		}
	}
}

func shortened(key string) string { return key[len(key)-4:] }

// slowRead is a store that takes a while to read back.
type slowRead struct{ engine.MemoryPersist }

func (p *slowRead) LoadHistory(ctx context.Context, id string) ([]engine.SessionEvent, error) {
	time.Sleep(3 * time.Millisecond)
	return p.MemoryPersist.LoadHistory(ctx, id)
}

// A report taken in the middle of play has each utterance once, finished or
// still under way.
func TestAReportDuringPlayHoldsEachUtteranceOnce(t *testing.T) {
	s := launchStored(t, &slowRead{}, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "session-during"})
	defer s.Close()
	utterance := regexp.MustCompile(`(?m)^(\S+ \S+) – \S+  utterance  ([^\[\n]*)`)
	played := make(chan struct{})
	go func() {
		defer close(played)
		time.Sleep(200 * time.Millisecond)
		_ = s.Say("I try to cross the bridge")
		time.Sleep(200 * time.Millisecond)
	}()
	for playing := true; playing; {
		select {
		case <-played:
			playing = false
		default:
		}
		seen := map[string]bool{}
		for _, m := range utterance.FindAllStringSubmatch(timeline(t, report(t, s).Log), -1) {
			line := m[1] + strings.TrimSpace(m[2])
			if seen[line] {
				t.Fatalf("an utterance stands in the log twice: %s", line)
			}
			seen[line] = true
		}
	}
}

// Whoever holds a session's ID can play it, so both texts name the session by
// its hash, also where the player pasted the game's address.
func TestNeitherTextHoldsTheSessionsID(t *testing.T) {
	const id, hash = "3f9a1c2e-5b7d-4e8f-9a0b-1c2d3e4f5a6b", "8e6ba48f-8a0c-8a7d-8b6b-8985098c2471"
	if got := engine.PublicSessionID(id); got != hash {
		t.Fatalf("PublicSessionID = %s, want %s", got, hash)
	}
	s := launchStored(t, &engine.MemoryPersist{}, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: id})
	defer s.Close()
	waitForTurn(t, s, "[story turn 2]")
	if err := s.Say("I am at https://example.org/play/" + id + " or " + strings.ToUpper(id)); err != nil {
		t.Fatal(err)
	}
	waitForTurn(t, s, "[story turn 4]")
	r := report(t, s)
	for name, text := range map[string]string{"transcript": r.Transcript, "log": r.Log} {
		if strings.Contains(strings.ToLower(text), id) {
			t.Errorf("the %s holds the session's ID", name)
		}
		if !strings.Contains(text, "Session: "+hash) || !strings.Contains(text, "play/"+hash) {
			t.Errorf("the %s does not name the session by its hash throughout", name)
		}
	}
}
