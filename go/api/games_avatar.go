// package: api / schemaf endpoints
// type:    logic
// job:     says and changes which of the site's heads a game's characters use, and serves a session its heads
// limits:  who may see and pick them is the core's (core/game_avatar.go); the heads themselves are avatars.go's
package api

import (
	"context"
	"net/http"
	"slices"

	"cgl/core"
	"engine"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// GameAvatarsEndpoint says which head each character of a game uses, to
// whoever may see the game.
type GameAvatarsEndpoint struct{}

func (GameAvatarsEndpoint) Method() string             { return "GET" }
func (GameAvatarsEndpoint) Path() string               { return "/api/games/{id}/avatars" }
func (GameAvatarsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GameAvatarsEndpoint) Handle(ctx context.Context, req GameAvatarsReq) (GameAvatarsResp, error) {
	gameID, err := parseID(req.GameID, "Invalid game ID")
	if err != nil {
		return GameAvatarsResp{}, err
	}
	return gameAvatars(ctx, gameID)
}

// PickGameAvatarEndpoint gives a game's character one of the site's heads. It
// takes mayEditCard (403 otherwise). The character is a voice of the
// engine's genres (voiceSlots in /api/genres), such as character.
type PickGameAvatarEndpoint struct{}

func (PickGameAvatarEndpoint) Method() string             { return "PUT" }
func (PickGameAvatarEndpoint) Path() string               { return "/api/games/{id}/avatars/{character}" }
func (PickGameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (PickGameAvatarEndpoint) Handle(ctx context.Context, req PickGameAvatarReq) (GameAvatarsResp, error) {
	head, err := parseID(req.AvatarID, "Invalid head ID")
	if err != nil {
		return GameAvatarsResp{}, err
	}
	return pickGameAvatar(ctx, req.GameID, req.Character, &head)
}

// UnpickGameAvatarEndpoint leaves a game's character without a head, whether
// or not it had one. It takes mayEditCard (403 otherwise).
type UnpickGameAvatarEndpoint struct{}

func (UnpickGameAvatarEndpoint) Method() string             { return "DELETE" }
func (UnpickGameAvatarEndpoint) Path() string               { return "/api/games/{id}/avatars/{character}" }
func (UnpickGameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (UnpickGameAvatarEndpoint) Handle(ctx context.Context, req UnpickGameAvatarReq) (GameAvatarsResp, error) {
	return pickGameAvatar(ctx, req.GameID, req.Character, nil)
}

// SessionAvatarEndpoint serves the head of a character of the game a session
// plays, an offset.ply, to whoever may play the session: 404 for a character
// without a head.
type SessionAvatarEndpoint struct{}

func (SessionAvatarEndpoint) Method() string { return "GET" }
func (SessionAvatarEndpoint) Path() string {
	return "/api/sessions/{id}/avatars/{character}"
}
func (SessionAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (SessionAvatarEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	ctx, sessionID, err := engineSession(r.Context(), r.PathValue("id"), core.PlaySession)
	if err != nil {
		return err
	}
	head, err := core.SessionAvatar(ctx, sessionID, r.PathValue("character"))
	if err != nil {
		return err
	}
	return writeAvatar(w, r, "application/octet-stream", head)
}

// GameAvatarsReq names a game.
type GameAvatarsReq struct {
	GameID string `path:"id"`
}

// PickGameAvatarReq names a game, one of its characters and a head for it.
type PickGameAvatarReq struct {
	GameID    string `path:"id"`
	Character string `path:"character"`
	AvatarID  string `json:"avatarId"`
}

// UnpickGameAvatarReq names a game and one of its characters.
type UnpickGameAvatarReq struct {
	GameID    string `path:"id"`
	Character string `path:"character"`
}

// GameAvatarsResp says which head each character of a game uses, by the
// head's ID; a character without one is missing.
type GameAvatarsResp struct {
	Avatars map[string]string `json:"avatars"`
}

func gameAvatars(ctx context.Context, gameID uuid.UUID) (GameAvatarsResp, error) {
	card, err := core.ReadGameCard(ctx, gameID)
	if err != nil {
		return GameAvatarsResp{}, err
	}
	picked, err := card.Avatars(ctx)
	if err != nil {
		return GameAvatarsResp{}, err
	}
	resp := GameAvatarsResp{Avatars: make(map[string]string, len(picked))}
	for character, head := range picked {
		resp.Avatars[character] = head.String()
	}
	return resp, nil
}

// pickGameAvatar gives a character a head, nil for none, and answers what the
// game uses now.
func pickGameAvatar(ctx context.Context, game, character string, head *uuid.UUID) (GameAvatarsResp, error) {
	gameID, err := parseID(game, "Invalid game ID")
	if err != nil {
		return GameAvatarsResp{}, err
	}
	if err := checkCharacter(character); err != nil {
		return GameAvatarsResp{}, err
	}
	if err := core.PickGameAvatar(ctx, gameID, character, head); err != nil {
		return GameAvatarsResp{}, err
	}
	return gameAvatars(ctx, gameID)
}

// checkCharacter takes only names the engine gives a voice in some genre, so
// a game picks a handful of heads at most. It is not held to the game's own
// genre: changing the genre and back keeps the head.
func checkCharacter(name string) error {
	for _, genre := range engine.Genres() {
		if slices.ContainsFunc(genre.VoiceSlots(), func(slot engine.VoiceSlot) bool { return slot.Name == name }) {
			return nil
		}
	}
	return errBadRequest("no genre has this character")
}
