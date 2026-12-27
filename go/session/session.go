// package: session / engine sessions from the platform's data
// type:    logic
// job:     creates and resumes engine sessions (one checked offer from the payers, the rule, the spec, the player's wishes); lists what a new session's start panel offers.
// limits:  no HTTP; every read and write and every access decision is the secure core's (core/play.go,
//
//	core/session.go), for the caller in the context; running the session is the engine's.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"cgl/core"
	"cgl/log"
	"cgl/obj"
	"engine"

	"github.com/google/uuid"
)

// Created is a session just launched, and the player's earlier sessions of the
// same game it replaces, already deleted.
type Created struct {
	Session  *engine.Session
	Replaced []uuid.UUID
}

// Start is what the player asks for as a new session starts, each part
// optional: the language, the half (live or rounds, where the game's genre
// plays both, engine.PickSubgenre), the key share to pay by its offer's ID,
// the tier, images and sound, a text length and style of the player's own and
// those of the page it plays on, and prompts adapting the chosen half's by name
// (for a caller who may, core.MayPresetPrompts). A wish is never refused:
// a key that cannot pay gives way to the next, and what the limits do not
// allow is fitted to the closest allowed.
type Start struct {
	Language string
	Mode     engine.Mode
	Offer    string
	Wish     *engine.Wish
	// Text goes before the player's preference, PageText after it; what a page
	// misspells is left out, as it is not the player's to fix.
	Text     engine.TextChange
	PageText engine.Text
	Prompts  map[string]string
}

// CreateGameSession launches a session of a game for the caller. As starting
// a game anew, it replaces their earlier sessions of that game. The context
// outlives the request, as the session's lifetime.
func CreateGameSession(ctx context.Context, gameID uuid.UUID, start Start) (*Created, error) {
	starting, err := core.StartGame(ctx, gameID)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	traceKeys(gameID, "", starting.Steps)
	core.NoteBudgets(ctx, starting.Payers)
	game, err := readGame(ctx, func() (*core.GameCard, error) { return starting.Game, nil })
	if err != nil {
		return nil, err
	}
	chosen, err := firstWorking(ctx, wishedFirst(starting.Offers, start.Offer), starting.Refused, core.NoKey)
	if err != nil {
		return nil, err
	}
	return launch(ctx, game, chosen, starting.Switches, nil, start, true)
}

// CreateShareSession launches a session from a share link, for a guest or a
// signed-in player playing it. The link's key pays, and the play counts
// against the link's limit with the launch. An embed link of the verified
// mode starts only on its host's yes, asked with host's IDs. The start's
// wishes apply as for CreateGameSession.
func CreateShareSession(ctx context.Context, token string, host core.HostIDs, start Start) (*Created, error) {
	link, err := core.EmbedPlay(ctx, token, host)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	starting, err := core.StartShare(ctx, link)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	core.NoteBudgets(ctx, starting.Payers)
	game, err := readGame(ctx, func() (*core.GameCard, error) { return starting.Game, nil })
	if err != nil {
		return nil, err
	}
	chosen, err := firstWorking(ctx, wishedFirst(starting.Offers, start.Offer), starting.Refused, core.NoKey)
	if err != nil {
		return nil, err
	}
	return launch(ctx, game, chosen, starting.Switches, link, start, false)
}

// wishedFirst is the offers with the one the player wishes to pay, by its ID,
// moved to the front; the rest keep the payer order.
func wishedFirst(offers []core.PayerOffer, id string) []core.PayerOffer {
	i := slices.IndexFunc(offers, func(o core.PayerOffer) bool { return o.Offer.ID == id })
	if id == "" || i <= 0 {
		return offers
	}
	return slices.Concat(offers[i:i+1], offers[:i], offers[i+1:])
}

// PlayOffer is a key share that can pay for a new session, as the start
// panel shows it: the key's name, where its share comes from
// (obj.ApiKeyType*), and what it allows for the game's genre.
type PlayOffer struct {
	KeyName string             `json:"keyName"`
	Source  string             `json:"source"`
	Option  engine.OfferOption `json:"option"`
}

// GamePlayOffers is what the caller may pick from before a new session of a
// game starts: the keys that can pay, the default first. Refused as the
// start would be when none can; like the game views it asks no provider.
// With them comes what the session's text length and style come from.
func GamePlayOffers(ctx context.Context, gameID uuid.UUID) ([]PlayOffer, core.PlayText, error) {
	starting, err := core.StartGame(ctx, gameID)
	if err != nil {
		return nil, core.PlayText{}, core.PlayRefusal(err)
	}
	return startOffers(ctx, starting, nil)
}

// SharePlayOffers is GamePlayOffers for a share link: its one key, if it can pay.
func SharePlayOffers(ctx context.Context, token string) ([]PlayOffer, core.PlayText, error) {
	link, err := core.ShareLinkPlay(ctx, token)
	if err != nil {
		return nil, core.PlayText{}, core.PlayRefusal(err)
	}
	starting, err := core.StartShare(ctx, link)
	if err != nil {
		return nil, core.PlayText{}, core.PlayRefusal(err)
	}
	return startOffers(ctx, starting, link)
}

func startOffers(ctx context.Context, starting *core.GameStart, link *core.LinkPlay) ([]PlayOffer, core.PlayText, error) {
	if err := starting.Playable(); err != nil {
		return nil, core.PlayText{}, core.PlayRefusal(err)
	}
	text, err := core.ReadPlayText(ctx, link)
	if err != nil {
		return nil, core.PlayText{}, core.PlayRefusal(err)
	}
	return playOffers(engine.Genre(starting.Game.Genre()), starting.Offers, starting.Switches.HalvesOff()), text, nil
}

// playOffers describes the offers whose key worked at its last check, in
// the payer order, without the halves the site switched off.
func playOffers(g engine.Genre, offers []core.PayerOffer, off []engine.Subgenre) []PlayOffer {
	out := []PlayOffer{}
	for _, o := range offers {
		if o.Payer.LastCheck() != nil {
			continue
		}
		out = append(out, PlayOffer{KeyName: o.Payer.KeyName, Source: o.Payer.Source, Option: engine.DescribeOffer(g, o.Offer, off...)})
	}
	return out
}

// launch starts the session under a fresh id, in the store the core hands
// out for it: its first save creates the session and does what the start
// takes, all in one transaction, so a refused launch leaves nothing behind.
// It plays a half that is on, with the extras of it that are on.
func launch(ctx context.Context, game *gameFacts, chosen core.PayerOffer, switches engine.Switches, link *core.LinkPlay, start Start, replace bool) (*Created, error) {
	offer, payer := offerOf(chosen), chosen.Payer
	if len(start.Prompts) > 0 && !core.MayPresetPrompts(ctx) {
		return nil, engine.Refuse(engine.ProblemDenied, "only admins, heads and staff adapt a session's prompts")
	}
	facts, err := core.ReadPlayRuleFacts(ctx, link)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	spec := gameSpec(game, playerLanguage(core.PlayerLanguage(ctx), start.Language), resolveRule(facts))
	text, err := core.ReadPlayText(ctx, link)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	spec.Text = text.Own.With(start.Text)
	spec.TextDefault = start.PageText.Known().Or(text.Workshop)
	spec.GalleryImage = galleryImage(ctx, game.card)
	spec.PromptOverride = start.Prompts
	// Which half plays is settled before anything is stored: a game no half
	// of which fits is refused and leaves nothing behind.
	spec.Mode = start.Mode
	if spec.Subgenre, err = engine.PickSubgenre(spec.Genre, start.Mode, []engine.Offer{offer}, switches.HalvesOff()...); err != nil {
		return nil, err
	}
	spec.Extras = switches.ExtrasOn(spec.Subgenre)
	// The wish holds for this session only, stored with it; the engine fits
	// it to the limits.
	if start.Wish != nil {
		pref := start.Wish.Preference(offer)
		spec.Preference = &pref
	}
	store, player, err := core.LaunchStore(ctx, core.NewPlay{
		Game: game.ID, Link: link, Payer: payer, Platform: string(offer.Platform),
		Language: spec.Language, ReplaceEarlier: replace,
	})
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	spec.ID = uuid.NewString()
	spec.Persist = store
	session, err := engine.Launch(ctx, spec, []engine.Offer{offer})
	if errors.Is(err, core.ErrNoPlaysLeft) {
		return nil, engine.Refuse(engine.ProblemNoPlays, "this share link has reached its play limit")
	}
	if err != nil {
		return nil, err
	}
	log.Info("session created", "session_id", spec.ID, "game_id", game.ID, "user_id", player, "platform", offer.Platform, "offer", offer.ID)
	return &Created{Session: session, Replaced: core.Replaced(store)}, nil
}

// ResumeSession restores a stored session that is not in memory, for a
// caller the session guard lets play it, on an offer rebuilt as at creation:
// the link's key for a session from a share link while the link pays,
// otherwise the caller's payers on the session's platform; what it spends
// from here on counts on the payer picked now. The context
// outlives the request, as the session's lifetime.
func ResumeSession(ctx context.Context, sessionID uuid.UUID) (*engine.Session, error) {
	r, err := core.ResumeSession(ctx, sessionID)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	payers, err := payersOf(ctx, r)
	if err != nil {
		return nil, err
	}
	// The stored session already ran on this platform, so its genre fits.
	offers, refused := core.Offers(payers, nil)
	chosen, err := firstWorking(ctx, offers, refused, core.NoKey)
	if err != nil {
		return nil, err
	}
	if err := r.PaidBy(ctx, chosen.Payer); err != nil {
		return nil, core.PlayRefusal(err)
	}
	return engine.Resume(ctx, sessionID.String(), r.Store, []engine.Offer{offerOf(chosen)}, r.Cover)
}

// payersOf are who may pay for a stored session from here on: the link's
// key for a session from a share link while the link pays, otherwise the
// caller's payers on the session's platform. The session is being played,
// so a key's budget reached is told its owner (core.NoteBudgets).
func payersOf(ctx context.Context, r *core.Resuming) ([]core.Payer, error) {
	if r.LinkPays != nil {
		payers := []core.Payer{*r.LinkPays}
		core.NoteBudgets(ctx, payers)
		return payers, nil
	}
	payers, steps, err := core.Payers(ctx, r.GameID, r.Platform)
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	traceKeys(r.GameID, r.Platform, steps)
	core.NoteBudgets(ctx, payers)
	return payers, nil
}

// BeforeTurn settles who pays for the running session's next turn, before
// the turn starts: a share revoked, a key's budget reached, a workshop's
// limits changed apply here. The first payer whose key worked at its last
// check pays (no provider is asked); the session takes its offer, and a
// feature the player loses is told them by code (engine.Session.Adapt).
// Without a payer the turn does not start: the refusal is what a start
// would answer, and the session stays, to go on once someone pays again.
// A turn that has begun is never stopped.
func BeforeTurn(ctx context.Context, sessionID uuid.UUID, live *engine.Session) error {
	r, err := core.NextTurn(ctx, sessionID)
	if err != nil {
		return core.PlayRefusal(err)
	}
	payers, err := payersOf(ctx, r)
	if err != nil {
		return err
	}
	needs := live.Subgenre().Needs()
	offers, refused := core.Offers(payers, func(o core.PayerOffer) error {
		for _, toggle := range needs {
			if !o.Toggles.Has(toggle) {
				return engine.Refuse(engine.ProblemGenre, fmt.Sprintf("the key on %s cannot run %s", o.Offer.Platform, live.Subgenre()))
			}
		}
		return nil
	})
	chosen, err := core.FirstPlayable(offers, refused, func(o core.PayerOffer) error { return o.Payer.LastCheck() }, core.NoKey)
	if err != nil {
		return core.PlayRefusal(err)
	}
	if !r.Paying(chosen.Payer) {
		if err := r.PaidBy(ctx, chosen.Payer); err != nil {
			return core.PlayRefusal(err)
		}
	}
	return live.Adapt([]engine.Offer{offerOf(chosen)})
}

// offerOf is the chosen payer's offer, with its key's name for the session's log.
func offerOf(chosen core.PayerOffer) engine.Offer {
	offer := chosen.Offer
	offer.KeyName = chosen.Payer.KeyName
	return offer
}

// gameFacts are what a session's spec is built from.
type gameFacts struct {
	// card is the game as the core opened it for the caller, for its cover.
	card         *core.GameCard
	ID           uuid.UUID
	Genre        string
	Name         string
	Description  string
	Scenario     string
	GameStart    string
	ImageStyle   string
	VoiceStyle   string
	Voices       map[string]string
	Theme        *string
	StatusFields string
}

// readGame reads a game the caller may play as its spec needs it: playing
// it includes reading its content.
func readGame(ctx context.Context, read func() (*core.GameCard, error)) (*gameFacts, error) {
	card, err := read()
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	content, err := card.AsGameContent()
	if err != nil {
		return nil, core.PlayRefusal(err)
	}
	return &gameFacts{
		card: card,
		ID:   card.ID(), Genre: card.Genre(), Name: card.Name(), Description: card.Description(), Theme: card.Theme(),
		Scenario: content.Scenario(), GameStart: content.GameStart(), ImageStyle: content.ImageStyle(), VoiceStyle: content.VoiceStyle(),
		Voices: content.Voices(), StatusFields: content.StatusFields(),
	}, nil
}

// firstWorking is the first offer whose key its provider accepts, asked
// now; each check is recorded on its key. Without one, the refusal of the
// payer earliest in the order answers.
func firstWorking(ctx context.Context, offers []core.PayerOffer, refused error, none string) (core.PayerOffer, error) {
	return core.FirstPlayable(offers, refused, func(o core.PayerOffer) error {
		err := core.CheckLive(ctx, o)
		if err != nil {
			log.Info("key check failed", "offer", o.Offer.ID, "platform", o.Offer.Platform, "source", o.Payer.Source, "error", err)
		}
		return err
	}, none)
}

// galleryImage is the game's cover, for a genre that shows it: whoever may
// play the game sees it. A game without one shows none.
func galleryImage(ctx context.Context, card *core.GameCard) []byte {
	cover, err := card.Cover(ctx)
	if err != nil {
		if !errors.Is(err, core.ErrNotFound) {
			log.Info("gallery image unreadable", "game_id", card.ID(), "error", err)
		}
		return nil
	}
	return cover.Image
}

// voiceChoices are a game's voices as the engine takes them.
func voiceChoices(voices map[string]string) map[string]engine.VoiceChoice {
	if len(voices) == 0 {
		return nil
	}
	out := make(map[string]engine.VoiceChoice, len(voices))
	for name, choice := range voices {
		out[name] = engine.VoiceChoice(choice)
	}
	return out
}

// gameSpec assembles a session spec from a game, the player's language and
// the youth-protection rule resolved for this play.
func gameSpec(game *gameFacts, language string, rule Rule) engine.SessionSpec {
	spec := engine.SessionSpec{
		GameID:      game.ID.String(),
		Genre:       engine.GenreNamed(game.Genre),
		Title:       game.Name,
		Description: game.Description,
		Scenario:    game.Scenario,
		InitPrompt:  game.GameStart,
		ImageStyle:  game.ImageStyle,
		VoiceStyle:  game.VoiceStyle,
		Voices:      voiceChoices(game.Voices),
		Language:    language,
		Status:      statusValues(game.StatusFields),
	}
	if game.Theme != nil {
		spec.Theme = *game.Theme
	}
	if rule.Text != nil {
		spec.Guardrail = *rule.Text
		spec.GuardrailSource = &engine.GuardrailSource{Level: rule.Source, Name: rule.SourceName}
	}
	return spec
}

// statusValues reads a game's status fields as the values a session starts with.
func statusValues(statusFields string) map[string]string {
	var fields []obj.StatusField
	if err := json.Unmarshal([]byte(statusFields), &fields); err != nil || len(fields) == 0 {
		return nil
	}
	values := make(map[string]string, len(fields))
	for _, f := range fields {
		if f.Name != "" {
			values[f.Name] = f.Value
		}
	}
	return values
}

// playerLanguage is the player's profile language, else the one the
// playback-engine sent, else English.
func playerLanguage(profile, requested string) string {
	switch {
	case profile != "":
		return profile
	case requested != "":
		return requested
	}
	return "en"
}
