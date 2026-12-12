// package: api / schemaf endpoints
// type:    logic
// job:     picks the theme that fits a game for the editor, when its theme is left on automatic
// limits:  picking is session/theme_pick.go's and the engine's; nothing is stored
package api

import (
	"context"
	"strconv"
	"unicode/utf8"

	"cgl/session"
	"engine"

	schemafapi "github.com/flocko-motion/schemaf/api"
)

// PickThemeEndpoint picks the theme that fits a game.
//
// The game as the editor holds it, saved or not; the theme is one of those
// GET /api/themes lists. The editor asks for it when an author saves a game
// whose theme is left on automatic, and saves the game with the theme
// picked. Nothing is stored here.
//
// The caller pays with their own keys, as for a review: workshop,
// organisation, own, site; never a game's sponsor. None: 400 no_api_key; a
// key its provider rejects: 400 invalid_api_key; a provider that fails or
// takes too long: 503 ai_error.
type PickThemeEndpoint struct{}

func (PickThemeEndpoint) Method() string             { return "POST" }
func (PickThemeEndpoint) Path() string               { return "/api/games/theme" }
func (PickThemeEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (PickThemeEndpoint) Handle(ctx context.Context, req PickThemeReq) (PickThemeResp, error) {
	for _, field := range []string{req.Name, req.Description, req.Scenario, req.ImageStyle} {
		if utf8.RuneCountInString(field) > maxReviewText {
			return PickThemeResp{}, errBadRequest("a field is longer than " + strconv.Itoa(maxReviewText) + " characters")
		}
	}
	theme, err := session.PickGameTheme(ctx, engine.ThemeSpec{
		Genre: engine.Genre(req.Genre), Title: req.Name, Description: req.Description,
		Scenario: req.Scenario, ImageStyle: req.ImageStyle,
	})
	if err != nil {
		return PickThemeResp{}, err
	}
	return PickThemeResp{Theme: theme}, nil
}

// PickThemeReq is what the game is about, as the editor holds it, by the
// names a game has.
type PickThemeReq struct {
	Genre       string `json:"genre"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Scenario    string `json:"systemMessageScenario"`
	ImageStyle  string `json:"imageStyle"`
}

// PickThemeResp is the theme picked, one of GET /api/themes.
type PickThemeResp struct {
	Theme string `json:"theme"`
}
