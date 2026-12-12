// package: session / engine sessions from the platform's data
// type:    logic
// job:     picks the theme that fits a game for the editor (the caller's own payers, the engine's PickTheme)
// limits:  no HTTP, nothing stored; the form is the editor's, as typed, saved or not
package session

import (
	"context"
	"errors"
	"time"

	"cgl/core"
	"cgl/log"
	"engine"
)

// themePickWait bounds a theme pick: the author waits for it while saving.
const themePickWait = 20 * time.Second

// PickGameTheme picks the theme that fits a game, as the editor holds it.
// The caller pays as for a review: their own payers, no game's sponsor
// (core.OwnPayers). A game with nothing written gets the default without a
// call, and without a key.
func PickGameTheme(ctx context.Context, form engine.ThemeSpec) (string, error) {
	if !genreKnown(form.Genre) {
		form.Genre = engine.GenreAdventure
	}
	chosen, err := editorPayer(ctx, func(core.PayerOffer) error { return nil }, "no API key is available to pick a theme")
	if err != nil {
		return "", aiRefusal("the theme pick", err)
	}
	offer, payer := chosen.Offer, chosen.Payer

	ctx, cancel := context.WithTimeout(ctx, themePickWait)
	defer cancel()
	pick, err := engine.PickTheme(ctx, form, offer)
	log.Info("theme picked", "genre", form.Genre, "platform", offer.Platform, "offer", offer.ID, "source", payer.Source,
		"theme", pick.Theme, "cost", pick.Usage.TotalCost, "priced", pick.Usage.Complete, "error", err)
	payer.RecordUsage(context.WithoutCancel(ctx), pick.Usage)
	if errors.Is(err, engine.ErrKeyRejected) {
		payer.RecordCheck(ctx, false, string(engine.ProblemKeyRejected))
	}
	if err != nil {
		return "", aiRefusal("the theme pick", err)
	}
	return pick.Theme, nil
}
