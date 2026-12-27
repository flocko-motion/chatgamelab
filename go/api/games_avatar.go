// package: api / schemaf endpoints
// type:    logic
// job:     takes, serves and removes the heads a game's live characters speak through
// limits:  who may see and change them is the core's (core/game_avatar.go); what a head is, avatar.Parse's
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"cgl/avatar"
	"cgl/core"
	"cgl/obj"
	"engine"

	schemafapi "github.com/flocko-motion/schemaf/api"
)

// SetGameAvatarEndpoint gives a game's character a new head.
//
// The body is an offset.ply as experiments/make-avatar writes it: one size,
// one header, every number in its range, or it is 400 not_a_head. It takes
// mayEditAvatar (403 otherwise). The character is a voice of the engine's
// genres (voiceSlots in /api/genres), such as character.
type SetGameAvatarEndpoint struct{}

func (SetGameAvatarEndpoint) Method() string             { return "PUT" }
func (SetGameAvatarEndpoint) Path() string               { return "/api/games/{id}/avatars/{character}" }
func (SetGameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (SetGameAvatarEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	gameID, err := parseID(r.PathValue("id"), "Invalid game ID")
	if err != nil {
		return err
	}
	character, err := parseCharacter(r.PathValue("character"))
	if err != nil {
		return err
	}
	upload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(avatar.Size)))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return coded(http.StatusBadRequest, obj.ErrCodeNotAHead, "the file is larger than a head")
	}
	if err != nil {
		return errBadRequest("the head could not be read")
	}
	head, err := avatar.Parse(upload)
	if err != nil {
		return coded(http.StatusBadRequest, obj.ErrCodeNotAHead, err.Error())
	}
	if err := core.SetGameAvatar(r.Context(), gameID, character, head); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// GameAvatarEndpoint serves the head of a game's character, an offset.ply,
// to whoever may see the game: 404 for a game they may not see or a character
// without a head of its own.
type GameAvatarEndpoint struct{}

func (GameAvatarEndpoint) Method() string             { return "GET" }
func (GameAvatarEndpoint) Path() string               { return "/api/games/{id}/avatars/{character}" }
func (GameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GameAvatarEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	gameID, err := parseID(r.PathValue("id"), "Invalid game ID")
	if err != nil {
		return err
	}
	card, err := core.ReadGameCard(r.Context(), gameID)
	if err != nil {
		return err
	}
	return writeAvatar(w, r, card)
}

// GetGuestGameAvatarEndpoint serves the head of a character of the game a
// share token plays, to whoever holds the link: 404 for a token that opens
// nothing or a character without a head. Counts towards the token lock, as it
// looks up a share token.
type GetGuestGameAvatarEndpoint struct{}

func (GetGuestGameAvatarEndpoint) Method() string             { return "GET" }
func (GetGuestGameAvatarEndpoint) Path() string               { return "/api/play/{token}/avatars/{character}" }
func (GetGuestGameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (GetGuestGameAvatarEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	if err := tokenLocked(); err != nil {
		return err
	}
	play, err := core.ShareLinkPlay(r.Context(), r.PathValue("token"))
	if err != nil {
		return err
	}
	return writeAvatar(w, r, play.Game)
}

// writeAvatar answers a raw endpoint with the head of the character its path
// names. A browser asks again each time and gets a 304 while the head is the
// same, as a head weighs over a megabyte.
func writeAvatar(w http.ResponseWriter, r *http.Request, card *core.GameCard) error {
	head, err := card.Avatar(r.Context(), r.PathValue("character"))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(head)))
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(head))
	return nil
}

// RemoveGameAvatarEndpoint takes a character's head away, whether or not it
// had one. It takes mayEditAvatar (403 otherwise).
type RemoveGameAvatarEndpoint struct{}

func (RemoveGameAvatarEndpoint) Method() string             { return "DELETE" }
func (RemoveGameAvatarEndpoint) Path() string               { return "/api/games/{id}/avatars/{character}" }
func (RemoveGameAvatarEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (RemoveGameAvatarEndpoint) Handle(ctx context.Context, req GameAvatarReq) (RemoveGameAvatarResp, error) {
	gameID, err := parseID(req.GameID, "Invalid game ID")
	if err != nil {
		return RemoveGameAvatarResp{}, err
	}
	character, err := parseCharacter(req.Character)
	if err != nil {
		return RemoveGameAvatarResp{}, err
	}
	if err := core.RemoveGameAvatar(ctx, gameID, character); err != nil {
		return RemoveGameAvatarResp{}, err
	}
	return RemoveGameAvatarResp{Removed: true}, nil
}

// GameAvatarReq names a game and one of its characters.
type GameAvatarReq struct {
	GameID    string `path:"id"`
	Character string `path:"character"`
}

// RemoveGameAvatarResp says that the character has no head of its own now.
type RemoveGameAvatarResp struct {
	Removed bool `json:"removed"`
}

// parseCharacter takes only names the engine gives a voice in some genre, so
// a game holds a handful of heads at most. It is not held to the game's own
// genre: changing the genre and back keeps the head.
func parseCharacter(name string) (string, error) {
	for _, genre := range engine.Genres() {
		if slices.ContainsFunc(genre.VoiceSlots(), func(slot engine.VoiceSlot) bool { return slot.Name == name }) {
			return name, nil
		}
	}
	return "", errBadRequest("no genre has this character")
}
