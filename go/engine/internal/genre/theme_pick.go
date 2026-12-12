package genre

import (
	"strings"

	"engine/internal/adapters"
)

// ThemeForm is what a game is about, for picking its theme.
type ThemeForm struct {
	Title, Description, Scenario, ImageStyle string
}

// themePickPrompt asks for the one theme, of those offered, that fits a game.
const themePickPrompt = "You choose the look of the page a ChatGameLab game is played on. " +
	"You are given the game as its author wrote it, and the looks to choose from, each by a short " +
	"name that says its mood (horror, pirate, candy, space, ...). Choose the one look whose mood and " +
	"setting fit the game best. Prefer a look that matches the game's world or tone; choose \"default\" " +
	"only when none of the others fits at all. Answer with the name only.\n"

// ThemePick is the call that picks a game's theme: the system prompt, the
// message and the reply's schema, {theme}, one of themes.
func ThemePick(genre string, form ThemeForm, themes []string) (system, message string, schema *adapters.Schema) {
	system = themePickPrompt + "The game is " + genreName(genre) + ".\n"
	var b strings.Builder
	field := func(name, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		b.WriteString(name + ":\n" + value + "\n\n")
	}
	field("title", form.Title)
	field("description", form.Description)
	field("scenario", form.Scenario)
	field("imageStyle", form.ImageStyle)
	b.WriteString("looks: " + strings.Join(themes, ", ") + "\n")
	choices := make([]any, len(themes))
	for i, t := range themes {
		choices[i] = t
	}
	return system, b.String(), &adapters.Schema{Name: "theme", Body: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"theme": map[string]any{"type": "string", "enum": choices, "description": "the look that fits the game best"},
		},
		"required":             []any{"theme"},
		"additionalProperties": false,
	}}
}

// genreName says in a few words what kind of game a genre is.
func genreName(g string) string {
	switch g {
	case "npc":
		return "a Character: the player talks with one character"
	case "discussion":
		return "a Discussion: two characters talk with each other"
	}
	return "an Adventure: the AI narrates a world the player explores"
}
