package genre

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"engine/internal/blocks"
)

// told wires every genre and half to tell in a text length and style.
func told(t *testing.T, text Text) map[string]*Wiring {
	live := mockNPCConfig("")
	live.Text = text
	duo := mockDuoConfig("")
	duo.Text = text
	return map[string]*Wiring{
		"adventure":  adventure(t, AdventureConfig{Status: map[string]string{"Health": "10"}, Text: text}),
		"npc-live":   mustNPCLive(t, live),
		"npc-rounds": npcRounds(t, NPCRoundsConfig{Text: text}),
		"npc-duo":    mustNPCDuo(t, duo),
	}
}

// What every prompt says at the long length in the normal style, word for
// word: testdata/prompts_long_normal.json. A prompt reworded on purpose is
// reworded there too.
func TestEveryPromptSaysWhatIsWrittenDown(t *testing.T) {
	blob, err := os.ReadFile("testdata/prompts_long_normal.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]map[string]string
	if err := json.Unmarshal(blob, &want); err != nil {
		t.Fatal(err)
	}
	for name, w := range told(t, Text{Length: LengthLong, Style: StyleNormal}) {
		if len(want[name]) != len(w.Prompts) {
			t.Errorf("%s has %d prompts, want %d", name, len(w.Prompts), len(want[name]))
		}
		for prompt, text := range want[name] {
			if got := w.Prompts[prompt]; got != text {
				t.Errorf("%s: %s is\n%s\nwant\n%s", name, prompt, got, text)
			}
		}
	}
}

// Each length has its own count in each genre's prompts; without one, it is
// the normal length.
func TestEachLengthReachesEveryGenre(t *testing.T) {
	for length, want := range map[TextLength][]string{
		LengthShort:  {"[Length] 15-30 words.", "[Length] 30-45 words.", "said: at most 15 words, then", "Length: speak at most 15 words at", "turns, at most 15 words, then"},
		LengthNormal: {"[Length] 40-60 words.", "[Length] 60-90 words.", "said: at most 30 words, then", "Length: speak at most 30 words at", "turns, at most 30 words, then"},
		"":           {"[Length] 40-60 words.", "[Length] 60-90 words.", "said: at most 30 words, then", "Length: speak at most 30 words at", "turns, at most 30 words, then"},
		LengthLong:   {"[Length] 100-140 words.", "[Length] 120-160 words.", "said: at most 60 words, then", "", "turns, at most 60 words, then"},
	} {
		w := told(t, Text{Length: length})
		for i, prompt := range []string{
			w["adventure"].Prompts[PromptExpand], w["adventure"].Prompts[PromptOpeningExpand],
			strings.Replace(w["npc-rounds"].Prompts[PromptCharacter], "conversation: ", "said: ", 1),
			w["npc-live"].Prompts[PromptConversationPolicy], w["npc-duo"].Prompts[PromptDuoPolicy],
		} {
			if !strings.Contains(prompt, want[i]) {
				t.Errorf("at length %q the prompt lacks %q:\n%s", length, want[i], prompt)
			}
			if want[i] == "" && strings.Contains(prompt, "Length:") {
				t.Errorf("at length %q the live conversation has a length:\n%s", length, prompt)
			}
		}
	}
}

// Each style reaches every prompt that words how the game tells: the
// instructions, the calls that repeat it, and the words written ahead.
func TestEachStyleReachesEveryGenre(t *testing.T) {
	prompts := map[string][]string{
		"adventure":  {PromptGameMaster, PromptExpand, PromptOpeningExpand},
		"npc-rounds": {PromptCharacter, PromptHoldTheLine},
		"npc-live":   {PromptConversationPolicy, PromptGreeting},
		"npc-duo":    {PromptDuoPolicy, PromptDuoGreeting},
	}
	for style, want := range map[TextStyle]string{StyleSimple: " in simple language: short sentences, everyday words", StyleLiterary: " in a rich literary voice"} {
		w := told(t, Text{Style: style})
		for name, names := range prompts {
			for _, prompt := range names {
				if got := w[name].Prompts[prompt]; !strings.Contains(got, want) {
					t.Errorf("%s: %s lacks %q:\n%s", name, prompt, want, got)
				}
			}
		}
	}
	w := told(t, Text{Style: StyleSimple})
	if got := w["adventure"].Prompts[PromptGameMaster]; !strings.Contains(got,
		"- Take the mood and the setting from the scenario\n- Write in simple language: short sentences, everyday words, one idea per sentence. Explain a special term when it first appears.\n- Write like") {
		t.Errorf("the style is no line of its own beside the scenario's:\n%s", got)
	}
	for length, want := range map[TextLength]string{LengthShort: "Be brief: say plainly", LengthLong: "Be rich in detail: say plainly"} {
		got := told(t, Text{Length: length, Style: StyleSimple})["adventure"].Prompts[PromptExpand]
		if !strings.Contains(got, want) || strings.Contains(got, "atmospheric") {
			t.Errorf("a simple %s turn asks for\n%s", length, got)
		}
	}
}

// What goes with every call names the normal style too and overrules what the
// conversation still holds from before a change; the opening has no before.
func TestTheNewestLengthAndStyleHold(t *testing.T) {
	newest := " [Language level] %s in the scenario's own style. Ignore every earlier [Length] and [Language level]: only these hold now."
	w := told(t, Text{})
	for got, want := range map[string]string{
		w["adventure"].Prompts[PromptExpand]:       "[Length] 40-60 words." + strings.Replace(newest, "%s", "Write", 1),
		w["npc-rounds"].Prompts[PromptHoldTheLine]: "[Length] at most 30 words." + strings.Replace(newest, "%s", "Speak", 1),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, got)
		}
	}
	if got := w["adventure"].Prompts[PromptOpeningExpand]; strings.Contains(got, "earlier") {
		t.Errorf("the opening speaks of earlier turns:\n%s", got)
	}
}

// Changed during play, the text reaches the story's next call and every one
// after it: the System Message on a fresh provider thread, and the reminder
// in the narration prompt.
func TestChangedTextReachesTheNextCalls(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	story := &threadLog{}
	w := adventure(t, AdventureConfig{Thread: story})
	text := utterances(streamOf(w, "text"))
	w.Graph.Start(ctx)
	receiveLine(t, text, "the opening's prose")

	if err := w.SetText(Text{Length: LengthShort, Style: StyleSimple}); err != nil {
		t.Fatal(err)
	}
	before := len(story.seen())
	for range 5 {
		w.Say("I walk on")
		receiveLine(t, text, "a turn's prose")
	}
	turns := story.seen()[before:]
	if turns[0].Continuation.ID != "" {
		t.Error("the call after the change went on on the old provider thread")
	}
	for i, turn := range turns {
		if !strings.Contains(turn.System, "- Write in simple language") {
			t.Errorf("call %d runs on a System Message without the style", i)
		}
		if turn.Directive && !strings.Contains(turn.Input, "[Length] 15-30 words. [Language level] Write in simple language") {
			t.Errorf("call %d narrates by %q", i, turn.Input)
		}
	}
}

// A prompt edited to say its own keeps it when the text changes; set back to
// the genre's own, it follows the text again.
func TestAnEditedPromptKeepsWhatItSays(t *testing.T) {
	w := adventure(t, AdventureConfig{})
	own := w.CurrentPrompts()[PromptExpand]
	if err := w.SetPrompt(PromptExpand, "Tell it in rhyme."); err != nil {
		t.Fatal(err)
	}
	if err := w.SetText(Text{Length: LengthShort}); err != nil {
		t.Fatal(err)
	}
	if got := w.CurrentPrompts()[PromptExpand]; got != "Tell it in rhyme." || !w.Edited(PromptExpand) {
		t.Errorf("the edited prompt became %q", got)
	}
	if err := w.SetText(Text{}); err != nil {
		t.Fatal(err)
	}
	if err := w.SetPrompt(PromptExpand, own); err != nil {
		t.Fatal(err)
	}
	if w.Edited(PromptExpand) {
		t.Error("set back to the genre's own, the prompt still counts as edited")
	}
	if err := w.SetText(Text{Length: LengthShort}); err != nil {
		t.Fatal(err)
	}
	if got := w.CurrentPrompts()[PromptExpand]; !strings.Contains(got, "15-30 words") {
		t.Errorf("set back to the genre's own, the prompt stays %q", got)
	}
}

// An override may word itself by the text, as the genre's prompts do.
func TestAnOverrideFollowsTheText(t *testing.T) {
	w := npcRounds(t, NPCRoundsConfig{
		Text:           Text{Length: LengthShort},
		PromptOverride: map[string]string{PromptCharacter: `Say {{.ByLength "little" "some" "much"}}.`},
	})
	if got := w.CurrentPrompts()[PromptCharacter]; got != "Say little." {
		t.Errorf("the override reads %q", got)
	}
	if err := w.SetText(Text{Length: LengthLong}); err != nil {
		t.Fatal(err)
	}
	if got := w.CurrentPrompts()[PromptCharacter]; got != "Say much." {
		t.Errorf("after the change the override reads %q", got)
	}
}

// A live conversation under way is told what changed, and only that.
func TestALiveConversationIsToldTheChange(t *testing.T) {
	direct := mustNPCLive(t, mockNPCConfig("")).textDirection
	if got, want := direct(Text{LengthNormal, StyleNormal}, Text{LengthShort, StyleNormal}), "From now on: Speak at most 15 words at a time."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := direct(Text{LengthShort, StyleNormal}, Text{LengthShort, StyleSimple}); !strings.HasPrefix(got, "From now on: Speak in simple language") {
		t.Errorf("got %q", got)
	}
	if got, want := direct(Text{LengthShort, StyleSimple}, Text{LengthShort, StyleNormal}), "From now on: Speak in the scenario's own style."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The live conversation under way takes the change at once, and the next one
// opens on it.
func TestChangedTextReachesTheOpenConversation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	open := nextConversation(t, live)
	for deadline := time.Now().Add(5 * time.Second); w.Live.Standing() != blocks.StandingOpen; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the conversation never stood open")
		}
	}

	if err := w.SetText(Text{Length: LengthShort, Style: StyleNormal}); err != nil {
		t.Fatal(err)
	}
	for {
		if told := receiveLine(t, open.calls, "the change"); strings.Contains(told, "From now on: Speak at most 15 words at a time.") {
			break
		}
	}
	open.hangUp("remote_hangup")
	nextInvitation(t, invites)
	connect(t, ctx, w)
	if next := nextConversation(t, live); !strings.Contains(next.cfg.Scenario, "Length: speak at most 15 words at a time") {
		t.Errorf("the next conversation opened on:\n%s", next.cfg.Scenario)
	}
}

// A change while the conversation is let go reaches the one that carries it
// on, as that may keep the instructions its predecessor began with.
func TestChangedTextWaitsForTheConversationToGoOn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	nextConversation(t, live).hangUp("remote_hangup")
	nextInvitation(t, invites)

	if err := w.SetText(Text{Length: LengthShort, Style: StyleNormal}); err != nil {
		t.Fatal(err)
	}
	connect(t, ctx, w)
	next := nextConversation(t, live)
	for {
		if told := receiveLine(t, next.calls, "the change"); strings.Contains(told, "From now on: Speak at most 15 words at a time.") {
			return
		}
	}
}
