// package: api / schemaf endpoints
// type:    logic
// job:     what lies in an area of the usage page: persons, workshops, games, organisations; and the persons by name
// limits:  checks the query's form only; who may read which area is the core's (core/activity.go)
package api

import (
	"context"

	"cgl/core"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// GetUsageCountsEndpoint counts what lies in an area of the usage page: the
// whole site (no id), an organisation (institutionId) or a workshop
// (workshopId). from and to bound the period (YYYY-MM-DD, both included)
// in which persons are active or new, workshops active and games new.
//
// The persons of the whole site are every account, of an organisation its
// head and staff, of a workshop its guests. A person is active on a day on
// which their account made at least one signed-in request; guests are never
// marked active. Activity counts from activitySince on. A person has a key of
// their own when a key they own worked at least once, whenever.
//
// Workshops are counted for the whole site and an organisation: all, and
// those in which a session was started in the period. The whole site also
// counts its organisations: all, suspended, and without a consent to the
// current declaration.
//
// The admin reads every area; head and staff read their organisation and
// its workshops. Anyone else gets no counts. A missing or wrong day, a to
// before its from, both ids at once, and an id that is none are refused with
// 400.
type GetUsageCountsEndpoint struct{}

func (GetUsageCountsEndpoint) Method() string             { return "GET" }
func (GetUsageCountsEndpoint) Path() string               { return "/api/usage/counts" }
func (GetUsageCountsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetUsageCountsEndpoint) Handle(ctx context.Context, req UsageAreaReq) (UsageCountsResp, error) {
	q, err := req.query()
	if err != nil {
		return UsageCountsResp{}, err
	}
	counts, err := core.UsageCounts(ctx, q)
	if err != nil || counts == nil {
		return UsageCountsResp{}, err
	}
	return UsageCountsResp{Counts: areaCounts(counts)}, nil
}

// GetUsagePeopleEndpoint lists the persons of an area of the usage page, as
// GetUsageCountsEndpoint counts them: each with name, role, the days active in
// the period, the last day active, and whether they have a key of their own
// that worked. The most active in the period come first, then by last active
// day and name; limit and offset page them (limit 0 or none: all), total is
// how many there are. Sessions and costs are never by person: playing stays
// anonymous.
//
// The admin reads every account; head and staff the members of their
// organisation and the guests of its workshops. Anyone else gets none.
type GetUsagePeopleEndpoint struct{}

func (GetUsagePeopleEndpoint) Method() string             { return "GET" }
func (GetUsagePeopleEndpoint) Path() string               { return "/api/usage/people" }
func (GetUsagePeopleEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetUsagePeopleEndpoint) Handle(ctx context.Context, req UsagePeopleReq) (UsagePeopleResp, error) {
	q, err := req.UsageAreaReq.query()
	if err != nil {
		return UsagePeopleResp{}, err
	}
	offset, limit := 0, 0
	if req.Offset != nil {
		offset = *req.Offset
	}
	if req.Limit != nil {
		limit = *req.Limit
	}
	if offset < 0 || limit < 0 {
		return UsagePeopleResp{}, errBadRequest("offset and limit are not below 0")
	}
	people, total, err := core.UsagePeople(ctx, q, offset, limit)
	if err != nil {
		return UsagePeopleResp{}, err
	}
	out := UsagePeopleResp{People: make([]UsagePerson, len(people)), Total: total}
	for i, p := range people {
		out.People[i] = UsagePerson{
			ID: p.ID, Name: p.Name, ActiveDays: p.ActiveDays, OwnKey: p.OwnKey,
		}
		if p.Role != "" {
			role := UsageRole(p.Role)
			out.People[i].Role = &role
		}
		if p.LastActive != "" {
			out.People[i].LastActive = &p.LastActive
		}
	}
	return out, nil
}

// UsageAreaReq names an area of the usage page and the period; see
// GetUsageCountsEndpoint.
type UsageAreaReq struct {
	// From and To are the period's first and last day, as YYYY-MM-DD.
	From *string `query:"from"`
	To   *string `query:"to"`
	// InstitutionID names an organisation, WorkshopID a workshop; neither is
	// the whole site.
	InstitutionID *string `query:"institutionId"`
	WorkshopID    *string `query:"workshopId"`
}

// UsagePeopleReq is an area's period and a page of its persons.
type UsagePeopleReq struct {
	UsageAreaReq
	Limit  *int `query:"limit"`
	Offset *int `query:"offset"`
}

// query is the request as the core's area query, refusing one whose form is
// wrong.
func (r UsageAreaReq) query() (core.AreaQuery, error) {
	var q core.AreaQuery
	from, err := parseUsageDay(r.From, "from")
	if err != nil {
		return q, err
	}
	to, err := parseUsageDay(r.To, "to")
	if err != nil {
		return q, err
	}
	if from == nil || to == nil {
		return q, errBadRequest("from and to are needed")
	}
	if to.Before(*from) {
		return q, errBadRequest("to is before from")
	}
	q.From, q.To = *from, *to
	if q.Area.Organisation, err = optionalID(r.InstitutionID, "institutionId is no id"); err != nil {
		return q, err
	}
	if q.Area.Workshop, err = optionalID(r.WorkshopID, "workshopId is no id"); err != nil {
		return q, err
	}
	if q.Area.Organisation != nil && q.Area.Workshop != nil {
		return q, errBadRequest("an area is an organisation or a workshop, not both")
	}
	return q, nil
}

// UsageRole is a person's role on the usage page.
type UsageRole string

const (
	UsageRoleAdmin      UsageRole = "admin"
	UsageRoleHead       UsageRole = "head"
	UsageRoleStaff      UsageRole = "staff"
	UsageRoleIndividual UsageRole = "individual"
	UsageRoleGuest      UsageRole = "guest"
)

// UsageCountsResp is what lies in the area; counts is absent for a caller
// who may not read it.
type UsageCountsResp struct {
	Counts *UsageCounts `json:"counts,omitempty"`
}

// UsageCounts counts what lies in an area.
type UsageCounts struct {
	// ActivitySince is the first day activity was counted, as YYYY-MM-DD;
	// absent while none was.
	ActivitySince *string             `json:"activitySince,omitempty"`
	Persons       UsagePersonCounts   `json:"persons"`
	Workshops     *UsageWorkshopCount `json:"workshops,omitempty"`
	Games         UsageGameCount      `json:"games"`
	// Organisations is set for the whole site only.
	Organisations *UsageOrganisationCount `json:"organisations,omitempty"`
}

// UsagePersonCounts counts the persons of an area.
type UsagePersonCounts struct {
	Total int64 `json:"total"`
	// ByRole counts them by role; one still registering has none and counts
	// under registering.
	ByRole []UsageRoleCount `json:"byRole"`
	// New were made in the period: the registrations.
	New int64 `json:"new"`
	// Active were active on at least one day of the period.
	Active int64 `json:"active"`
	// ByActiveDays counts the active by their days active in the period:
	// 1, 2 to 4, 5 to 10, more than 10, each band from its least.
	ByActiveDays []UsageActiveDaysCount `json:"byActiveDays"`
	// OwnKey have a key of their own that worked at least once.
	OwnKey int64 `json:"ownKey"`
}

// UsageRoleCount is how many persons of an area have a role; role absent:
// still registering.
type UsageRoleCount struct {
	Role  *UsageRole `json:"role,omitempty"`
	Count int64      `json:"count"`
}

// UsageActiveDaysCount is how many persons were active on at least least
// and at most most days of the period; most absent: no upper bound.
type UsageActiveDaysCount struct {
	Least int64  `json:"least"`
	Most  *int64 `json:"most,omitempty"`
	Count int64  `json:"count"`
}

// UsageWorkshopCount counts the workshops of an area, and those in which a
// session was started in the period.
type UsageWorkshopCount struct {
	Total  int64 `json:"total"`
	Active int64 `json:"active"`
}

// UsageGameCount counts the games of an area, and those made in the period.
type UsageGameCount struct {
	Total int64 `json:"total"`
	New   int64 `json:"new"`
}

// UsageOrganisationCount counts the site's organisations: all, those
// suspended, and those without a consent to the current declaration.
type UsageOrganisationCount struct {
	Total          int64 `json:"total"`
	Suspended      int64 `json:"suspended"`
	WithoutConsent int64 `json:"withoutConsent"`
}

// UsagePeopleResp is a page of an area's persons, and how many there are.
type UsagePeopleResp struct {
	People []UsagePerson `json:"people"`
	Total  int           `json:"total"`
}

// UsagePerson is a person of an area.
type UsagePerson struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	// Role is absent while the account is still registering.
	Role *UsageRole `json:"role,omitempty"`
	// ActiveDays is how many days of the period they were active.
	ActiveDays int64 `json:"activeDays"`
	// LastActive is the last day they were active, as YYYY-MM-DD; absent
	// when never since activity counts.
	LastActive *string `json:"lastActive,omitempty"`
	// OwnKey: a key they own worked at least once.
	OwnKey bool `json:"ownKey"`
}

// usageRoles is the order roles are counted in.
var usageRoles = []UsageRole{UsageRoleAdmin, UsageRoleHead, UsageRoleStaff, UsageRoleIndividual, UsageRoleGuest}

// areaCounts is the core's counts as the API answers them.
func areaCounts(c *core.AreaCounts) *UsageCounts {
	out := &UsageCounts{
		Persons: UsagePersonCounts{
			Total: c.Persons.Total, New: c.Persons.New, Active: c.Persons.Active, OwnKey: c.Persons.OwnKey,
			ByRole: []UsageRoleCount{}, ByActiveDays: make([]UsageActiveDaysCount, len(core.ActiveDayBands)),
		},
		Games: UsageGameCount{Total: c.Games.Total, New: c.Games.New},
	}
	if c.ActivitySince != "" {
		out.ActivitySince = &c.ActivitySince
	}
	for _, role := range usageRoles {
		if n := c.Persons.ByRole[string(role)]; n > 0 {
			r := role
			out.Persons.ByRole = append(out.Persons.ByRole, UsageRoleCount{Role: &r, Count: n})
		}
	}
	if n := c.Persons.ByRole[""]; n > 0 {
		out.Persons.ByRole = append(out.Persons.ByRole, UsageRoleCount{Count: n})
	}
	for i, least := range core.ActiveDayBands {
		band := UsageActiveDaysCount{Least: least, Count: c.Persons.ByActiveDays[i]}
		if i+1 < len(core.ActiveDayBands) {
			most := core.ActiveDayBands[i+1] - 1
			band.Most = &most
		}
		out.Persons.ByActiveDays[i] = band
	}
	if w := c.Workshops; w != nil {
		out.Workshops = &UsageWorkshopCount{Total: w.Total, Active: w.Active}
	}
	if o := c.Organisations; o != nil {
		out.Organisations = &UsageOrganisationCount{Total: o.Total, Suspended: o.Suspended, WithoutConsent: o.WithoutConsent}
	}
	return out
}
