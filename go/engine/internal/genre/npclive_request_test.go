package genre

import (
	"context"
	"errors"
	"testing"
	"time"

	"engine/internal/adapters"
)

// helper answers every call alike, or fails it.
type helper struct {
	reply string
	err   error
}

func (h helper) Query(context.Context, string, string) (string, adapters.Usage, error) {
	return h.reply, adapters.Usage{}, h.err
}

func requested(t *testing.T, tool adapters.Tool) *scriptedConn {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	live := newScriptedLive()
	w := npcLiveWith(t, live, tool)
	w.Live.AssistWait = 1500 * time.Millisecond
	invites := w.Live.Invitations()
	w.Graph.Start(ctx)
	nextInvitation(t, invites)
	connect(t, ctx, w)
	c := nextConversation(t, live)
	c.events <- adapters.LiveEvent{Kind: adapters.EventRequest, RequestID: "item_1"}
	return c
}

// The character asks for help, and the observer's answer reaches it by the
// request's id.
func TestNPCLiveTheObserverAnswersARequest(t *testing.T) {
	c := requested(t, helper{reply: "[KEEP] none\n[ANSWER] That makes nine hundred."})
	awaitCall(t, c, "assist item_1: That makes nine hundred.")
}

// An observer that fails leaves nobody hanging: the live block answers once
// its wait is over.
func TestNPCLiveARequestWithoutAnAnswerFallsBack(t *testing.T) {
	c := requested(t, helper{err: errors.New("down")})
	awaitCall(t, c, "assist item_1: I cannot find that out for certain just now, so I give my best answer from what I know, or say so, and carry on.")
}
