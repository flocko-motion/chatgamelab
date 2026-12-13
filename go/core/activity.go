// package: core / activity
// type:    logic
// job:     marks the days accounts are active, and counts what lies in an area of the usage page: persons, workshops, games, organisations
// limits:  what was paid and played is the usage query's (usage.go); playing stays anonymous, play holds no account
package core

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"sync"
	"time"

	"cgl/core/internal/rules"
	"cgl/core/internal/store"
	"cgl/db"
	"cgl/legal"
	"cgl/log"

	"github.com/google/uuid"
)

// An account is active on a day on which it made at least one signed-in
// request. account_activity holds one row per account and day, nothing
// else; it goes with the account. Resolve marks the day for every account
// that holds {Create, Activity, Own}: every role but a guest's. The day is
// the UTC day, as usage.day is. Activity counts from the day the table was
// made (system_settings.activity_since).
//
// The admin reads every account's activity: {Read, Activity, Everywhere}.
// Head and staff read their organisation's members' ({Read, Activity,
// MemberOfOwnOrganisation}) and the guests' of its workshops ({Read,
// Activity, GuestOfOwnOrganisation}). A key's owner reads none: who plays on
// a key is none of its owner's business.

// activeOn holds, per account, the last day this process marked it active:
// at most one write per account and day. A restart or a second instance
// starts empty and writes one insert more per account, which counts nothing
// twice.
var activeOn sync.Map // uuid.UUID → string (YYYY-MM-DD)

// markActive marks today as a day the caller in ctx was active, unless this
// process marked it already: {Create, Activity, Own}, which every role with
// an account of its own holds and a guest does not. A mark that cannot be
// stored is logged: the request goes on.
func markActive(ctx context.Context) {
	id := from(ctx).Account()
	if id == nil || !granted(ctx, rules.Create, rules.Activity, rules.Own) {
		return
	}
	today := time.Now().UTC().Format(usageDay)
	if last, ok := activeOn.Load(*id); ok && last.(string) == today {
		return
	}
	if err := store.Queries().V2MarkActive(ctx, *id); err != nil {
		log.Warn("failed to mark activity", "user_id", *id, "error", err)
		return
	}
	activeOn.Store(*id, today)
}

// usageDay is the form of a day in activity and usage.
const usageDay = "2006-01-02"

// UsageArea is an area of the usage page: the whole site (neither set), an
// organisation, or a workshop.
type UsageArea struct {
	Organisation *uuid.UUID
	Workshop     *uuid.UUID
}

// AreaQuery asks for what lies in an area, active or new from From to To,
// both days included.
type AreaQuery struct {
	Area     UsageArea
	From, To time.Time
}

// ActiveDayBands are the bands the active days of a person in a period fall
// into: 1, 2–4, 5–10, more than 10.
var ActiveDayBands = []int64{1, 2, 5, 11}

// AreaCounts is what lies in an area.
type AreaCounts struct {
	// ActivitySince is the first day activity was marked, YYYY-MM-DD; empty
	// while none was.
	ActivitySince string
	Persons       PersonCounts
	// Workshops is nil for a workshop's area: none lies in it.
	Workshops *WorkshopCounts
	Games     GameCounts
	// Organisations is set for the whole site only.
	Organisations *OrganisationCounts
}

// PersonCounts counts the persons of an area: the whole site's every
// account, an organisation's head and staff, a workshop's guests.
type PersonCounts struct {
	Total  int64
	ByRole map[string]int64 // by role; "" is an account still registering
	New    int64            // made in the period
	Active int64            // active on at least one day of the period
	// ByActiveDays counts the active persons by their active days in the
	// period, one count per band of ActiveDayBands.
	ByActiveDays []int64
	OwnKey       int64 // with a key of their own that worked once, whenever
}

// WorkshopCounts counts the workshops of an area, and those in which a
// session was started in the period.
type WorkshopCounts struct{ Total, Active int64 }

// GameCounts counts the games of an area, and those made in the period.
type GameCounts struct{ Total, New int64 }

// OrganisationCounts counts the site's organisations: all, the suspended
// ones, and those without a consent to the current declaration.
type OrganisationCounts struct{ Total, Suspended, WithoutConsent int64 }

// AreaPerson is a person of an area, as the usage page lists them.
type AreaPerson struct {
	ID         uuid.UUID
	Name       string
	Role       string    // "" while registering
	ActiveDays int64     // in the period
	LastActive string    // the last day active, YYYY-MM-DD; empty: never since activity counts
	OwnKey     bool      // a key of their own that worked once
	CreatedAt  time.Time // when the account was made
}

// mayReadArea says whether the caller reads the area: all of it for the
// admin; an organisation for its head and staff; a workshop for its
// organisation's head and staff.
func mayReadArea(ctx context.Context, a UsageArea) (bool, error) {
	if granted(ctx, rules.Read, rules.Activity, rules.Everywhere) {
		return true, nil
	}
	own := from(ctx).Organisation()
	switch {
	case own == nil:
		return false, nil
	case a.Workshop != nil:
		org, err := store.Queries().V2AreaWorkshopOrganisation(ctx, *a.Workshop)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return granted(ctx, rules.Read, rules.Activity, rules.GuestOfOwnOrganisation) && org == *own, nil
	case a.Organisation != nil:
		return granted(ctx, rules.Read, rules.Activity, rules.MemberOfOwnOrganisation) && *a.Organisation == *own, nil
	}
	return false, nil
}

// areaPersons are the persons of the area, for a caller who may read it;
// ok is false otherwise.
func areaPersons(ctx context.Context, q AreaQuery) (persons []db.V2AreaPersonsRow, ok bool, err error) {
	if ok, err = mayReadArea(ctx, q.Area); err != nil || !ok {
		return nil, false, err
	}
	persons, err = store.Queries().V2AreaPersons(ctx, db.V2AreaPersonsParams{
		Institution: nullUUID(q.Area.Organisation), Workshop: nullUUID(q.Area.Workshop),
		FromDay: q.From, ToDay: q.To,
	})
	return persons, err == nil, err
}

// UsageCounts counts what lies in the area: its persons, workshops and games,
// and for the whole site its organisations. A caller who may not read the
// area gets nil.
func UsageCounts(ctx context.Context, q AreaQuery) (*AreaCounts, error) {
	persons, ok, err := areaPersons(ctx, q)
	if err != nil || !ok {
		return nil, err
	}
	out := &AreaCounts{Persons: PersonCounts{ByRole: map[string]int64{}, ByActiveDays: make([]int64, len(ActiveDayBands))}}
	if out.ActivitySince, err = store.Queries().V2ActivitySince(ctx); err != nil {
		return nil, err
	}
	from, to := q.From, q.To.AddDate(0, 0, 1)
	for _, p := range persons {
		c := &out.Persons
		c.Total++
		c.ByRole[p.Role]++
		if !p.CreatedAt.Before(from) && p.CreatedAt.Before(to) {
			c.New++
		}
		if p.OwnKey {
			c.OwnKey++
		}
		if p.ActiveDays > 0 {
			c.Active++
			c.ByActiveDays[activeDayBand(p.ActiveDays)]++
		}
	}

	area := db.V2AreaGamesParams{
		Institution: nullUUID(q.Area.Organisation), Workshop: nullUUID(q.Area.Workshop),
		FromDay: q.From, ToDay: q.To,
	}
	games, err := store.Queries().V2AreaGames(ctx, area)
	if err != nil {
		return nil, err
	}
	out.Games = GameCounts{Total: games.Total, New: games.New}
	if q.Area.Workshop == nil {
		w, err := store.Queries().V2AreaWorkshops(ctx, db.V2AreaWorkshopsParams{
			Institution: area.Institution, FromDay: q.From, ToDay: q.To,
		})
		if err != nil {
			return nil, err
		}
		out.Workshops = &WorkshopCounts{Total: w.Total, Active: w.Active}
	}
	if q.Area.Workshop == nil && q.Area.Organisation == nil {
		o, err := store.Queries().V2AreaOrganisations(ctx, legal.CurrentDeclaration().Version)
		if err != nil {
			return nil, err
		}
		out.Organisations = &OrganisationCounts{Total: o.Total, Suspended: o.Suspended, WithoutConsent: o.WithoutConsent}
	}
	return out, nil
}

// activeDayBand is the band of ActiveDayBands that days falls into.
func activeDayBand(days int64) int {
	band := 0
	for i, least := range ActiveDayBands {
		if days >= least {
			band = i
		}
	}
	return band
}

// UsagePeople lists the persons of the area, the most active in the period
// first, then by their last active day and name; total is how many there are.
// limit 0 lists them all from offset on. A caller who may not read the area
// gets none.
func UsagePeople(ctx context.Context, q AreaQuery, offset, limit int) (people []AreaPerson, total int, err error) {
	persons, ok, err := areaPersons(ctx, q)
	if err != nil || !ok {
		return []AreaPerson{}, 0, err
	}
	people = make([]AreaPerson, len(persons))
	for i, p := range persons {
		people[i] = AreaPerson{
			ID: p.ID, Name: p.Name, Role: p.Role, ActiveDays: p.ActiveDays,
			LastActive: p.LastActive, OwnKey: p.OwnKey, CreatedAt: p.CreatedAt,
		}
	}
	sort.SliceStable(people, func(i, j int) bool {
		a, b := people[i], people[j]
		if a.ActiveDays != b.ActiveDays {
			return a.ActiveDays > b.ActiveDays
		}
		return a.LastActive > b.LastActive // the rows come by name
	})
	total = len(people)
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < total {
		end = offset + limit
	}
	return people[offset:end], total, nil
}
