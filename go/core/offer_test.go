package core

import (
	"database/sql"
	"maps"
	"testing"

	"engine"

	"github.com/google/uuid"
)

func candidate(platform, tier string, shareID uuid.UUID) Payer {
	return Payer{ShareID: shareID, KeyID: uuid.New(), KeyName: platform + " key", Platform: platform, Tier: tier}
}

// checked is a payer whose key's last recorded check worked or failed with problem.
func checked(p Payer, worked bool, problem string) Payer {
	return p.lastChecked(sql.NullBool{Bool: worked, Valid: true}, sql.NullString{String: problem, Valid: problem != ""})
}

func problemOf(t *testing.T, err error) engine.Problem {
	t.Helper()
	if err == nil {
		return ""
	}
	return engine.RefusalOf(err).Problem
}

func everyTier(t engine.Toggles) map[engine.Tier]engine.Toggles {
	return map[engine.Tier]engine.Toggles{engine.TierLow: t, engine.TierMedium: t, engine.TierHigh: t}
}

func offerOf(t *testing.T, p Payer) PayerOffer {
	t.Helper()
	o, err := OfferFor(p)
	if err != nil {
		t.Fatalf("no offer: %v", err)
	}
	return o
}

// Without limits an offer allows every tier with every toggle its platform
// has; the preferred tier is the default, with everything on.
func TestOfferWithoutLimitsAllowsEveryTier(t *testing.T) {
	share := uuid.New()
	o := offerOf(t, candidate("openai", "high", share))
	offer, toggles := o.Offer, o.Toggles
	if offer.ID != share.String() {
		t.Errorf("offer ID %q, want the key share's %q", offer.ID, share)
	}
	if !maps.Equal(offer.Caveats.Allow, everyTier(toggles)) {
		t.Errorf("allowance %v, want every tier with %v", offer.Caveats.Allow, toggles)
	}
	if offer.Caveats.Default != (engine.Choice{Tier: engine.TierHigh, Toggles: toggles}) {
		t.Errorf("default %v", offer.Caveats.Default)
	}
	if issues := engine.Validate(engine.SessionSpec{Genre: engine.GenreAdventure}, []engine.Offer{offer}); len(issues) > 0 {
		t.Errorf("the engine finds issues: %v", issues)
	}
}

// The caveats are what every limit allows: a share up to balanced and a
// workshop without images leave economy and balanced, without images; the
// preference high gives way to the nearest tier below.
func TestCaveatsAreTheCommonMinimumOfTheLimits(t *testing.T) {
	p := candidate("openai", "high", uuid.New())
	p.limits = []limit{
		{source: "share", tiers: tiersUpTo(engine.TierMedium)},
		{source: "workshop", noImages: true},
	}
	o := offerOf(t, p)
	platform := platformToggles(t, "openai")
	want := platform.With(engine.ToggleImages, false)
	if !maps.Equal(o.Offer.Caveats.Allow, map[engine.Tier]engine.Toggles{engine.TierLow: want, engine.TierMedium: want}) {
		t.Errorf("allowance %v", o.Offer.Caveats.Allow)
	}
	if o.Offer.Caveats.Default != (engine.Choice{Tier: engine.TierMedium, Toggles: want}) {
		t.Errorf("default %v, want balanced without images", o.Offer.Caveats.Default)
	}
	if o.Toggles != want {
		t.Errorf("toggles %v, want %v", o.Toggles, want)
	}
}

// A preference below what the limits allow takes the lowest allowed tier.
func TestAPreferenceBelowTheLimitsTakesTheLowestAllowed(t *testing.T) {
	p := candidate("openai", "low", uuid.New())
	p.limits = []limit{{source: "workshop", tiers: []engine.Tier{engine.TierHigh}}}
	if got := offerOf(t, p).Offer.Caveats.Default.Tier; got != engine.TierHigh {
		t.Errorf("default tier %s, want high", got)
	}
}

// Limits that leave no tier make no offer: the next payer is tried.
func TestLimitsWithoutACommonTierMakeNoOffer(t *testing.T) {
	p := candidate("openai", "medium", uuid.New())
	p.limits = []limit{
		{source: "share", tiers: tiersUpTo(engine.TierMedium)},
		{source: "workshop", tiers: []engine.Tier{engine.TierHigh}},
	}
	if _, err := OfferFor(p); problemOf(t, err) != engine.ProblemNoKey {
		t.Errorf("%v, want a no_key refusal", err)
	}
}

// An economical key pays only for the economy tier, text only, whatever is
// preferred.
func TestAnEconomicalKeyPaysForEconomyTextOnly(t *testing.T) {
	p := candidate("openai", "high", uuid.New())
	p.Budget = BudgetEconomical
	o := offerOf(t, p)
	if !maps.Equal(o.Offer.Caveats.Allow, map[engine.Tier]engine.Toggles{engine.TierLow: {}}) {
		t.Errorf("allowance %v, want economy with no toggle", o.Offer.Caveats.Allow)
	}
	if o.Offer.Caveats.Default != (engine.Choice{Tier: engine.TierLow}) {
		t.Errorf("default %v", o.Offer.Caveats.Default)
	}
}

// A spent key pays nothing: the next payer takes over, and without one the
// refusal is no key, saying nothing of budgets.
func TestASpentKeyPaysNothing(t *testing.T) {
	spent := candidate("mock", "medium", uuid.New())
	spent.Budget = BudgetSpent
	next := candidate("mock", "medium", uuid.New())

	offers, refused := Offers([]Payer{spent, next}, nil)
	if len(offers) != 1 || offers[0].Payer.KeyID != next.KeyID {
		t.Errorf("offers %v, want the next payer's alone", offers)
	}
	if problemOf(t, refused) != engine.ProblemNoKey {
		t.Errorf("refusal %v, want no_key", refused)
	}

	start := &GameStart{}
	start.Offers, start.Refused = Offers([]Payer{spent}, nil)
	if got := problemOf(t, start.Playable()); got != engine.ProblemNoKey {
		t.Errorf("problem %q, want no_key", got)
	}
}

// A workshop without audio plays on any key without it; a genre that needs
// live audio goes to the next payer.
func TestAGenreTheLimitsLeaveOutGoesToTheNextPayer(t *testing.T) {
	quiet := candidate("openai", "medium", uuid.New())
	quiet.limits = []limit{{source: "workshop", noImages: true, noAudio: true}}
	if got := offerOf(t, quiet).Toggles; got != (engine.Toggles{}) {
		t.Errorf("toggles %v, want none", got)
	}
	free := candidate("openai", "medium", uuid.New())

	offers, refused := Offers([]Payer{quiet, free}, RunsGenre(engine.GenreDiscussion))
	if len(offers) != 1 || offers[0].Payer.KeyID != free.KeyID {
		t.Errorf("offers %v, want only the key without the workshop's limit", offers)
	}
	if problemOf(t, refused) != engine.ProblemGenre {
		t.Errorf("refusal %v, want genre", refused)
	}
}

// A key runs a genre by the halves the site offers: a key without live audio
// cannot run an NPC once its rounds are switched off. With every half off
// the genre itself is refused, whatever the keys.
func TestAHalfSwitchedOffDoesNotCount(t *testing.T) {
	quiet := candidate("openai", "medium", uuid.New())
	quiet.limits = []limit{{source: "workshop", noAudio: true}}

	if offers, refused := Offers([]Payer{quiet}, RunsGenre(engine.GenreNPC, engine.SubgenreNPCLive)); len(offers) != 1 {
		t.Errorf("live off: %v, want the key to run the rounds", refused)
	}
	offers, refused := Offers([]Payer{quiet}, RunsGenre(engine.GenreNPC, engine.SubgenreNPCRounds))
	if len(offers) != 0 || problemOf(t, refused) != engine.ProblemGenre {
		t.Errorf("rounds off: offers %v, refusal %v, want genre", offers, refused)
	}

	if err := checkOffered(engine.GenreNPC, []engine.Subgenre{engine.SubgenreNPCLive}); err != nil {
		t.Errorf("one half off: %v", err)
	}
	both := []engine.Subgenre{engine.SubgenreNPCLive, engine.SubgenreNPCRounds}
	if got := problemOf(t, checkOffered(engine.GenreNPC, both)); got != engine.ProblemSwitchedOff {
		t.Errorf("both halves off: %q, want switched_off", got)
	}
}

func platformToggles(t *testing.T, platform string) engine.Toggles {
	t.Helper()
	for _, info := range engine.Platforms() {
		if info.ID == engine.Platform(platform) {
			return info.Toggles
		}
	}
	t.Fatalf("no platform %s", platform)
	return engine.Toggles{}
}

// An offer is named by the share that pays, and reads the tier max as high.
func TestOfferIsNamedByItsShare(t *testing.T) {
	c := candidate("openai", "max", uuid.New())
	o := offerOf(t, c)
	if o.Offer.ID != c.ShareID.String() {
		t.Errorf("offer ID %q, want the share's %q", o.Offer.ID, c.ShareID)
	}
	if o.Offer.Caveats.Default.Tier != engine.TierHigh {
		t.Errorf("max is not read as high: %v", o.Offer.Caveats.Default)
	}
}

func TestOfferForAnUnknownPlatform(t *testing.T) {
	if _, err := OfferFor(candidate("nonesuch", "low", uuid.New())); err == nil {
		t.Error("an unknown platform made an offer")
	}
}

// A key never checked, or whose last check worked, counts as working: the
// game list asks no provider, and the start checks it for real.
func TestAKeyNeverCheckedOrWorkingIsPlayable(t *testing.T) {
	for name, p := range map[string]Payer{
		"never checked": candidate("mock", "medium", uuid.New()),
		"worked":        checked(candidate("mock", "medium", uuid.New()), true, ""),
	} {
		start := &GameStart{}
		start.Offers, start.Refused = Offers([]Payer{p}, RunsGenre(engine.GenreAdventure))
		if err := start.Playable(); err != nil {
			t.Errorf("%s: %v, want playable", name, err)
		}
	}
}

// A key whose last check failed stops the game with the problem it was
// recorded with.
func TestAKeyThatFailedItsLastCheckSaysWhy(t *testing.T) {
	start := &GameStart{}
	start.Offers, start.Refused = Offers([]Payer{checked(candidate("mock", "medium", uuid.New()), false, "key_rejected")}, nil)
	if got := problemOf(t, start.Playable()); got != engine.ProblemKeyRejected {
		t.Errorf("problem %q, want key_rejected", got)
	}
}

// A failed key does not stop the game while a later payer's key works.
func TestALaterWorkingKeyStillPlays(t *testing.T) {
	failed := checked(candidate("mock", "medium", uuid.New()), false, "key_rejected")
	working := candidate("mock", "medium", uuid.New())
	start := &GameStart{}
	start.Offers, start.Refused = Offers([]Payer{failed, working}, nil)
	if err := start.Playable(); err != nil {
		t.Errorf("%v, want playable on the second key", err)
	}
}

// Without a working key, the payer earliest in the order says why: here the
// first cannot run the genre, so genre answers, not the second's rejection.
func TestTheEarliestPayersRefusalAnswers(t *testing.T) {
	unfit := candidate("mock", "medium", uuid.New())
	failed := checked(candidate("mock", "medium", uuid.New()), false, "key_rejected")
	notGenre := func(o PayerOffer) error {
		if o.Payer.KeyID == unfit.KeyID {
			return engine.Refuse(engine.ProblemGenre, "not this genre")
		}
		return nil
	}
	start := &GameStart{}
	start.Offers, start.Refused = Offers([]Payer{unfit, failed}, notGenre)
	if got := problemOf(t, start.Playable()); got != engine.ProblemGenre {
		t.Errorf("problem %q, want genre", got)
	}
}

// No payer at all is no key.
func TestNoPayerIsNoKey(t *testing.T) {
	start := &GameStart{}
	if got := problemOf(t, start.Playable()); got != engine.ProblemNoKey {
		t.Errorf("problem %q, want no_key", got)
	}
}

// The tier preferred is the most specific one set: the person's own over the
// workshop's over the site's default, medium where none is set.
func TestThePreferredTierIsTheMostSpecificSet(t *testing.T) {
	set := func(tier string) sql.NullString { return sql.NullString{String: tier, Valid: true} }
	for _, c := range []struct {
		name          string
		site          string
		workshop, own sql.NullString
		want          string
	}{
		{"nothing set", "", sql.NullString{}, sql.NullString{}, "medium"},
		{"the site's", "low", sql.NullString{}, sql.NullString{}, "low"},
		{"the workshop's over the site's", "low", set("high"), sql.NullString{}, "high"},
		{"the own over the workshop's", "low", set("high"), set("medium"), "medium"},
		{"an empty one is not set", "low", set(""), set(""), "low"},
	} {
		if got := preferredTier(c.site, c.workshop, c.own); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
