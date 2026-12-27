// package: api / schemaf endpoints
// type:    logic
// job:     answers what a player may pick before a new session starts: the keys that can pay and what each allows
// limits:  who may start and who pays is the secure core's (core.StartGame, core.StartShare), the offers' shape the engine's
package api

import (
	"context"

	"cgl/core"
	"cgl/session"
	"engine"
	engineapi "engine/api"

	schemafapi "github.com/flocko-motion/schemaf/api"
)

// PlayOptionsResp is what the start panel offers before a new session: the
// key shares that can pay, the default first, each with the halves of the
// game's genre it runs and the tiers, images and sound it allows.
type PlayOptionsResp struct {
	Offers []session.PlayOffer `json:"offers"`
	Text   PlayTextView        `json:"text"`
}

// PlayTextView is how long and in which style the game will tell: the
// player's own preference, a part left out where they have none, and what
// holds there instead.
type PlayTextView struct {
	Own     engine.Text `json:"own"`
	Default engine.Text `json:"default"`
}

// playTextView converts what a play reads.
func playTextView(text core.PlayText) PlayTextView {
	return PlayTextView{Own: text.Own, Default: text.Workshop.Or(engine.NormalText())}
}

// GetGamePlayOptionsEndpoint lists what the caller may pick before starting a
// game: which key pays, the half, the tier, images and sound.
//
// Refused as the start would be (denied, paused, no_key, genre, …) when no
// key can pay; like the game views it asks no provider.
type GetGamePlayOptionsEndpoint struct{}

func (GetGamePlayOptionsEndpoint) Method() string             { return "GET" }
func (GetGamePlayOptionsEndpoint) Path() string               { return "/api/games/{id}/play-options" }
func (GetGamePlayOptionsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetGamePlayOptionsEndpoint) Handle(ctx context.Context, req GameIDReq) (PlayOptionsResp, error) {
	gameID, err := parseID(req.ID, "Invalid game ID")
	if err != nil {
		return PlayOptionsResp{}, err
	}
	offers, text, err := session.GamePlayOffers(ctx, gameID)
	if err != nil {
		return PlayOptionsResp{}, engineapi.Refusal(err)
	}
	return PlayOptionsResp{Offers: offers, Text: playTextView(text)}, nil
}

// GetSharePlayOptionsEndpoint lists what a player may pick before starting a
// game through a share link: the half, the tier, images and sound on the
// link's key.
//
// Refused as the start would be (no_plays, paused, genre, …). Counts towards
// the token lock, as it looks up a share token.
type GetSharePlayOptionsEndpoint struct{}

func (GetSharePlayOptionsEndpoint) Method() string             { return "GET" }
func (GetSharePlayOptionsEndpoint) Path() string               { return "/api/play/{token}/options" }
func (GetSharePlayOptionsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (GetSharePlayOptionsEndpoint) Handle(ctx context.Context, req GuestGameInfoReq) (PlayOptionsResp, error) {
	if err := tokenLocked(); err != nil {
		return PlayOptionsResp{}, err
	}
	if req.Token == "" {
		return PlayOptionsResp{}, errBadRequest("Missing share token")
	}
	offers, text, err := session.SharePlayOffers(ctx, req.Token)
	if err != nil {
		return PlayOptionsResp{}, engineapi.Refusal(err)
	}
	return PlayOptionsResp{Offers: offers, Text: playTextView(text)}, nil
}
