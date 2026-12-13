package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"cgl/core/internal/sessionstore"
	"cgl/core/internal/store"
	"cgl/db"
	"cgl/log"
	"cgl/obj"

	"engine"

	"github.com/google/uuid"
)

// Who pays for a session: the first of these that applies and whose key
// works (the engine checks it, session/session.go), at most maxPayers:
//
//  1. the key of the workshop the player is in;
//  2. the share sponsoring the game, for whoever plays it;
//  3. their organisation's free-use key, for its members, not its guests;
//  4. their own default key;
//  5. the site's free-use key.
//
// Every payer pays by a share of its key. The workshop's and the
// organisation's keys are their organisation's own shares (SetWorkshopKey,
// SetOrganisationFreeUseKey), so whoever may use them may play with them;
// the site's free use is a share of the admin's key for the site
// (SetFreeUseKey).
//
// What each payer pays for is narrowed by its limits (offer.go): the tier a
// share is given at (the organisation's free use, the site's, a share link's)
// caps it, the workshop the player is in narrows every payer, and the key's
// budget narrows or stops it. The tier a session prefers is the same for
// every payer, the most specific one set: the player's own tier, else the
// workshop's, else the site's default.

// maxPayers caps the candidates a session tries.
const maxPayers = 3

// Payer is a key that may pay for the caller's session.
type Payer struct {
	ShareID  uuid.UUID // the share it pays by
	KeyID    uuid.UUID
	KeyName  string
	Platform string
	Tier     string      // the tier preferred (high, medium or low), never empty: the most specific preference
	Source   string      // obj.ApiKeyType*
	Budget   BudgetState // where the key stands against its budget this month; "" counts as open

	limits []limit // the places that narrow what it pays for: its share, the workshop

	chosen bool // the core picked it: only then its key is read

	// the key's last recorded check (RecordCheck): nil never checked
	lastWorked  *bool
	lastProblem string
}

// lastChecked sets the key's last recorded check on the payer.
func (p Payer) lastChecked(worked sql.NullBool, problem sql.NullString) Payer {
	if worked.Valid {
		p.lastWorked = &worked.Bool
	}
	p.lastProblem = problem.String
	return p
}

// Secret is the payer's key, read fresh on every call so a rotated key
// applies at once. Only a payer the core picked has one: a Payer made
// elsewhere reads nothing.
func (p Payer) Secret(ctx context.Context) (string, error) {
	if !p.chosen {
		return "", forbidden("this key is not yours to use")
	}
	key, err := store.Queries().V2GetApiKeyByID(ctx, p.KeyID)
	if err != nil {
		return "", fmt.Errorf("the API key is gone: %w", err)
	}
	return key.Key, nil
}

// RecordCheck records whether the payer's key worked: on a refusal with its
// problem, so its owner sees why.
func (p Payer) RecordCheck(ctx context.Context, worked bool, problem string) {
	if !p.chosen {
		return
	}
	code := sql.NullString{String: problem, Valid: !worked && problem != ""}
	_ = store.Queries().V2UpdateApiKeyLastUsageSuccess(ctx, db.V2UpdateApiKeyLastUsageSuccessParams{
		ID: p.KeyID, LastUsageSuccess: sql.NullBool{Bool: worked, Valid: true}, LastErrorCode: code,
	})
}

// RecordUsage records what the payer's key spent outside a session: a cover, a voice sample, a review of the form, a theme pick, a
// model test. It adds to the share's sum for today and each model (usage.go).
// A report that cannot be stored is logged: the work it paid for is done.
func (p Payer) RecordUsage(ctx context.Context, report engine.UsageReport) {
	if !p.chosen {
		return
	}
	for _, r := range report.ByModel {
		if err := store.Queries().V2AddEditUsage(ctx, db.V2AddEditUsageParams{
			ShareID: p.ShareID, Platform: p.Platform, Model: r.Model, ModelClass: sessionstore.ClassOf(r),
			Priced: r.Priced, PriceRead: sessionstore.PriceRead(r.PriceRead),
			InputTokens: r.InputTokens, CachedInputTokens: r.CachedInputTokens, OutputTokens: r.OutputTokens,
			AudioInputTokens: r.AudioInputTokens, CachedAudioInputTokens: r.CachedAudioInputTokens,
			AudioOutputTokens: r.AudioOutputTokens, AudioSeconds: r.AudioSeconds, Images: r.Images,
			CostUsd: r.Cost,
		}); err != nil {
			log.Warn("failed to store usage", "share_id", p.ShareID, "model", r.Model, "error", err)
		}
	}
}

// PayerStep is one step of looking for payers, for telemetry.
type PayerStep struct {
	Source string
	Result string // "selected", "skipped", "filtered"
	Detail string
	Payer  *Payer
}

// Payers are the keys that may pay for the caller's session of game, in the
// order above; with platform, only its keys (resuming a session). The steps
// say why each source did or did not count.
func Payers(ctx context.Context, game uuid.UUID, platform string) ([]Payer, []PayerStep, error) {
	c, err := loadCascade(ctx)
	if err != nil {
		return nil, nil, err
	}
	return c.payers(ctx, game, platform)
}

// OwnPayers are the keys that may pay for something the caller does in the
// editor, outside any session and for no game in particular (a voice's
// preview, a review of the form): Payers without a game, so no sponsor pays.
func OwnPayers(ctx context.Context) ([]Payer, []PayerStep, error) {
	return Payers(ctx, uuid.Nil, "")
}

// source is one step of the cascade as loaded: a payer, or why there is none.
type source struct {
	name  string // obj.ApiKeyType*
	payer *Payer
	skip  string
}

// cascade is the caller's side of the payers, loaded once: every source but
// the game's sponsor, which payers adds for each game. A game list reads the
// cascade once for all its games.
type cascade struct {
	prefer   string   // the tier preferred, the most specific one set
	workshop []limit  // the limits of the workshop the caller is in
	before   []source // the workshop's key
	after    []source // the organisation's free use, the own key, the site's free use
}

// loadCascade loads the caller's sources of payers, as Payers orders them.
func loadCascade(ctx context.Context) (*cascade, error) {
	q := store.Queries()
	settings, err := q.V2GetSystemSettings(ctx)
	if err != nil {
		return nil, err
	}
	inWorkshop, freeUse, own := payerGrants(ctx)
	caller := from(ctx)
	current := caller.CurrentWorkshop()
	c := &cascade{}

	var ws *db.Workshop
	var workshopTier, ownTier sql.NullString
	if current != nil {
		if row, err := q.V2GetWorkshopByID(ctx, *current); err == nil {
			ws = &row
			workshopTier = row.AiQualityTier
			c.workshop = workshopLimits(row.AllowedTiers, row.AllowsImages, row.AllowsAudio)
		}
	}
	if me := caller.Account(); me != nil {
		user, err := q.V2GetUserByID(ctx, *me)
		if err != nil {
			return nil, err
		}
		ownTier = user.AiQualityTier
	}
	c.prefer = preferredTier(settings.DefaultAiQualityTier, workshopTier, ownTier)

	// 1. the workshop's key
	workshop := source{name: obj.ApiKeyTypeWorkshop, skip: "not in a workshop"}
	switch {
	case current == nil || !inWorkshop:
	case ws == nil:
		workshop.skip = "workshop gone"
	default:
		workshop = c.byShare(ctx, obj.ApiKeyTypeWorkshop, ws.DefaultApiKeyShareID)
	}
	c.before = []source{workshop}

	// 3. the organisation's free use
	orgFree := source{name: obj.ApiKeyTypeInstitutionFreeUse, skip: "no organisation's free use for this caller"}
	if org := caller.Organisation(); org != nil && freeUse {
		if inst, err := q.V2GetInstitutionByID(ctx, *org); err == nil {
			orgFree = c.byShare(ctx, obj.ApiKeyTypeInstitutionFreeUse, inst.FreeUseApiKeyShareID, shareLimits(inst.FreeUseAiQualityTier)...)
		} else {
			orgFree.skip = "organisation gone"
		}
	}

	// 4. the player's own default key
	ownKey := source{name: obj.ApiKeyTypePersonal, skip: "no own keys"}
	if me := caller.Account(); me != nil && own {
		shares, err := q.V2OwnDefaultKeyShare(ctx, *me)
		if err != nil {
			return nil, err
		}
		if len(shares) > 0 {
			ownKey = c.byShare(ctx, obj.ApiKeyTypePersonal, uuid.NullUUID{UUID: shares[0], Valid: true})
		} else {
			ownKey.skip = "no default key"
		}
	}

	// 5. the site's free use
	site := c.byShare(ctx, obj.ApiKeyTypeSystemFreeUse, settings.FreeUseApiKeyShareID, shareLimits(settings.FreeUseAiQualityTier)...)
	c.after = []source{orgFree, ownKey, site}
	return c, nil
}

// preferredTier is the tier preferred: the most specific one set of the
// site's default (medium without one), then each of specific, most general
// first, such as the workshop's tier and the person's own.
func preferredTier(siteDefault string, specific ...sql.NullString) string {
	tier := string(engine.TierMedium)
	if siteDefault != "" {
		tier = siteDefault
	}
	for _, t := range specific {
		if t.Valid && t.String != "" {
			tier = t.String
		}
	}
	return tier
}

// shareLimits are the limits of a share given at tier: every tier up to it;
// none without one.
func shareLimits(tier sql.NullString) []limit {
	if !tier.Valid || tier.String == "" {
		return nil
	}
	return []limit{{source: "share", tiers: tiersUpTo(engine.Tier(tier.String))}}
}

// workshopLimits are a workshop's limits: the tiers it allows (none set:
// every tier), and whether it allows images and audio.
func workshopLimits(tiers []string, images, audio bool) []limit {
	l := limit{source: "workshop", noImages: !images, noAudio: !audio}
	if tiers != nil {
		l.tiers = []engine.Tier{}
		for _, t := range tiers {
			l.tiers = append(l.tiers, engine.Tier(t).Normal())
		}
	}
	if l.tiers == nil && !l.noImages && !l.noAudio {
		return nil
	}
	return []limit{l}
}

// byShare is a source paying by a share, under the share's own limits.
func (c *cascade) byShare(ctx context.Context, name string, share uuid.NullUUID, limits ...limit) source {
	if !share.Valid {
		return source{name: name, skip: "none configured"}
	}
	s, err := store.Queries().V2PayerShare(ctx, share.UUID)
	if err != nil {
		return source{name: name, skip: "share gone"}
	}
	p := Payer{ShareID: s.ID, KeyID: s.KeyID, KeyName: s.Name, Platform: s.Platform,
		Budget: budgetStateOf(ctx, s.KeyID, budgetOf(s.BudgetEconomyEur, s.BudgetStopEur)),
		limits: limits}.
		lastChecked(s.LastUsageSuccess, s.LastErrorCode)
	return source{name: name, payer: &p}
}

// payers are the cascade's payers for a session of game, its sponsor second,
// at most maxPayers; with platform, only its keys.
func (c *cascade) payers(ctx context.Context, game uuid.UUID, platform string) ([]Payer, []PayerStep, error) {
	// 2. the game's sponsor
	sponsor, err := store.Queries().V2GameSponsor(ctx, game)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, err
	}
	sources := append(append(slices.Clone(c.before), c.byShare(ctx, obj.ApiKeyTypeSponsor, sponsor)), c.after...)

	var payers []Payer
	var steps []PayerStep
	seen := map[uuid.UUID]bool{}
	for _, src := range sources {
		if src.payer == nil {
			steps = append(steps, PayerStep{Source: src.name, Result: "skipped", Detail: src.skip})
			continue
		}
		p := *src.payer
		p.Source = src.name
		p.Tier = c.prefer
		p.limits = append(slices.Clone(p.limits), c.workshop...)
		switch {
		case seen[p.KeyID]:
			steps = append(steps, PayerStep{Source: src.name, Result: "skipped", Detail: "duplicate key", Payer: &p})
		case len(payers) >= maxPayers:
			steps = append(steps, PayerStep{Source: src.name, Result: "skipped", Detail: "max candidates reached", Payer: &p})
		case !acceptsKeys(p.Platform):
			steps = append(steps, PayerStep{Source: src.name, Result: "filtered", Detail: "platform not supported yet", Payer: &p})
		case platform != "" && p.Platform != platform:
			steps = append(steps, PayerStep{Source: src.name, Result: "filtered", Detail: fmt.Sprintf("platform %s != %s", p.Platform, platform), Payer: &p})
		default:
			p.chosen = true
			seen[p.KeyID] = true
			payers = append(payers, p)
			steps = append(steps, PayerStep{Source: src.name, Result: "selected", Payer: &p})
		}
	}
	return payers, steps, nil
}
