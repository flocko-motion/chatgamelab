package core

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"cgl/avatar"
	"cgl/core/internal/store"
	"cgl/db"

	"github.com/google/uuid"
)

// The site's avatars are the heads live characters speak through (#758). An
// admin uploads, changes and deletes them, {Manage, Avatar}, as an uploaded
// head can show anything; everyone signed in sees them all, {List, Avatar}
// and {Read, Avatar}, to pick one for a game (game_avatar.go).

// maxAvatarName caps an avatar's name, in characters.
const maxAvatarName = 100

// Avatar is one of the site's heads, without its file and picture.
type Avatar struct {
	ID         uuid.UUID
	Name       string
	ModifiedAt time.Time
	// Games is how many games use it, for whoever may manage it; nil for
	// anyone else, as it counts games they may not see.
	Games *int
}

// ListAvatars lists the site's heads by name: {List, Avatar}.
func ListAvatars(ctx context.Context) ([]*Avatar, error) {
	if !mayListAvatars(ctx) {
		return nil, forbidden("only an account sees the site's heads")
	}
	return loadAvatars(ctx, nil)
}

// AvatarHead is a head's file, as avatar.Head.Bytes gave it: {Read, Avatar}.
func AvatarHead(ctx context.Context, id uuid.UUID) ([]byte, error) {
	if !mayReadAvatars(ctx) {
		return nil, ErrNotFound
	}
	return orNotFound(store.Queries().V2AvatarHead(ctx, id))
}

// AvatarPicture shows how a head looks, as avatar.Picture.Bytes gave it:
// {Read, Avatar}.
func AvatarPicture(ctx context.Context, id uuid.UUID) ([]byte, error) {
	if !mayReadAvatars(ctx) {
		return nil, ErrNotFound
	}
	return orNotFound(store.Queries().V2AvatarPicture(ctx, id))
}

// CreateAvatar gives the site a new head: {Manage, Avatar}. It takes a Head
// and a Picture, which only the avatar package's checks make, so nothing
// unchecked is ever stored.
func CreateAvatar(ctx context.Context, name string, head *avatar.Head, picture *avatar.Picture) (*Avatar, error) {
	if err := checkManagesAvatars(ctx); err != nil {
		return nil, err
	}
	name, err := avatarName(name)
	if err != nil {
		return nil, err
	}
	if head == nil || picture == nil {
		return nil, refuse("a head needs its file and a picture")
	}
	id, err := store.Queries().V2CreateAvatar(ctx, db.V2CreateAvatarParams{
		Name: name, Head: head.Bytes(), Picture: picture.Bytes(), CreatedBy: account(ctx).UUID,
	})
	if err != nil {
		return nil, err
	}
	return readAvatar(ctx, id)
}

// AvatarChanges is what changes about a head; nil leaves a part as it is. A
// new head comes with its picture, which shows how it looks.
type AvatarChanges struct {
	Name    *string
	Head    *avatar.Head
	Picture *avatar.Picture
}

// UpdateAvatar renames a head or replaces it, in every game that uses it:
// {Manage, Avatar}.
func UpdateAvatar(ctx context.Context, id uuid.UUID, ch AvatarChanges) (*Avatar, error) {
	if err := checkManagesAvatars(ctx); err != nil {
		return nil, err
	}
	p := db.V2UpdateAvatarParams{ID: id}
	if ch.Name != nil {
		name, err := avatarName(*ch.Name)
		if err != nil {
			return nil, err
		}
		p.Name = sql.NullString{String: name, Valid: true}
	}
	if (ch.Head == nil) != (ch.Picture == nil) {
		return nil, refuse("a new head comes with its picture")
	}
	if ch.Head != nil {
		p.Head, p.Picture = ch.Head.Bytes(), ch.Picture.Bytes()
	}
	changed, err := store.Queries().V2UpdateAvatar(ctx, p)
	if err != nil {
		return nil, err
	}
	if changed == 0 {
		return nil, ErrNotFound
	}
	return readAvatar(ctx, id)
}

// DeleteAvatar deletes a head for good: {Manage, Avatar}. The games that used
// it have none afterwards.
func DeleteAvatar(ctx context.Context, id uuid.UUID) error {
	if err := checkManagesAvatars(ctx); err != nil {
		return err
	}
	return store.InTx(ctx, func(q *db.Queries) error {
		if err := q.V2UnpickAvatar(ctx, id); err != nil {
			return err
		}
		deleted, err := q.V2DeleteAvatar(ctx, id)
		if err == nil && deleted == 0 {
			return ErrNotFound
		}
		return err
	})
}

func checkManagesAvatars(ctx context.Context) error {
	if !mayManageAvatars(ctx) {
		return forbidden("only an admin may change the site's heads")
	}
	return nil
}

// readAvatar opens one head; whether the caller may see it is decided before.
func readAvatar(ctx context.Context, id uuid.UUID) (*Avatar, error) {
	avatars, err := loadAvatars(ctx, &id)
	if err != nil {
		return nil, err
	}
	if len(avatars) == 0 {
		return nil, ErrNotFound
	}
	return avatars[0], nil
}

// loadAvatars reads every head, or the one with the ID.
func loadAvatars(ctx context.Context, id *uuid.UUID) ([]*Avatar, error) {
	rows, err := store.Queries().V2Avatars(ctx, nullUUID(id))
	if err != nil {
		return nil, err
	}
	counts := mayManageAvatars(ctx)
	avatars := make([]*Avatar, len(rows))
	for i, r := range rows {
		avatars[i] = &Avatar{ID: r.ID, Name: r.Name, ModifiedAt: r.ModifiedAt}
		if counts {
			games := int(r.Games)
			avatars[i].Games = &games
		}
	}
	return avatars, nil
}

// avatarName is a head's name as it is stored.
func avatarName(name string) (string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "", refuse("a head needs a name")
	case utf8.RuneCountInString(name) > maxAvatarName:
		return "", refuse("a head's name has at most %d characters", maxAvatarName)
	}
	return name, nil
}

// orNotFound turns a missing row into ErrNotFound.
func orNotFound(file []byte, err error) ([]byte, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return file, err
}
