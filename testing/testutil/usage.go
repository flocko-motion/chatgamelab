package testutil

import (
	"fmt"

	"cgl/apiclient"
)

// --- What play and editing cost (#502) ---

// UsageQuery is what a usage query asks for; an empty field asks for
// nothing. Days are YYYY-MM-DD.
type UsageQuery struct {
	From, To                           string
	Purpose                            string
	ApiKeyID, ApiKeyShareID            string
	InstitutionID, PayingInstitutionID string
	// OutsideInstitutionID is an organisation the usage was played outside of.
	OutsideInstitutionID            string
	WorkshopID, GameID, GameShareID string
	GroupBy                         []string
}

// Usage sums the usage the caller may see, as the query narrows and groups
// it.
func (c caller) Usage(q UsageQuery) (Usage, error) {
	params := &apiclient.GetApiUsageParams{
		From: someText(q.From), To: someText(q.To),
		ApiKeyId: someText(q.ApiKeyID), ApiKeyShareId: someText(q.ApiKeyShareID),
		InstitutionId: someText(q.InstitutionID), PayingInstitutionId: someText(q.PayingInstitutionID),
		OutsideInstitutionId: someText(q.OutsideInstitutionID),
		WorkshopId:           someText(q.WorkshopID), GameId: someText(q.GameID), GameShareId: someText(q.GameShareID),
	}
	if q.Purpose != "" {
		params.Purpose = some(apiclient.UsagePurpose(q.Purpose))
	}
	if len(q.GroupBy) > 0 {
		groups := make([]apiclient.UsageGroup, len(q.GroupBy))
		for i, g := range q.GroupBy {
			groups[i] = apiclient.UsageGroup(g)
		}
		params.GroupBy = &groups
	}
	return decode[Usage](c.api.GetApiUsageWithResponse(ctx(), params))
}

// UsageRow is one row of a usage query.
type UsageRow = apiclient.UsageSum

// UsageTotal is every row of a usage answer summed into one: the cost, the
// tokens, the sessions and the turns.
func UsageTotal(u Usage) UsageRow {
	var total UsageRow
	for _, r := range u.Rows {
		total.CostUsd += r.CostUsd
		total.InputTokens += r.InputTokens
		total.CachedInputTokens += r.CachedInputTokens
		total.OutputTokens += r.OutputTokens
		total.Images += r.Images
		total.Sessions += r.Sessions
		total.Turns += r.Turns
	}
	return total
}

// Sums are usage rows without the names of what their ids stand for: the
// ids and the sums, which stay when what they name is deleted.
func Sums(rows []UsageRow) []UsageRow {
	sums := make([]UsageRow, len(rows))
	for i, r := range rows {
		r.Institution, r.PayingInstitution, r.Workshop, r.Game, r.ApiKey = nil, nil, nil, nil, nil
		sums[i] = r
	}
	return sums
}

// Ref is an optional id of a usage row as text, empty when the row has none.
func Ref[T fmt.Stringer](id *T) string {
	if id == nil {
		return ""
	}
	return (*id).String()
}

// Text is an optional value of a usage row as text, empty when the row has
// none.
func Text[T ~string](v *T) string {
	if v == nil {
		return ""
	}
	return string(*v)
}

// Tokens are the text tokens a session's own report counts, in and out, over
// all its models: what the session says it has spent.
func Tokens(s Snapshot) (in, out int) {
	for _, m := range s.Usage.ByModel {
		if m.InputTokens != nil {
			in += *m.InputTokens
		}
		if m.OutputTokens != nil {
			out += *m.OutputTokens
		}
	}
	return in, out
}

// UsageOfShare is what a key share paid, as the caller may see it;
// ErrNothingListed when they see none of it.
func (c caller) UsageOfShare(shareID string) (Usage, error) {
	usage, err := c.Usage(UsageQuery{ApiKeyShareID: shareID})
	if err == nil && len(usage.Rows) == 0 {
		return usage, ErrNothingListed
	}
	return usage, err
}

// UsageOfOrganisation is what was played in an organisation, as the caller
// may see it; ErrNothingListed when they see none of it.
func (c caller) UsageOfOrganisation(institutionID string) (Usage, error) {
	usage, err := c.Usage(UsageQuery{InstitutionID: institutionID})
	if err == nil && len(usage.Rows) == 0 {
		return usage, ErrNothingListed
	}
	return usage, err
}
