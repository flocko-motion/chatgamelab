package core

import (
	"testing"

	"github.com/google/uuid"
)

// The engine writes the same hash into a session's transcript and log (#704),
// which pins the same pair: a response and its texts stay matched.
func TestPublicSessionID(t *testing.T) {
	session := uuid.MustParse("3f9a1c2e-5b7d-4e8f-9a0b-1c2d3e4f5a6b")
	if got, want := publicSessionID(session).String(), "8e6ba48f-8a0c-8a7d-8b6b-8985098c2471"; got != want {
		t.Errorf("publicSessionID(%s) = %s, want %s", session, got, want)
	}
}
