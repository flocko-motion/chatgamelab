// package: testutil / the words for key budgets
// type:    logic
// job:     a key's monthly budget: setting it, and reading it off the key's card (#506)
// limits:  budget words only; what a key spends comes from play (sessions.go)
package testutil

import (
	"encoding/json"
	"fmt"
	"strings"

	"cgl/apiclient"
)

// KeyBudget is a key's budget as its owner's card shows it.
type KeyBudget = apiclient.KeyBudgetView

// The budget notification types.
const (
	KeyEconomical = apiclient.NotificationTypeKeyEconomical
	KeySpent      = apiclient.NotificationTypeKeySpent
)

// Euros is an amount in whole euros, for a budget.
func Euros(n int) *int { return &n }

// SetApiKeyBudget gives the key behind shareID its two monthly amounts in
// whole euros; nil is not set.
func (c caller) SetApiKeyBudget(shareID string, economy, stop *int) (KeyBudget, error) {
	return decode[KeyBudget](c.api.PutApiApikeysIdBudgetWithResponse(ctx(), shareID, apiclient.SetApiKeyBudgetReq{
		EconomyEur: economy, StopEur: stop,
	}))
}

// ApiKeyBudget is the budget of the caller's key with id keyID, as their
// list of keys shows it.
func (c caller) ApiKeyBudget(keyID string) (KeyBudget, error) {
	keys, err := decodeItems[apiclient.OwnApiKeyView](c.api.GetApiApikeysWithResponse(ctx(), nil))
	if err != nil {
		return KeyBudget{}, err
	}
	for _, k := range keys {
		if k.Key.Id.String() == keyID {
			return k.Budget, nil
		}
	}
	return KeyBudget{}, &Refusal{Status: 404, Code: CodeNotFound, Message: "no such key of the caller's"}
}

// UpdateWorkshopLimits sets a workshop's limits: the tiers it allows (nil
// leaves them; empty allows every tier), and whether it allows images and
// audio (nil leaves each).
func (c caller) UpdateWorkshopLimits(workshopID string, tiers *[]string, images, audio *bool) (Workshop, error) {
	return decode[Workshop](c.api.PatchApiWorkshopsIdWithResponse(ctx(), workshopID, apiclient.UpdateWorkshopReq{
		AllowedTiers: tiers, AllowsImages: images, AllowsAudio: audio,
	}))
}

// FeaturesReduced is the code by which a player is told that features went
// away during a game.
const FeaturesReduced = "features_reduced"

// HasErrorCode says whether a session's history holds an error event of code.
func HasErrorCode(history []SessionEvent, code string) bool {
	for _, ev := range history {
		var report struct {
			Code string `json:"code"`
		}
		if ev.Stream == "error" && json.Unmarshal([]byte(ev.Value), &report) == nil && report.Code == code {
			return true
		}
	}
	return false
}

// MailsAbout are the mails sent to address whose subject names what, such as
// a key's name, in whatever language the mail is in.
func (s *BaseSuite) MailsAbout(address, what string) []Mail {
	var out []Mail
	for _, m := range s.MailsSent() {
		if m.To == address && strings.Contains(m.Subject, what) {
			out = append(out, m)
		}
	}
	return out
}

// KeyPaid makes the key behind share look as if it paid usd dollars more
// today, past the core: a turn on the mock costs a fraction of a cent, and a
// budget's amounts are whole euros. The cost is booked as editing, a row of
// its own that no turn overwrites.
func (s *BaseSuite) KeyPaid(share ApiKeyShare, usd int) {
	s.T().Helper()
	s.DatabaseAccepts(fmt.Sprintf(`INSERT INTO usage
		(day, purpose, api_key_id, api_key_share_id, platform, model, model_class, cost_usd, priced)
		VALUES (current_date, 'edit', '%s', '%s', 'mock', 'mock-paid', 'text', %d, true)`,
		share.ApiKeyId, share.Id, usd))
}
