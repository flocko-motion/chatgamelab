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
	if got := next(t, said); got != "let me through" {
		t.Errorf("said %q, want the typed line", got)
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

// The player's spoken words reach the page as they are transcribed, on their
// own stream, and the line closes once the character answers: the player
// sees what was understood.
func TestNPCLiveShowsWhatThePlayerSaid(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	live := newScriptedLive()
	w := hangupWiring(t, live)
	heard := streamOf(w, "heard")
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	c := nextConversation(t, live)

	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: "Can I"}
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerPlayer, Text: " pass?"}
	c.events <- adapters.LiveEvent{Kind: adapters.EventText, Speaker: adapters.SpeakerCharacter, Text: "No."}

	for _, want := range []string{"Can I", " pass?", ""} {
		if got := next(t, heard); got != want {
			t.Errorf("heard %q, want %q", got, want)
		}
	}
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
