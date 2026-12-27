package access

import (
	"testing"

	"cgl/core/internal/rules"
)

// Everyone signed in changes their own text preference, a share link's guest
// theirs by the session's id, and nobody anyone else's.
func TestATextPreferenceIsItsPlayersAlone(t *testing.T) {
	contexts := []rules.Context{rules.Always, rules.InWorkshop, rules.OutsideWorkshop}
	for _, role := range []rules.Role{rules.Admin, rules.Head, rules.Staff, rules.Individual, rules.Guest} {
		got := Relations([]rules.Role{role, rules.SignedIn, rules.Everyone}, contexts, rules.Edit, rules.TextPreference)
		if len(got) != 2 || !got[rules.Own] || !got[rules.ViaGuestSessionID] {
			t.Errorf("%s edits the text preference %v, want own and via guest session id", role, got)
		}
	}
	got := Relations([]rules.Role{rules.Guest, rules.Everyone}, contexts, rules.Edit, rules.TextPreference)
	if len(got) != 1 || !got[rules.ViaGuestSessionID] {
		t.Errorf("nobody signed in edits the text preference %v, want via guest session id only", got)
	}
}
