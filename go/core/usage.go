// package: core / usage
// type:    logic
// job:     the usage query: what keys paid and what was played, summed for the caller who may see it
// limits:  writing usage is the session store's and the payer's (internal/sessionstore, payer.go); prices and classes are the engine's
package core

import (
	"context"
	"database/sql"
	"slices"
	"sort"
	"strings"
	"time"

	"cgl/core/internal/store"
	"cgl/db"

	"engine/published"

	"github.com/google/uuid"
)

// Two tables stay when sessions, games, keys and accounts go. play holds one
// row per session started: when, which game, where it was played, through
// which link, how many turns; no account, no name, no text. usage holds what
// a key paid, by the share that paid: a session's total per model under the
// day it started (purpose play), and everything outside sessions summed per
// day and model (purpose edit). The usage query sums both.
//
// A key's owner sees what their keys paid: {Read, Usage, PaidByOwnKey}, also
// for a key they deleted. The admin sees all usage: {Read, Usage,
// Everywhere}. Head and staff see what their organisation costs: what was
// played in it, whichever key paid ({Read, Usage, OfOwnOrganisation}), and
// what the keys shared with it paid, wherever it was played ({Read, Usage,
// PaidByOwnOrganisation}). What a caller may not see is left out of every
// sum.
//
// Usage played in the caller's organisation may be paid by a key that is
// none of theirs to know: a member's own, a sponsor's. Its sums count, its
// key and share stay unnamed: such rows have no key and no share, and no
// wish finds them by either.

// Usage purposes.
const (
	UsagePlay = "play" // the playing of a session
	UsageEdit = "edit" // everything else a key pays for
)

// UsageGroup is a grouping of the usage query.
type UsageGroup string

const (
	UsageByMonth              UsageGroup = "month"
	UsageByDay                UsageGroup = "day"
	UsageByModel              UsageGroup = "model"
	UsageByModelClass         UsageGroup = "modelClass"
	UsageByOrganisation       UsageGroup = "institution"
	UsageByPayingOrganisation UsageGroup = "payingInstitution"
	UsageByWorkshop           UsageGroup = "workshop"
	UsageByGame               UsageGroup = "game"
	UsageByLink               UsageGroup = "gameShare"
	UsageByKey                UsageGroup = "apiKey"
	UsageByShare              UsageGroup = "apiKeyShare"
)

// UsageRef narrows usage to one value, or to the usage that has none.
type UsageRef struct {
	ID   *uuid.UUID
	None bool
}

// UsageQuery is what the usage query sums: every wish narrows it, GroupBy
// splits the sum into rows.
type UsageQuery struct {
	From, To           *time.Time // the first and the last day, both included
	Purpose            string     // UsagePlay or UsageEdit; empty: both
	Key, Share         *uuid.UUID // the paying key, the share that paid
	Organisation       UsageRef   // where the session was played
	PayingOrganisation UsageRef   // whose share paid
	// OutsideOrganisation: played outside this organisation, in another or
	// in none; usage of edit is played in none.
	OutsideOrganisation *uuid.UUID
	Workshop            UsageRef
	Game                UsageRef
	Link                UsageRef // the share or embed link played through
	GroupBy             []UsageGroup
}

// UsageSum is one row of the usage query: the values of the groupings asked
// for (empty where not asked for, or where the usage has none), and the sums.
type UsageSum struct {
	Month, Day         string // YYYY-MM, YYYY-MM-DD
	Platform, Model    string
	ModelClass         string
	Organisation       *uuid.UUID
	PayingOrganisation *uuid.UUID
	Workshop           *uuid.UUID
	Game               *uuid.UUID
	Link               *uuid.UUID
	Key, Share         *uuid.UUID

	// What the ids stand for, each set with the grouping of its id. KeyLabel
	// is set on every row of usage grouped by key: without Key, it is a key
	// the caller may not know.
	OrganisationLabel       *UsageLabel
	PayingOrganisationLabel *UsageLabel
	WorkshopLabel           *UsageLabel
	GameLabel               *UsageLabel
	KeyLabel                *UsageKeyLabel

	CostUSD   float64 // estimated; a lower bound unless Priced
	CostEUR   float64 // CostUSD in euros, each month's usage at that month's exchange rate
	RateRead  string  // the oldest day an exchange rate in the sum is of, YYYY-MM-DD; empty: nothing was converted
	Priced    bool    // every model in the sum had a price
	PriceRead string  // the oldest date a price in the sum was read, YYYY-MM-DD; empty: none had one

	InputTokens, CachedInputTokens, OutputTokens                int64
	AudioInputTokens, CachedAudioInputTokens, AudioOutputTokens int64
	AudioSeconds                                                float64
	Images                                                      int64

	Sessions, Turns int64
}

// UsageLabel names what an id of a usage row stands for: its name where the
// caller may read the entry (empty otherwise, and for a deleted one), and
// whether it is deleted.
type UsageLabel struct {
	Name    string
	Deleted bool
}

// UsageKeyLabel names the key of a usage row: its name to whoever sees all
// usage, to its owner and to the organisation it is shared with, whether it
// is deleted, and whether it is the site's key.
type UsageKeyLabel struct {
	Name    string
	Deleted bool
	Site    bool
}

// usageOtherKey stands, in the queries' answers, for a key or share the
// caller may not know; its platform, model and paying organisation are
// left out too.
const usageOtherKey = "other"

// Usage sums the usage the caller may see, as q narrows and groups it. The
// rows come ordered by their groupings' values, in the order q names them;
// without a grouping there is one row, and none where there is neither usage
// nor a session.
func Usage(ctx context.Context, q UsageQuery) ([]UsageSum, error) {
	gate := usageGates(ctx)
	if gate.none() {
		return []UsageSum{}, nil
	}
	by := func(g UsageGroup) bool { return slices.Contains(q.GroupBy, g) }
	p := db.V2UsageSumsParams{
		Everywhere: gate.everywhere, OwnKeys: gate.ownKeys, Caller: gate.caller,
		PlayedInOwn: gate.playedInOwn, PaidByOwn: gate.paidByOwn, OwnOrganisation: gate.ownOrganisation,
		OutsideInstitution: nullUUID(q.OutsideOrganisation),
		FromDay:            nullDay(q.From), ToDay: nullDay(q.To), Purpose: q.Purpose,
		ApiKey: nullUUID(q.Key), ApiKeyShare: nullUUID(q.Share),
		Institution: nullUUID(q.Organisation.ID), NoInstitution: q.Organisation.None,
		PayingInstitution: nullUUID(q.PayingOrganisation.ID), NoPayingInstitution: q.PayingOrganisation.None,
		Workshop: nullUUID(q.Workshop.ID), NoWorkshop: q.Workshop.None,
		Game: nullUUID(q.Game.ID), NoGame: q.Game.None,
		GameShare: nullUUID(q.Link.ID), NoGameShare: q.Link.None,
		ByDay: by(UsageByDay), ByModel: by(UsageByModel), ByModelClass: by(UsageByModelClass),
		ByInstitution: by(UsageByOrganisation), ByPayingInstitution: by(UsageByPayingOrganisation),
		ByWorkshop: by(UsageByWorkshop), ByGame: by(UsageByGame), ByGameShare: by(UsageByLink),
		ByApiKey: by(UsageByKey), ByApiKeyShare: by(UsageByShare),
	}
	sums, err := store.Queries().V2UsageSums(ctx, p)
	if err != nil {
		return nil, err
	}
	byMonth := by(UsageByMonth)
	rows := map[usageKey]*UsageSum{}
	row := func(k usageKey) *UsageSum {
		if !byMonth {
			k.month = ""
		}
		r, seen := rows[k]
		if !seen {
			r = k.sum()
			rows[k] = r
		}
		return r
	}
	for _, s := range sums {
		r := row(usageKey{s.Month, s.Day, s.Platform, s.Model, s.ModelClass, s.InstitutionID, s.PayingInstitutionID,
			s.WorkshopID, s.GameID, s.GameShareID, s.ApiKeyID, s.ApiKeyShareID})
		r.CostUSD += s.CostUsd
		// The queries answer per month, whatever the grouping: a month's
		// dollars turn into euros at that month's rate.
		rate := published.EuroRate(s.Month)
		r.CostEUR += rate.Euro(s.CostUsd)
		if rate.Day != "" && (r.RateRead == "" || rate.Day < r.RateRead) {
			r.RateRead = rate.Day
		}
		r.Priced = r.Priced && s.Priced
		if s.PriceRead != "" && (r.PriceRead == "" || s.PriceRead < r.PriceRead) {
			r.PriceRead = s.PriceRead
		}
		r.InputTokens += s.InputTokens
		r.CachedInputTokens += s.CachedInputTokens
		r.OutputTokens += s.OutputTokens
		r.AudioInputTokens += s.AudioInputTokens
		r.CachedAudioInputTokens += s.CachedAudioInputTokens
		r.AudioOutputTokens += s.AudioOutputTokens
		r.AudioSeconds += s.AudioSeconds
		r.Images += s.Images
	}
	// Sessions are play: usage of edit, and of no game, has none.
	if q.Purpose != UsageEdit && !q.Game.None {
		sessions, err := store.Queries().V2UsageSessions(ctx, db.V2UsageSessionsParams{
			Everywhere: p.Everywhere, OwnKeys: p.OwnKeys, Caller: p.Caller,
			PlayedInOwn: p.PlayedInOwn, PaidByOwn: p.PaidByOwn, OwnOrganisation: p.OwnOrganisation,
			OutsideInstitution: p.OutsideInstitution,
			FromDay:            p.FromDay, ToDay: p.ToDay, ApiKey: p.ApiKey, ApiKeyShare: p.ApiKeyShare,
			Institution: p.Institution, NoInstitution: p.NoInstitution,
			PayingInstitution: p.PayingInstitution, NoPayingInstitution: p.NoPayingInstitution,
			Workshop: p.Workshop, NoWorkshop: p.NoWorkshop, Game: p.Game,
			GameShare: p.GameShare, NoGameShare: p.NoGameShare,
			ByDay: p.ByDay, ByModel: p.ByModel, ByModelClass: p.ByModelClass,
			ByInstitution: p.ByInstitution, ByPayingInstitution: p.ByPayingInstitution,
			ByWorkshop: p.ByWorkshop, ByGame: p.ByGame, ByGameShare: p.ByGameShare,
			ByApiKey: p.ByApiKey, ByApiKeyShare: p.ByApiKeyShare,
		})
		if err != nil {
			return nil, err
		}
		for _, s := range sessions {
			r := row(usageKey{s.Month, s.Day, s.Platform, s.Model, s.ModelClass, s.InstitutionID, s.PayingInstitutionID,
				s.WorkshopID, s.GameID, s.GameShareID, s.ApiKeyID, s.ApiKeyShareID})
			r.Sessions += s.Sessions
			r.Turns += s.Turns
		}
	}

	out := make([]UsageSum, 0, len(rows))
	keys := make([]usageKey, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].less(keys[j], q.GroupBy) })
	for _, k := range keys {
		r := rows[k]
		if by(UsageByKey) && k.key == usageOtherKey {
			r.KeyLabel = &UsageKeyLabel{}
		}
		out = append(out, *r)
	}
	if err := labelUsage(ctx, out, by); err != nil {
		return nil, err
	}
	return out, nil
}

// labelUsage names what the rows' ids stand for, for the groupings asked
// for. An organisation, a workshop and a game are named to whoever may read
// their card, by the gates that open it ({Read, OrganisationCard}, {Read,
// WorkshopCard}, {Read, GameCard}); a key to whoever sees all usage ({Read,
// Usage, Everywhere}), to its owner ({List, ApiKey, Own}) and to the
// organisation it is shared with ({List, ApiKeyShare,
// SharedWithOwnOrganisation}).
func labelUsage(ctx context.Context, rows []UsageSum, by func(UsageGroup) bool) error {
	var organisations, workshops, games, keys []uuid.UUID
	collect := func(into *[]uuid.UUID, id *uuid.UUID) {
		if id != nil && !slices.Contains(*into, *id) {
			*into = append(*into, *id)
		}
	}
	for _, r := range rows {
		collect(&organisations, r.Organisation)
		collect(&organisations, r.PayingOrganisation)
		collect(&workshops, r.Workshop)
		collect(&games, r.Game)
		if by(UsageByKey) {
			collect(&keys, r.Key)
		}
	}
	if len(organisations)+len(workshops)+len(games)+len(keys) == 0 {
		return nil
	}

	live, err := store.Queries().V2UsageLive(ctx, db.V2UsageLiveParams{
		Organisations: organisations, Workshops: workshops, Games: games,
	})
	if err != nil {
		return err
	}
	labels := map[uuid.UUID]*UsageLabel{}
	for _, ids := range [][]uuid.UUID{organisations, workshops, games} {
		for _, id := range ids {
			labels[id] = &UsageLabel{Deleted: true}
		}
	}
	for _, id := range live {
		labels[id].Deleted = false
	}
	// Each kind is named by the read its card opens with: a name where the
	// caller may read the card, none otherwise.
	for _, kind := range []struct {
		ids  []uuid.UUID
		name func(uuid.UUID) (string, error)
	}{
		{organisations, func(id uuid.UUID) (string, error) {
			found, err := store.Queries().V2Organisations(ctx, readOrganisationGates(ctx, id))
			if err != nil || len(found) == 0 {
				return "", err
			}
			return found[0].Name, nil
		}},
		{workshops, func(id uuid.UUID) (string, error) {
			found, err := store.Queries().V2Workshops(ctx, readWorkshopGates(ctx, id))
			if err != nil || len(found) == 0 {
				return "", err
			}
			return found[0].Name, nil
		}},
		{games, func(id uuid.UUID) (string, error) {
			found, err := store.Queries().V2GameCards(ctx, readGameCardGates(ctx, id))
			if err != nil || len(found) == 0 {
				return "", err
			}
			return found[0].Name, nil
		}},
	} {
		for _, id := range kind.ids {
			if labels[id].Deleted {
				continue
			}
			if labels[id].Name, err = kind.name(id); err != nil {
				return err
			}
		}
	}

	keyLabels := map[uuid.UUID]*UsageKeyLabel{}
	if len(keys) > 0 {
		named, err := store.Queries().V2UsageKeys(ctx, db.V2UsageKeysParams{
			Ids: keys, Caller: account(ctx), OwnOrganisation: ownOrganisation(ctx),
			NameEverywhere: usageGates(ctx).everywhere,
			NameOwn:        keyGates(ctx).Own, NameOrganisation: keyShareGates(ctx).CardOrganisation,
		})
		if err != nil {
			return err
		}
		for _, k := range named {
			keyLabels[k.ID] = &UsageKeyLabel{Name: k.Name, Deleted: k.Deleted, Site: k.Site}
		}
	}

	label := func(id *uuid.UUID) *UsageLabel {
		if id == nil {
			return nil
		}
		return labels[*id]
	}
	for i := range rows {
		r := &rows[i]
		r.OrganisationLabel, r.PayingOrganisationLabel = label(r.Organisation), label(r.PayingOrganisation)
		r.WorkshopLabel, r.GameLabel = label(r.Workshop), label(r.Game)
		if r.Key != nil {
			r.KeyLabel = keyLabels[*r.Key]
		}
	}
	return nil
}

// usageKey is the values of a row's groupings, as the queries answer them:
// ” for a grouping not asked for or a value the usage lacks.
type usageKey struct {
	month, day, platform, model, modelClass                            string
	organisation, payingOrganisation, workshop, game, link, key, share string
}

// sum is the empty row of the key's values.
func (k usageKey) sum() *UsageSum {
	return &UsageSum{
		Month: k.month, Day: k.day, Platform: k.platform, Model: k.model, ModelClass: k.modelClass,
		Organisation: idOf(k.organisation), PayingOrganisation: idOf(k.payingOrganisation),
		Workshop: idOf(k.workshop), Game: idOf(k.game), Link: idOf(k.link),
		Key: idOf(k.key), Share: idOf(k.share),
		Priced: true,
	}
}

// value is the key's value for a grouping, as rows are ordered by it.
func (k usageKey) value(g UsageGroup) string {
	switch g {
	case UsageByMonth:
		return k.month
	case UsageByDay:
		return k.day
	case UsageByModel:
		return k.platform + "\x00" + k.model
	case UsageByModelClass:
		return k.modelClass
	case UsageByOrganisation:
		return k.organisation
	case UsageByPayingOrganisation:
		return k.payingOrganisation
	case UsageByWorkshop:
		return k.workshop
	case UsageByGame:
		return k.game
	case UsageByLink:
		return k.link
	case UsageByKey:
		return k.key
	case UsageByShare:
		return k.share
	}
	return ""
}

// less orders rows by their groupings' values, in the order asked for.
func (k usageKey) less(o usageKey, groups []UsageGroup) bool {
	for _, g := range groups {
		if c := strings.Compare(k.value(g), o.value(g)); c != 0 {
			return c < 0
		}
	}
	return false
}

func idOf(s string) *uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &id
}

func nullDay(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}
