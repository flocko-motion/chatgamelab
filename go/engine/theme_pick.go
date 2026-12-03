package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"engine/internal/adapters"
	"engine/internal/genre"
	"engine/internal/ports"
)

// ThemeSpec is what a game is about, for picking the theme that fits it:
// the genre and the fields that say what the game is like.
type ThemeSpec struct {
	Genre                                    Genre
	Title, Description, Scenario, ImageStyle string
	MockPaceMs                               int
}

// ThemePick is the theme picked for a game, one of Themes, and what the
// pick cost.
type ThemePick struct {
	Theme string
	Usage UsageReport
}

// themePickNode is the name a theme pick is billed under.
const themePickNode = "theme"

// PickTheme picks the theme that fits a game best: the offer's cheapest
// tooling model is asked, once, to choose one of Themes for it. A game with
// nothing written yet gets the default without a call. It blocks until the
// answer is in.
func PickTheme(ctx context.Context, spec ThemeSpec, offer Offer) (ThemePick, error) {
	if strings.TrimSpace(spec.Title+spec.Description+spec.Scenario+spec.ImageStyle) == "" {
		return ThemePick{Theme: themeIDs[0], Usage: newUsageLedger().report()}, nil
	}
	tool, done, err := toolingModel(offer, spec.MockPaceMs, "pick a theme")
	if err != nil {
		return ThemePick{}, err
	}
	defer done()

	ledger := newUsageLedger()
	ledger.price(offer.Platform)
	system, message, schema := genre.ThemePick(string(spec.Genre), genre.ThemeForm{
		Title: spec.Title, Description: spec.Description, Scenario: spec.Scenario, ImageStyle: spec.ImageStyle,
	}, themeIDs)
	reply, used, err := tool.QuerySchema(ctx, system, message, *schema)
	ledger.record(ports.Usage{
		Node: themePickNode, Model: used.Model,
		InputTokens: used.InputTokens, CachedInputTokens: used.CachedInputTokens, OutputTokens: used.OutputTokens,
	})
	if err != nil {
		return ThemePick{Usage: ledger.report()}, coverFailure("picking a theme", err)
	}
	var pick struct {
		Theme string `json:"theme"`
	}
	if err := json.Unmarshal([]byte(reply), &pick); err != nil {
		return ThemePick{Usage: ledger.report()}, coverFailure("picking a theme", fmt.Errorf("%w: %v", adapters.ErrBadReply, err))
	}
	if !knownTheme(pick.Theme) {
		pick.Theme = themeIDs[0]
	}
	return ThemePick{Theme: pick.Theme, Usage: ledger.report()}, nil
}
