package genre

import (
	"context"
	"strings"
	"testing"
	"time"

	"engine/internal/adapters"
)

// A line the player types in a live conversation reaches the character as
// typed input, which it answers aloud; the page shows it as the player's
// line, and it joins the transcript a resumed conversation carries on from.
func TestNPCLiveTypedLineReachesTheConversation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	if w.Say == nil {
		t.Fatal("npc-live takes no typed line")
	}
	said := streamOf(w, "said")
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	first := nextConversation(t, live)

	w.Say("let me through")
	awaitCall(t, first, "typed: let me through")
	for _, want := range []string{"let me through", ""} {
		if got := next(t, said); got != want {
			t.Errorf("said %q, want %q: the typed line, closed", got, want)
		}
	}

	first.hangUp("remote_hangup")
	nextInvitation(t, invites)
	connect(t, ctx, w)
	second := nextConversation(t, live)
	var kept bool
	for _, u := range second.cfg.History {
		kept = kept || (u.Speaker == adapters.SpeakerPlayer && strings.Contains(u.Text, "let me through"))
	}
	if !kept {
		t.Errorf("the typed line is not in the transcript a resume carries on from: %+v", second.cfg.History)
	}
}

// The player's spoken words reach the page on said as they are transcribed,
// the line closing once the character answers or the player types: the
// player sees what was understood, and a typed line stands on its own.
func TestNPCLiveShowsWhatThePlayerSaid(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	said := streamOf(w, "said")
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	c := nextConversation(t, live)

	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: "Can I"}
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: " pass?"}
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerCharacter, Text: "No."}

	for _, want := range []string{"Can I", " pass?", ""} {
		if got := next(t, said); got != want {
			t.Errorf("said %q, want %q", got, want)
		}
	}

	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: "Please"}
	if got := next(t, said); got != "Please" {
		t.Fatalf("said %q, want the spoken word", got)
	}
	w.Say("I have a pass")
	for _, want := range []string{"", "I have a pass", ""} {
		if got := next(t, said); got != want {
			t.Errorf("said %q, want %q: the spoken line closed, then the typed one", got, want)
		}
	}
}

// A line typed while the character speaks cuts in; one typed into a silence
// has nothing to cut into.
func TestNPCLiveTypedLineCutsIn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	said := streamOf(w, "said")
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	c := nextConversation(t, live)

	w.Say("hello")
	awaitCall(t, c, "typed: hello")
	next(t, said)
	next(t, said)

	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: "Well"}
	next(t, said)
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerCharacter, Text: "As I was"}
	// The player's line closes just before the character counts as speaking.
	next(t, said)
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: "wait"}
	next(t, said)
	w.Say("stop")
	awaitCall(t, c, "typed: stop (cutting in)")
}

// awaitCall waits until the conversation is told call, past whatever else it was told.
func awaitCall(t *testing.T, c *scriptedConn, call string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case got := <-c.calls:
			if got == call {
				return
			}
		case <-deadline:
			t.Fatalf("the conversation was never told %q", call)
		}
	}
}

func next(t *testing.T, stream <-chan string) string {
	t.Helper()
	select {
	case got := <-stream:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("nothing arrived")
	}
	return ""
}
