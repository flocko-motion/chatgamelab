// package: api/wire / notification views
// type:    logic
// job:     the caller's notifications (the bell) on the wire
// limits:  converts the core's types; decides nothing (-> core/notification.go)
package wire

import (
	"time"

	"cgl/core"

	"github.com/google/uuid"
)

// NotificationView is one entry of the caller's bell: a fact that is true
// now and waits for their acknowledgement. The web app writes its text from
// type and count.
type NotificationView struct {
	Type core.NotificationType `json:"type"`
	// Subject is the one thing the entry is about, for a type about one
	// thing; acknowledging names it.
	Subject *uuid.UUID `json:"subject,omitempty"`
	// Count is how many facts the entry folds, at least 1.
	Count int `json:"count"`
	// At is the time of the newest fact it folds; acknowledging up to it
	// leaves later facts news.
	At time.Time `json:"at"`
	// OrganisationID is the organisation it is about, for a type about the
	// caller's organisation: where clicking it leads.
	OrganisationID *uuid.UUID `json:"organisationId,omitempty"`
	// Budget is what a key's budget entry tells its owner, for the types
	// keyEconomical and keySpent: where clicking it leads is the key's costs.
	Budget *BudgetNoticeView `json:"budget,omitempty"`
}

// BudgetNoticeView is a key's budget as its owner's notification shows it:
// the key, both amounts (whole euros, absent: not set), what it spent this
// month in euros, estimated, and the day the month starts afresh.
type BudgetNoticeView struct {
	ApiKeyID   uuid.UUID `json:"apiKeyId"`
	ApiKeyName string    `json:"apiKeyName"`
	EconomyEUR *int32    `json:"economyEur,omitempty"`
	StopEUR    *int32    `json:"stopEur,omitempty"`
	SpentEUR   float64   `json:"spentEur"`
	Renews     string    `json:"renews"` // YYYY-MM-DD
}

// NotificationViewsOf converts the caller's notifications.
func NotificationViewsOf(ns []core.Notification) []NotificationView {
	out := make([]NotificationView, len(ns))
	for i, n := range ns {
		out[i] = NotificationView{Type: n.Type, Subject: n.Subject, Count: n.Count, At: n.At, OrganisationID: n.OrganisationID}
		if b := n.Budget; b != nil {
			out[i].Budget = &BudgetNoticeView{
				ApiKeyID: b.KeyID, ApiKeyName: b.KeyName, EconomyEUR: b.EconomyEUR, StopEUR: b.StopEUR,
				SpentEUR: b.SpentEUR, Renews: b.Renews.Format(time.DateOnly),
			}
		}
	}
	return out
}
