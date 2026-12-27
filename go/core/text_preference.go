// package: core / text length and style
// type:    logic
// job:     keeps a player's preferred text length and style, and reads what holds for a play
// limits:  a workshop's default is one of its settings (-> workshop_update.go); what the values do to a game is the engine's
package core

import (
	"context"
	"database/sql"
	"errors"

	"cgl/core/internal/store"
	"cgl/db"

	"engine"

	"github.com/google/uuid"
)

// TextChanges is what a player asks to change in their text preference; nil
// leaves a part as it is, "" ends the preference for it.
type TextChanges struct {
	Length *engine.TextLength
	Style  *engine.TextStyle
}

// SetMyText changes the caller's text preference, for this game and all
// later ones, and returns it as stored: {Edit, TextPreference, Own}.
func SetMyText(ctx context.Context, ch TextChanges) (engine.Text, error) {
	me := account(ctx)
	if !me.Valid || !maySetTextPreference(ctx, me.UUID, false) {
		return engine.Text{}, forbidden("only an account keeps a text preference")
	}
	return setText(ctx, me.UUID, ch)
}

// SetPlayerText changes the text preference of the player of a session, for
// a caller who may play it (OpenSession): their own, or that of the guest a
// share link made, {Edit, TextPreference, ViaGuestSessionID}.
func SetPlayerText(ctx context.Context, session uuid.UUID, ch TextChanges) (engine.Text, error) {
	if err := OpenSession(ctx, session, PlaySession); err != nil {
		return engine.Text{}, err
	}
	f, err := store.Queries().V2SessionFacts(ctx, session)
	if err != nil {
		return engine.Text{}, err
	}
	if !maySetTextPreference(ctx, f.UserID, f.LinkGuest) {
		return engine.Text{}, forbidden("you may not change this player's text preference")
	}
	return setText(ctx, f.UserID, ch)
}

func setText(ctx context.Context, player uuid.UUID, ch TextChanges) (engine.Text, error) {
	var asked engine.Text
	p := db.V2SetUserTextParams{ID: player}
	if ch.Length != nil {
		asked.Length = *ch.Length
		p.TextLength = sql.NullString{String: string(*ch.Length), Valid: true}
	}
	if ch.Style != nil {
		asked.Style = *ch.Style
		p.TextStyle = sql.NullString{String: string(*ch.Style), Valid: true}
	}
	if err := asked.Check(); err != nil {
		return engine.Text{}, refuse("%s", err)
	}
	r, err := store.Queries().V2SetUserText(ctx, p)
	if errors.Is(err, sql.ErrNoRows) {
		return engine.Text{}, ErrNotFound
	}
	if err != nil {
		return engine.Text{}, err
	}
	return textOf(r.TextLength, r.TextStyle), nil
}

// PlayText is what a new session's text length and style come from.
type PlayText struct {
	Own      engine.Text // the player's preference; a part left empty: none
	Workshop engine.Text // the default of the workshop it is played in; a part left empty: none
}

// ReadPlayText reads it for the caller's play only, through link if there is
// one: the workshop's default is part of playing in it, whoever may see its
// settings.
func ReadPlayText(ctx context.Context, link *LinkPlay) (PlayText, error) {
	q := store.Queries()
	var text PlayText
	if me := account(ctx); me.Valid {
		r, err := q.V2UserText(ctx, me.UUID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return text, err
		}
		text.Own = textOf(r.TextLength, r.TextStyle)
	} else if link != nil && link.OutsideID != "" {
		rows, err := q.V2OutsideGuestText(ctx, db.V2OutsideGuestTextParams{PrivateShareID: link.LinkID, OutsideID: link.OutsideID})
		if err != nil {
			return text, err
		}
		for _, r := range rows {
			text.Own = textOf(r.TextLength, r.TextStyle)
		}
	}
	workshop := from(ctx).CurrentWorkshop()
	if link != nil {
		workshop = link.WorkshopID
		// An embed link names no workshop: its game's sets the default.
		if link.OutsideID != "" && workshop == nil {
			workshop = link.Game.row.workshopID
		}
	}
	if workshop != nil {
		rows, err := q.V2WorkshopText(ctx, *workshop)
		if err != nil {
			return text, err
		}
		for _, r := range rows {
			text.Workshop = textOf(r.TextLength, r.TextStyle)
		}
	}
	return text, nil
}

// textOf is a stored text length and style; NULL is left empty.
func textOf(length, style sql.NullString) engine.Text {
	return engine.Text{Length: engine.TextLength(length.String), Style: engine.TextStyle(style.String)}
}
