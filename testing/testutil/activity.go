package testutil

import (
	"time"

	"cgl/apiclient"
)

// --- What lies in an area of the usage page (#541) ---

// UsageArea names an area of the usage page and its period: the whole site
// without ids. Without From and To, the period is the current month.
type UsageArea struct {
	From, To      string
	InstitutionID string
	WorkshopID    string
}

// UsageCounts is what lies in an area.
type UsageCounts = apiclient.UsageCountsResp

// UsagePeople is a page of an area's persons.
type UsagePeople = apiclient.UsagePeopleResp

// period is the area's period, the current month where it names none.
func (a UsageArea) period() (from, to *string) {
	if a.From == "" && a.To == "" {
		now := time.Now().UTC()
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		a.From, a.To = first.Format("2006-01-02"), first.AddDate(0, 1, -1).Format("2006-01-02")
	}
	return someText(a.From), someText(a.To)
}

// UsageCounts counts what lies in the area, as far as the caller may read it.
func (c caller) UsageCounts(a UsageArea) (UsageCounts, error) {
	from, to := a.period()
	return decode[UsageCounts](c.api.GetApiUsageCountsWithResponse(ctx(), &apiclient.GetApiUsageCountsParams{
		From: from, To: to, InstitutionId: someText(a.InstitutionID), WorkshopId: someText(a.WorkshopID),
	}))
}

// UsagePeople lists the area's persons the caller may read; limit 0: all.
func (c caller) UsagePeople(a UsageArea, offset, limit int) (UsagePeople, error) {
	from, to := a.period()
	params := &apiclient.GetApiUsagePeopleParams{
		From: from, To: to, InstitutionId: someText(a.InstitutionID), WorkshopId: someText(a.WorkshopID),
	}
	if offset > 0 {
		params.Offset = &offset
	}
	if limit > 0 {
		params.Limit = &limit
	}
	return decode[UsagePeople](c.api.GetApiUsagePeopleWithResponse(ctx(), params))
}

// PersonNamed is the person of a page by name; nil when it holds none.
func PersonNamed(people UsagePeople, name string) *apiclient.UsagePerson {
	for i := range people.People {
		if people.People[i].Name == name {
			return &people.People[i]
		}
	}
	return nil
}

// RoleCount is how many persons of the counts have role; "" counts those
// still registering.
func RoleCount(counts UsageCounts, role string) int {
	if counts.Counts == nil {
		return 0
	}
	for _, r := range counts.Counts.Persons.ByRole {
		if (r.Role == nil && role == "") || (r.Role != nil && string(*r.Role) == role) {
			return r.Count
		}
	}
	return 0
}

// PeopleOf lists the persons of an area the caller may read; ErrNothingListed
// when they read none of it.
func (c caller) PeopleOf(a UsageArea) (UsagePeople, error) {
	people, err := c.UsagePeople(a, 0, 0)
	if err == nil && len(people.People) == 0 {
		return people, ErrNothingListed
	}
	return people, err
}

// CountsOf counts what lies in an area the caller may read; ErrNothingListed
// when they read none of it.
func (c caller) CountsOf(a UsageArea) (UsageCounts, error) {
	counts, err := c.UsageCounts(a)
	if err == nil && counts.Counts == nil {
		return counts, ErrNothingListed
	}
	return counts, err
}
