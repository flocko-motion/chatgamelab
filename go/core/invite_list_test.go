package core

import (
	"slices"
	"strings"
	"testing"
	"time"

	"cgl/obj"
)

// TestInviteFiltersKeepWhatTheyName: pending keeps the invites still to act
// on, closed the accepted, declined, revoked and expired ones, and no filter
// keeps all.
func TestInviteFiltersKeepWhatTheyName(t *testing.T) {
	if got := (invites{}).Spec().Filters; !slices.Equal(got, []string{"pending", "closed"}) {
		t.Fatalf("the invite list offers %v, want [pending closed]", got)
	}
	var cards []*InviteCard
	for _, s := range []obj.InviteStatus{
		obj.InviteStatusPending, obj.InviteStatusAccepted, obj.InviteStatusDeclined,
		obj.InviteStatusRevoked, obj.InviteStatusExpired,
	} {
		cards = append(cards, &InviteCard{Invite: Invite{Status: string(s)}})
	}
	for _, c := range []struct {
		filter []string
		want   string
	}{
		{nil, "accepted,declined,expired,pending,revoked"},
		{[]string{"pending"}, "pending"},
		{[]string{"closed"}, "accepted,declined,expired,revoked"},
	} {
		got := pageItems(cards, ListQuery{Filter: c.filter, SortBy: "status", SortDir: "asc"}, inviteRules)
		var statuses []string
		for _, i := range got.Items {
			statuses = append(statuses, i.Status)
		}
		if s := strings.Join(statuses, ","); s != c.want {
			t.Errorf("filter %v: got %q, want %q", c.filter, s, c.want)
		}
	}
}

// TestALapsedLinkIsHandedOutAsExpired: a link still stored pending whose date
// passed or whose uses are taken shows as expired, and is closed; any other
// invite keeps its status.
func TestALapsedLinkIsHandedOutAsExpired(t *testing.T) {
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	one, email := int32(1), "someone@example.org"
	for _, c := range []struct {
		name   string
		invite Invite
		want   obj.InviteStatus
	}{
		{"link past its date", Invite{Status: "pending", ExpiresAt: &past}, obj.InviteStatusExpired},
		{"link with its uses taken", Invite{Status: "pending", MaxUses: &one, UsesCount: 1}, obj.InviteStatusExpired},
		{"link still open", Invite{Status: "pending", ExpiresAt: &future, MaxUses: &one}, obj.InviteStatusPending},
		{"revoked link past its date", Invite{Status: "revoked", ExpiresAt: &past}, obj.InviteStatusRevoked},
		{"addressed invite past its date", Invite{Status: "pending", ExpiresAt: &past, InvitedEmail: &email}, obj.InviteStatusPending},
	} {
		card := &InviteCard{Invite: c.invite}
		card.lapse()
		if card.Status != string(c.want) || card.lapsed != (c.want == obj.InviteStatusExpired) {
			t.Errorf("%s: got %s (lapsed %v), want %s", c.name, card.Status, card.lapsed, c.want)
		}
		closed := pageItems([]*InviteCard{card}, ListQuery{Filter: []string{"closed"}}, inviteRules).Total == 1
		if closed != (c.want != obj.InviteStatusPending) {
			t.Errorf("%s: closed is %v", c.name, closed)
		}
	}
}
