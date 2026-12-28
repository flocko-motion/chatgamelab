package core

import (
	"context"

	"cgl/core/internal/store"
	"cgl/db"

	"github.com/google/uuid"
)

// A game's characters each speak through one of the site's heads (avatar.go),
// or none; a character goes by the engine's name for it. Which one is part of
// the game's card, like its cover: whoever may read the card sees it, and
// whoever may edit the card picks any of the site's heads.

// Avatars says which head each character of the game uses; one without a
// head is missing.
func (g *GameCard) Avatars(ctx context.Context) (map[string]uuid.UUID, error) {
	rows, err := store.Queries().V2GameAvatars(ctx, g.ID())
	if err != nil {
		return nil, err
	}
	avatars := make(map[string]uuid.UUID, len(rows))
	for _, r := range rows {
		avatars[r.Character] = r.AvatarID
	}
	return avatars, nil
}

// SessionAvatar is the head of one character of the game a session plays, for
// whoever may play the session (OpenSession). A character without one is
// ErrNotFound.
func SessionAvatar(ctx context.Context, id uuid.UUID, character string) ([]byte, error) {
	if err := OpenSession(ctx, id, PlaySession); err != nil {
		return nil, err
	}
	f, err := store.Queries().V2SessionFacts(ctx, id)
	if err != nil {
		return nil, err
	}
	return orNotFound(store.Queries().V2GameAvatarHead(ctx, db.V2GameAvatarHeadParams{GameID: f.GameID, Character: character}))
}

// PickGameAvatar gives a game's character one of the site's heads, nil for
// none: {Edit, GameCard}, and {Read, Avatar} for the head.
func PickGameAvatar(ctx context.Context, id uuid.UUID, character string, head *uuid.UUID) error {
	game, err := ReadGameCard(ctx, id)
	if err != nil {
		return err
	}
	if !game.MayEditCard() {
		return forbidden("you may not change this game's heads")
	}
	if character == "" {
		return refuse("a head needs a character")
	}
	if head == nil {
		return store.Queries().V2UnpickGameAvatar(ctx, db.V2UnpickGameAvatarParams{GameID: id, Character: character})
	}
	if !mayReadAvatars(ctx) {
		return ErrNotFound
	}
	if _, err := readAvatar(ctx, *head); err != nil {
		return err
	}
	return store.Queries().V2PickGameAvatar(ctx, db.V2PickGameAvatarParams{GameID: id, Character: character, AvatarID: *head})
}
