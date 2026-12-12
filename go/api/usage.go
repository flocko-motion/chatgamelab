// package: api / schemaf endpoints
// type:    logic
// job:     the usage query: what play and editing cost, summed, narrowed and grouped as the caller asks
// limits:  checks the query's form only; the sums and who sees which are the core's (core/usage.go)
package api

import (
	"context"
	"slices"
	"strings"
	"time"

	"cgl/core"
	"engine"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// GetUsageEndpoint sums the usage of AI models: the estimated cost in US
// dollars, the amounts used, and the sessions and turns played. One query
// serves every view of usage: the filters narrow what is summed, groupBy
// splits the sum into rows.
//
// Usage has a purpose: play is the playing of a session, edit everything
// else a key pays for (a cover, a voice sample, a review of the form, the
// choice of a theme, the admin's model test). A session's usage counts on
// the day the session started, also when it is played over several days;
// edit usage counts on the day it was used. Usage of edit belongs to no
// session, game, workshop, share link or place of play.
//
// Every filter is optional, and they combine: from and to bound the days
// (YYYY-MM-DD, both included), the ids name one key, share, organisation,
// workshop, game or share link each, purpose one purpose. Usage has two
// organisations: institutionId is where the session was played (the
// workshop's organisation, else the player's own), payingInstitutionId the
// one the paying share of the key belongs to (for a sponsorship or a share
// link, the share it draws from). gameShareId is the share or embed link the
// session was played through.
//
// In place of an id, none asks for the usage that has no such value:
// institutionId=none is what was played outside every organisation,
// payingInstitutionId=none what a key paid that is shared with none,
// workshopId=none what was played outside workshops, gameShareId=none what
// was played without a link, gameId=none the usage of no game. Edit usage has
// none of these but the paying organisation, so with none it is summed too
// unless purpose=play leaves it out. A key and a share are on all usage and
// take an id only. outsideInstitutionId names an organisation and asks for
// what was played outside it: in another organisation or in none, edit usage
// included.
//
// groupBy names the groupings, repeated to combine them; the rows come
// ordered by their values, in the order the groupings are named. Without
// groupBy the answer is one row, the sum of everything. Where there is
// neither usage nor a session, there is no row. A filter or grouping
// the query does not know, a day that is none, a to before its from, and an
// id that is none are refused with 400.
//
// A key's owner gets the usage of their own keys, an admin all usage. Head
// and staff get the usage of their organisation: what was played in it,
// whichever key paid, and what the keys shared with it paid, wherever it was
// played. Usage the caller may not see is left out of the sums; a caller who
// may see none gets no rows.
//
// Beside the id of an organisation, a workshop, a game and a key a row is
// grouped by, the row names it: its name where the caller may see the entry,
// and whether it is deleted. A key is named to the admin, to its owner and
// to the organisation it is shared with; the site's key is marked as such. Usage
// played in the caller's organisation and paid by a key they may not see
// (a member's own key, a sponsor's) is summed in a row that has neither the
// key's id nor the share's, and a key named without a name.
type GetUsageEndpoint struct{}

func (GetUsageEndpoint) Method() string             { return "GET" }
func (GetUsageEndpoint) Path() string               { return "/api/usage" }
func (GetUsageEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetUsageEndpoint) Handle(ctx context.Context, req UsageReq) (UsageResp, error) {
	q, err := req.query()
	if err != nil {
		return UsageResp{}, err
	}
	sums, err := core.Usage(ctx, q)
	if err != nil {
		return UsageResp{}, err
	}
	rows := make([]UsageSum, len(sums))
	for i, s := range sums {
		rows[i] = usageSum(s)
	}
	return UsageResp{Rows: rows}, nil
}

// UsagePurpose is what usage was for.
type UsagePurpose string

const (
	// UsagePurposePlay is the playing of a session.
	UsagePurposePlay UsagePurpose = "play"
	// UsagePurposeEdit is everything else: a cover, a voice sample, a review
	// of the form, the choice of a theme, the admin's model test.
	UsagePurposeEdit UsagePurpose = "edit"
)

// UsageGroup is a grouping of the usage query. Each sets its value on the
// rows: month sets month; day sets day; model sets platform and model;
// modelClass, institution, payingInstitution, workshop, game, gameShare,
// apiKey and apiKeyShare set the field of their name (the ids as …Id).
type UsageGroup string

const (
	UsageGroupMonth             UsageGroup = "month"
	UsageGroupDay               UsageGroup = "day"
	UsageGroupModel             UsageGroup = "model"
	UsageGroupModelClass        UsageGroup = "modelClass"
	UsageGroupInstitution       UsageGroup = "institution"
	UsageGroupPayingInstitution UsageGroup = "payingInstitution"
	UsageGroupWorkshop          UsageGroup = "workshop"
	UsageGroupGame              UsageGroup = "game"
	UsageGroupGameShare         UsageGroup = "gameShare"
	UsageGroupApiKey            UsageGroup = "apiKey"
	UsageGroupApiKeyShare       UsageGroup = "apiKeyShare"
)

// usagePurposes are the purposes the query knows.
var usagePurposes = []UsagePurpose{UsagePurposePlay, UsagePurposeEdit}

// usageGroups are the groupings the query knows.
var usageGroups = []UsageGroup{
	UsageGroupMonth, UsageGroupDay, UsageGroupModel, UsageGroupModelClass,
	UsageGroupInstitution, UsageGroupPayingInstitution, UsageGroupWorkshop, UsageGroupGame,
	UsageGroupGameShare, UsageGroupApiKey, UsageGroupApiKeyShare,
}

// UsageReq narrows and groups the usage query; see GetUsageEndpoint.
type UsageReq struct {
	// From and To are the first and the last day summed, as YYYY-MM-DD.
	From *string `query:"from"`
	To   *string `query:"to"`
	// ApiKeyID is the paying key, ApiKeyShareID the share of it that paid.
	ApiKeyID      *string `query:"apiKeyId"`
	ApiKeyShareID *string `query:"apiKeyShareId"`
	// InstitutionID is the organisation the session was played in,
	// PayingInstitutionID the one the paying share belongs to. These and
	// the ids after them take none, for the usage without such a value.
	InstitutionID       *string `query:"institutionId"`
	PayingInstitutionID *string `query:"payingInstitutionId"`
	// OutsideInstitutionID is an organisation the usage was played
	// outside of: in another or in none. It takes an id only.
	OutsideInstitutionID *string `query:"outsideInstitutionId"`
	WorkshopID           *string `query:"workshopId"`
	GameID               *string `query:"gameId"`
	// GameShareID is the share or embed link the session was played through.
	GameShareID *string       `query:"gameShareId"`
	Purpose     *UsagePurpose `query:"purpose"`
	GroupBy     []UsageGroup  `query:"groupBy"`
}

// UsageNone, in place of an id, asks for the usage without such a value.
const UsageNone = "none"

// usageDayLayout is the form of a day in the usage query.
const usageDayLayout = "2006-01-02"

// query is the request as the core's usage query, refusing one whose form
// is wrong.
func (r UsageReq) query() (core.UsageQuery, error) {
	var q core.UsageQuery
	var err error
	if q.From, err = parseUsageDay(r.From, "from"); err != nil {
		return q, err
	}
	if q.To, err = parseUsageDay(r.To, "to"); err != nil {
		return q, err
	}
	if q.From != nil && q.To != nil && q.To.Before(*q.From) {
		return q, errBadRequest("to is before from")
	}
	if q.Key, err = optionalID(r.ApiKeyID, "apiKeyId is no id"); err != nil {
		return q, err
	}
	if q.Share, err = optionalID(r.ApiKeyShareID, "apiKeyShareId is no id"); err != nil {
		return q, err
	}
	if q.OutsideOrganisation, err = optionalID(r.OutsideInstitutionID, "outsideInstitutionId is no id"); err != nil {
		return q, err
	}
	for _, ref := range []struct {
		name string
		raw  *string
		into *core.UsageRef
	}{
		{"institutionId", r.InstitutionID, &q.Organisation}, {"payingInstitutionId", r.PayingInstitutionID, &q.PayingOrganisation},
		{"workshopId", r.WorkshopID, &q.Workshop}, {"gameId", r.GameID, &q.Game}, {"gameShareId", r.GameShareID, &q.Link},
	} {
		if opt(ref.raw) == UsageNone {
			ref.into.None = true
			continue
		}
		if ref.into.ID, err = optionalID(ref.raw, ref.name+" is no id and not "+UsageNone); err != nil {
			return q, err
		}
	}
	if r.Purpose != nil {
		if !slices.Contains(usagePurposes, *r.Purpose) {
			return q, errBadRequest("unknown purpose " + string(*r.Purpose) + "; known: " + known(usagePurposes))
		}
		q.Purpose = string(*r.Purpose)
	}
	for i, g := range r.GroupBy {
		if !slices.Contains(usageGroups, g) {
			return q, errBadRequest("unknown grouping " + string(g) + "; known: " + known(usageGroups))
		}
		if slices.Contains(r.GroupBy[:i], g) {
			return q, errBadRequest("grouping " + string(g) + " is named twice")
		}
		q.GroupBy = append(q.GroupBy, core.UsageGroup(g))
	}
	return q, nil
}

// known lists the values a query parameter takes, for a refusal.
func known[T ~string](values []T) string {
	names := make([]string, len(values))
	for i, v := range values {
		names[i] = string(v)
	}
	return strings.Join(names, ", ")
}

// parseUsageDay parses the day a query parameter names; nil for none.
func parseUsageDay(raw *string, name string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	day, err := time.Parse(usageDayLayout, *raw)
	if err != nil {
		return nil, errBadRequest(name + " is no day as YYYY-MM-DD")
	}
	return &day, nil
}

// usageSum is a row of the core's usage query as the API answers it.
func usageSum(s core.UsageSum) UsageSum {
	text := func(v string) *string {
		if v == "" {
			return nil
		}
		return &v
	}
	row := UsageSum{
		Month: text(s.Month), Day: text(s.Day), Platform: text(s.Platform), Model: text(s.Model),
		InstitutionID: s.Organisation, PayingInstitutionID: s.PayingOrganisation,
		WorkshopID: s.Workshop, GameID: s.Game, GameShareID: s.Link, ApiKeyID: s.Key, ApiKeyShareID: s.Share,
		CostUsd: s.CostUSD, Priced: s.Priced, PriceRead: text(s.PriceRead),
		InputTokens: s.InputTokens, CachedInputTokens: s.CachedInputTokens, OutputTokens: s.OutputTokens,
		AudioInputTokens: s.AudioInputTokens, CachedAudioInputTokens: s.CachedAudioInputTokens,
		AudioOutputTokens: s.AudioOutputTokens, AudioSeconds: s.AudioSeconds, Images: s.Images,
		Sessions: s.Sessions, Turns: s.Turns,
	}
	if s.RateRead != "" {
		row.CostEur, row.RateRead = &s.CostEUR, &s.RateRead
	}
	if s.ModelClass != "" {
		class := engine.ModelClass(s.ModelClass)
		row.ModelClass = &class
	}
	row.Institution, row.PayingInstitution = usageLabel(s.OrganisationLabel), usageLabel(s.PayingOrganisationLabel)
	row.Workshop, row.Game = usageLabel(s.WorkshopLabel), usageLabel(s.GameLabel)
	if k := s.KeyLabel; k != nil {
		row.ApiKey = &UsageKeyLabel{Name: text(k.Name), Deleted: k.Deleted, Site: k.Site}
	}
	return row
}

// usageLabel is the core's name of a row's id as the API answers it.
func usageLabel(l *core.UsageLabel) *UsageLabel {
	if l == nil {
		return nil
	}
	label := &UsageLabel{Deleted: l.Deleted}
	if l.Name != "" {
		label.Name = &l.Name
	}
	return label
}

// UsageResp is the usage query's answer: one row per combination of the
// groupings' values that has usage or a session.
type UsageResp struct {
	Rows []UsageSum `json:"rows"`
}

// UsageLabel names what an id of a usage row stands for.
type UsageLabel struct {
	// Name is the entry's name; absent where the caller may not see the
	// entry, and for a deleted one.
	Name *string `json:"name,omitempty"`
	// Deleted: the entry is deleted.
	Deleted bool `json:"deleted"`
}

// UsageKeyLabel names the key of a usage row.
type UsageKeyLabel struct {
	// Name is the key's name; absent where the caller may not see the key.
	Name *string `json:"name,omitempty"`
	// Deleted: the key is deleted.
	Deleted bool `json:"deleted"`
	// Site: the key pays the site's free use.
	Site bool `json:"site"`
}

// UsageSum is one row of the usage query: the values of the groupings asked
// for, and the sums of the usage with those values.
type UsageSum struct {
	// The groupings' values; each is set only when the query groups by it. A
	// row of usage without that value, as edit usage without a game, leaves
	// it out too.

	// Month is the month as YYYY-MM, Day the day as YYYY-MM-DD.
	Month *string `json:"month,omitempty"`
	Day   *string `json:"day,omitempty"`
	// Platform and Model are the AI platform and its model, set together.
	Platform   *string            `json:"platform,omitempty"`
	Model      *string            `json:"model,omitempty"`
	ModelClass *engine.ModelClass `json:"modelClass,omitempty"`
	// InstitutionID is the organisation the sessions were played in,
	// PayingInstitutionID the one the paying share belongs to.
	InstitutionID       *uuid.UUID `json:"institutionId,omitempty"`
	PayingInstitutionID *uuid.UUID `json:"payingInstitutionId,omitempty"`
	WorkshopID          *uuid.UUID `json:"workshopId,omitempty"`
	GameID              *uuid.UUID `json:"gameId,omitempty"`
	// GameShareID is the share or embed link the sessions were played through.
	GameShareID   *uuid.UUID `json:"gameShareId,omitempty"`
	ApiKeyID      *uuid.UUID `json:"apiKeyId,omitempty"`
	ApiKeyShareID *uuid.UUID `json:"apiKeyShareId,omitempty"`

	// What the ids stand for, each beside the id the row is grouped by:
	// Institution names institutionId, PayingInstitution
	// payingInstitutionId, Workshop workshopId, Game gameId, ApiKey apiKeyId.
	// ApiKey is set on every row of usage grouped by apiKey: without
	// apiKeyId it is a key the caller may not see.
	Institution       *UsageLabel    `json:"institution,omitempty"`
	PayingInstitution *UsageLabel    `json:"payingInstitution,omitempty"`
	Workshop          *UsageLabel    `json:"workshop,omitempty"`
	Game              *UsageLabel    `json:"game,omitempty"`
	ApiKey            *UsageKeyLabel `json:"apiKey,omitempty"`

	// CostUsd is the estimated cost in US dollars, from the prices in the
	// engine's model table.
	CostUsd float64 `json:"costUsd"`
	// Priced: every model in the sum had a price. When false, CostUsd is a
	// lower bound.
	Priced bool `json:"priced"`
	// PriceRead is the oldest date a price in the sum was read, as
	// YYYY-MM-DD; absent when no model in it had a price.
	PriceRead *string `json:"priceRead,omitempty"`
	// CostEur is the estimated cost in euro: each part of the sum converted
	// at the exchange rate of the month of its day. RateRead is the oldest
	// date a rate in the sum was read, as YYYY-MM-DD. Both are absent while
	// the site knows no rate.
	CostEur  *float64 `json:"costEur,omitempty"`
	RateRead *string  `json:"rateRead,omitempty"`

	// The amounts, in the engine's units: text tokens in, of those cached,
	// and out; a speaking or hearing model's audio tokens the same; audio
	// billed by its length, in seconds; pictures.
	InputTokens            int64   `json:"inputTokens"`
	CachedInputTokens      int64   `json:"cachedInputTokens"`
	OutputTokens           int64   `json:"outputTokens"`
	AudioInputTokens       int64   `json:"audioInputTokens"`
	CachedAudioInputTokens int64   `json:"cachedAudioInputTokens"`
	AudioOutputTokens      int64   `json:"audioOutputTokens"`
	AudioSeconds           float64 `json:"audioSeconds"`
	Images                 int64   `json:"images"`

	// Sessions is the number of sessions started that the row covers, with
	// or without usage, Turns the players' inputs in them. A session that
	// used several models, keys or shares counts in the row of each.
	Sessions int64 `json:"sessions"`
	Turns    int64 `json:"turns"`
}
