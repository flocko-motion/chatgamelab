package testutil

import "cgl/apiclient"

// --- What play and editing cost (#502) ---

// UsageQuery is what a usage query asks for; an empty field asks for
// nothing. Days are YYYY-MM-DD.
type UsageQuery struct {
	From, To                           string
	Purpose                            string
	ApiKeyID, ApiKeyShareID            string
	InstitutionID, PayingInstitutionID string
	WorkshopID, GameID, GameShareID    string
	GroupBy                            []string
}

// Usage sums the usage the caller may see, as the query narrows and groups
// it.
func (c caller) Usage(q UsageQuery) (Usage, error) {
	params := &apiclient.GetApiUsageParams{
		From: someText(q.From), To: someText(q.To),
		ApiKeyId: someText(q.ApiKeyID), ApiKeyShareId: someText(q.ApiKeyShareID),
		InstitutionId: someText(q.InstitutionID), PayingInstitutionId: someText(q.PayingInstitutionID),
		WorkshopId: someText(q.WorkshopID), GameId: someText(q.GameID), GameShareId: someText(q.GameShareID),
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
