package core

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"engine"
)

// A payer becomes an offer the engine can run a session on. Starting a game
// and saying beforehand whether it can start go through the same steps: the
// payers in order (Payers), as offers (Offers), the first whose key works
// (FirstPlayable). Only the key check differs: a start asks the provider
// (session/session.go), a game view reads the key's last recorded check
// (Playability), so loading a list asks no provider.

// PayerOffer is a payer as the offer the engine runs a session on, with the
// toggles its limits allow at some tier.
type PayerOffer struct {
	Payer   Payer
	Offer   engine.Offer
	Toggles engine.Toggles
}

// Limits say what a session may use: which tiers, and which toggles at
// each (spec: Paying). Every place on the way from a key to the session may
// narrow them, never widen them, and the session may use what all of them
// allow: the key through its budget, the share, the workshop. Inside the
// limits the payer's tier, the most specific preference, is the default.
//
// Inside the core a limit may hang on any node of a key's tree (key, share,
// shares drawn from it): the minimum along the path applies.

// limit is one place's narrowing of what a session may use.
type limit struct {
	source            string        // where it comes from, for telemetry: share, workshop, budget
	tiers             []engine.Tier // the tiers it allows; nil: every tier
	noImages, noAudio bool          // it leaves out images, or every kind of audio
}

// economical is the limit of a key past its first amount: the economy tier,
// text only.
var economical = limit{source: "budget", tiers: []engine.Tier{engine.TierLow}, noImages: true, noAudio: true}

// tiersUpTo is every tier up to max: what a share's tier allows.
func tiersUpTo(max engine.Tier) []engine.Tier {
	all := engine.Tiers()
	i := slices.Index(all, max.Normal())
	if i < 0 {
		return all
	}
	return all[:i+1]
}

// narrow is allow as the limit leaves it.
func (l limit) narrow(allow map[engine.Tier]engine.Toggles) {
	for tier, toggles := range allow {
		if l.tiers != nil && !slices.Contains(l.tiers, tier) {
			delete(allow, tier)
			continue
		}
		if l.noImages {
			toggles.Images = false
		}
		if l.noAudio {
			toggles.AudioOut, toggles.AudioIn, toggles.AudioLive = false, false, false
		}
		allow[tier] = toggles
	}
}

// OfferFor makes a payer an offer: every tier its limits leave, with the
// toggles its platform has there; its tier, the nearest allowed, the
// default with everything allowed on; the player may wish for anything
// else the allowance holds, for one session. Its ID is the key share's.
// The key is read on every call, so a rotated key applies at once. A
// platform the engine does not run, a spent key, and limits that leave no
// tier make none: a no_key refusal, so the next payer is tried and the
// player hears nothing of budgets.
func OfferFor(p Payer) (PayerOffer, error) {
	platform := engine.Platform(p.Platform)
	i := slices.IndexFunc(engine.Platforms(), func(info engine.PlatformInfo) bool { return info.ID == platform })
	if i < 0 {
		return PayerOffer{}, engine.Refuse(engine.ProblemNoKey, fmt.Sprintf("the engine does not run platform %q", p.Platform))
	}
	if p.Budget == BudgetSpent {
		return PayerOffer{}, engine.Refuse(engine.ProblemNoKey, fmt.Sprintf("the key %q pays nothing more this month", p.KeyName))
	}
	platformToggles := engine.Platforms()[i].Toggles
	allow := map[engine.Tier]engine.Toggles{}
	for _, tier := range engine.Tiers() {
		allow[tier] = platformToggles
	}
	limits := p.limits
	if p.Budget == BudgetEconomical {
		limits = append(slices.Clone(limits), economical)
	}
	for _, l := range limits {
		l.narrow(allow)
	}
	if len(allow) == 0 {
		return PayerOffer{}, engine.Refuse(engine.ProblemNoKey, fmt.Sprintf("the limits on the key %q leave no tier", p.KeyName))
	}
	var toggles engine.Toggles // every toggle allowed at some tier
	for _, t := range allow {
		for _, on := range t.On() {
			toggles = toggles.With(on, true)
		}
	}
	tier := nearestTier(allow, engine.Tier(p.Tier).Normal())
	return PayerOffer{
		Payer: p,
		Offer: engine.Offer{
			Platform: platform,
			ID:       p.ShareID.String(),
			Keys:     p.Secret,
			// The voices made on this key, reused by every game with the same voice style.
			Voices: VoicesFor(p),
			Caveats: engine.Caveats{
				Allow:   allow,
				Default: engine.Choice{Tier: tier, Toggles: allow[tier]},
			},
		},
		Toggles: toggles,
	}, nil
}

// nearestTier is wanted if allowed, else the highest allowed below it, else
// the lowest allowed above it; a tier not known counts as balanced.
func nearestTier(allow map[engine.Tier]engine.Toggles, wanted engine.Tier) engine.Tier {
	if !wanted.Known() {
		wanted = engine.TierMedium
	}
	all := engine.Tiers()
	at := slices.Index(all, wanted)
	for i := at; i >= 0; i-- {
		if _, ok := allow[all[i]]; ok {
			return all[i]
		}
	}
	for i := at + 1; i < len(all); i++ {
		if _, ok := allow[all[i]]; ok {
			return all[i]
		}
	}
	return wanted
}

// Offers are the payers, in order, as offers that fit: those OfferFor makes
// one of, and whatever fits asks of it. refused is the first payer's refusal
// among those that do not fit, nil when all fit.
func Offers(payers []Payer, fits func(PayerOffer) error) (offers []PayerOffer, refused error) {
	for _, p := range payers {
		offer, err := OfferFor(p)
		if err != nil {
			refused = firstOf(refused, err)
			continue
		}
		if fits != nil {
			if err := fits(offer); err != nil {
				refused = firstOf(refused, err)
				continue
			}
		}
		offers = append(offers, offer)
	}
	return offers, refused
}

// RunsGenre fits an offer whose toggles run a half of the genre that is not
// switched off; an empty genre fits every offer.
func RunsGenre(genre engine.Genre, off ...engine.Subgenre) func(PayerOffer) error {
	return func(o PayerOffer) error {
		runs := func(half engine.Subgenre) bool {
			return slices.Contains(engine.PlayableSubgenres(o.Toggles), half)
		}
		if genre != "" && !slices.ContainsFunc(genre.Offered(off...), runs) {
			return engine.Refuse(engine.ProblemGenre, fmt.Sprintf("the key on %s cannot run %s", o.Offer.Platform, genre))
		}
		return nil
	}
}

// FirstPlayable is the first offer whose key check passes. Without one, the
// refusal of the payer earliest in the order answers: refused, the one the
// offers already carry, else the first failed check, else none, a no_key
// refusal saying so.
func FirstPlayable(offers []PayerOffer, refused error, check func(PayerOffer) error, none string) (PayerOffer, error) {
	for _, o := range offers {
		err := check(o)
		if err == nil {
			return o, nil
		}
		refused = firstOf(refused, err)
	}
	if refused == nil {
		refused = engine.Refuse(engine.ProblemNoKey, none)
	}
	return PayerOffer{}, refused
}

// LastCheck is the payer's key as its last recorded check left it: nil when
// it worked or was never checked, otherwise the refusal it was recorded
// with. It asks no provider.
func (p Payer) LastCheck() error {
	if p.lastWorked == nil || *p.lastWorked {
		return nil
	}
	problem := engine.Problem(p.lastProblem)
	if problem == "" {
		problem = engine.ProblemKeyRejected
	}
	return engine.Refuse(problem, fmt.Sprintf("the key %q failed its last check", p.KeyName))
}

// CheckLive asks the offer's provider whether it accepts the key, and
// records the outcome on the key, as its last usage shows to its owner. An
// unreachable provider says nothing about the key.
func CheckLive(ctx context.Context, o PayerOffer) error {
	err := engine.CheckOffer(ctx, o.Offer)
	switch {
	case err == nil:
		o.Payer.RecordCheck(ctx, true, "")
	case errors.Is(err, engine.ErrUnreachable):
	default:
		o.Payer.RecordCheck(ctx, false, string(engine.RefusalOf(err).Problem))
	}
	return err
}

func firstOf(first, next error) error {
	if first != nil {
		return first
	}
	return next
}
