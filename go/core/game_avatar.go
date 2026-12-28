package core

import (
	"context"
	"database/sql"
	"errors"

	"cgl/avatar"
	"cgl/core/internal/store"
	"cgl/db"

	"github.com/google/uuid"
)

// A game's avatars are the heads its live characters speak through, one per
// character, by the engine's name for it ("character"). Whoever may read the
// game's card sees them, as they see its cover. Setting and removing one is a
// right of its own, {Edit, GameAvatar}: the admin's, and that of head and
// staff on their organisation's games. Nobody else has it, not even on a game
// of their own.

// Avatar is the head of one character of a card the caller holds, as
// avatar.Head.Bytes gave it. A character without one is ErrNotFound.
func (g *GameCard) Avatar(ctx context.Context, character string) ([]byte, error) {
	return avatarOf(ctx, g.ID(), character)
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
	return avatarOf(ctx, f.GameID, character)
}

// avatarOf reads a head; whether the caller may see it is decided before.
func avatarOf(ctx context.Context, game uuid.UUID, character string) ([]byte, error) {
	head, err := store.Queries().V2GameAvatar(ctx, db.V2GameAvatarParams{GameID: game, Character: character})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return head, err
}

// SetGameAvatar gives a game's character a new head, replacing the one it
// had: {Edit, GameAvatar}. It takes a Head, which only avatar.Parse makes, so
// nothing unchecked is ever stored.
func SetGameAvatar(ctx context.Context, id uuid.UUID, character string, head *avatar.Head) error {
	if err := mayEditAvatar(ctx, id); err != nil {
		return err
	}
	if character == "" || head == nil {
		return refuse("an avatar needs a character and a head")
	}
	return store.Queries().V2SetGameAvatar(ctx, db.V2SetGameAvatarParams{
		GameID: id, Character: character, Head: head.Bytes(), CreatedBy: account(ctx).UUID,
	})
}

// RemoveGameAvatar takes a character's head away, whether or not it had one:
// {Edit, GameAvatar}.
func RemoveGameAvatar(ctx context.Context, id uuid.UUID, character string) error {
	if err := mayEditAvatar(ctx, id); err != nil {
		return err
	}
	return store.Queries().V2RemoveGameAvatar(ctx, db.V2RemoveGameAvatarParams{GameID: id, Character: character})
}

// mayEditAvatar refuses a caller without {Edit, GameAvatar} on the game; one
// they may not read is ErrNotFound.
func mayEditAvatar(ctx context.Context, id uuid.UUID) error {
	game, err := ReadGameCard(ctx, id)
	if err != nil {
		return err
	}
	if !game.MayEditAvatar() {
		return forbidden("only an admin, or a head or staff of the game's organisation, may change its avatars")
	}
	return nil
}
