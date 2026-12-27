package core

import (
	"context"

	"engine"

	"github.com/google/uuid"
)

// Starting a game and showing whether it can start are one decision. The
// start (session/session.go) and the game views (Playability) both ask
// StartGame or StartShare how a new session would start, and pick the first
// offer whose key works with FirstPlayable; only how a key counts as working
// differs (CheckLive or LastCheck).

// NoKey is what a start without any payer says.
const NoKey = "no API key is available for this game"

// GameStart is how a new session of a game would start for the caller: the
// offers it may run on, in order, the refusal of the payers that do not
// fit, earliest first, and every payer considered (for NoteBudgets).
type GameStart struct {
	Game    *GameCard
	Offers  []PayerOffer
	Refused error
	Payers  []Payer
	Steps   []PayerStep // why each source of payers did or did not count, for telemetry
	// Switches are the genres' switches as the site has them: the session
	// plays a half that is on, with the extras of it that are on.
	Switches engine.Switches
}

// Playable is whether the start would go ahead, by the keys' last recorded
// checks: nil, or the refusal a start would answer. It asks no provider.
func (s *GameStart) Playable() error {
	_, err := FirstPlayable(s.Offers, s.Refused, func(o PayerOffer) error { return o.Payer.LastCheck() }, NoKey)
	return err
}

// StartGame is how the caller would start a new session of game: refused
// (denied) when they may not play it ({Play, GameCard}), or the workshop
// they are in is paused (paused), or the site switched off every half of its
// genre (switched_off), otherwise with the payers' offers that run a half
// that is on.
func StartGame(ctx context.Context, game uuid.UUID) (*GameStart, error) {
	card, err := ReadGameCard(ctx, game)
	if err != nil {
		return nil, engine.Refuse(engine.ProblemDenied, "this game cannot be played here")
	}
	s := newStarter(ctx)
	return s.start(ctx, card)
}

// StartShare is how the caller would start a new session through a share
// link: refused when the link has no plays left (no_plays), its workshop is
// paused (paused) or the site switched off every half of the game's genre
// (switched_off), otherwise with the link's key as the one offer, if it runs
// a half that is on.
func StartShare(ctx context.Context, link *LinkPlay) (*GameStart, error) {
	if link.Remaining != nil && *link.Remaining <= 0 {
		return nil, engine.Refuse(engine.ProblemNoPlays, "this share link has reached its play limit")
	}
	if err := MayStartPlayingByLink(ctx, link.WorkshopID); err != nil {
		return nil, err
	}
	switches, err := genreSwitches(ctx)
	if err != nil {
		return nil, err
	}
	off := switches.HalvesOff()
	genre := engine.Genre(link.Game.Genre())
	if err := checkOffered(genre, off); err != nil {
		return nil, err
	}
	offers, refused := Offers([]Payer{link.Payer}, RunsGenre(genre, off...))
	return &GameStart{Game: link.Game, Offers: offers, Refused: refused, Payers: []Payer{link.Payer}, Switches: switches}, nil
}

// checkOffered refuses (switched_off) a genre the site switched off every
// half of. It comes before the payers, so a player without a key hears the
// reason too.
func checkOffered(genre engine.Genre, off []engine.Subgenre) error {
	if len(genre.Subgenres()) > 0 && len(genre.Offered(off...)) == 0 {
		return engine.Refuse(engine.ProblemSwitchedOff, "the site has switched off this kind of game")
	}
	return nil
}

// Playability is, for each game card, whether the caller can start it now:
// nil, or the refusal a start would answer (denied, paused, no_key, genre,
// key_rejected, …). Like the start it follows the payers, but it reads each
// key's last recorded check instead of asking the provider, so a whole list
// costs no provider call; the caller's side of the payers is read once.
func Playability(ctx context.Context, cards ...*GameCard) map[uuid.UUID]error {
	out := make(map[uuid.UUID]error, len(cards))
	if len(cards) == 0 {
		return out
	}
	s := newStarter(ctx)
	for _, card := range cards {
		start, err := s.start(ctx, card)
		if err == nil {
			err = start.Playable()
		}
		out[card.ID()] = PlayRefusal(err)
	}
	return out
}

// SharePlayability is whether the caller can start a new session through
// a share link now: nil, or the refusal a start would answer (no_plays,
// paused, genre, key_rejected, …), by the link key's last recorded check.
func SharePlayability(ctx context.Context, link *LinkPlay) error {
	start, err := StartShare(ctx, link)
	if err == nil {
		err = start.Playable()
	}
	return PlayRefusal(err)
}

// starter holds what every start of the caller shares: whether the workshop
// they are in is paused, the genres' switches, and their side of the payers.
// Each is read once.
type starter struct {
	paused   error
	switches engine.Switches
	cascade  *cascade
	err      error
}

func newStarter(ctx context.Context) *starter {
	s := &starter{paused: checkNotPaused(ctx, from(ctx).CurrentWorkshop())}
	if s.switches, s.err = genreSwitches(ctx); s.err != nil {
		return s
	}
	s.cascade, s.err = loadCascade(ctx)
	return s
}

func (s *starter) start(ctx context.Context, card *GameCard) (*GameStart, error) {
	if !card.MayPlay() {
		return nil, engine.Refuse(engine.ProblemDenied, "this game cannot be played here")
	}
	if s.paused != nil {
		return nil, s.paused
	}
	if s.err != nil {
		return nil, s.err
	}
	genre, off := engine.Genre(card.Genre()), s.switches.HalvesOff()
	if err := checkOffered(genre, off); err != nil {
		return nil, err
	}
	payers, steps, err := s.cascade.payers(ctx, card.ID(), "")
	if err != nil {
		return nil, err
	}
	offers, refused := Offers(payers, RunsGenre(genre, off...))
	return &GameStart{Game: card, Offers: offers, Refused: refused, Payers: payers, Steps: steps, Switches: s.switches}, nil
}
