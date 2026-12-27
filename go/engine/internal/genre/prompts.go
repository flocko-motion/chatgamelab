package genre

import (
	"fmt"
	"maps"
	"sort"
	"strings"
	"text/template"
)

// Prompts are the prompts a genre's mechanics need, keyed by name.
//
// Two authors write the text a session runs on, and they are not the same
// person. A game designer writes what a particular game is about — the
// scenario — and those arrive in the spec. The mechanics designer writes how a
// genre works at all, and those live here, in the genre's own Go file, because
// a genre is code.
//
// They are a named map rather than string constants for three reasons: a view
// can show what a session is actually running on, which for a platform that
// teaches how AI works is the subject rather than a debug aid; a spec can
// replace one by name without a new build; and a prompt nobody can see is a
// prompt nobody can review.
type Prompts map[string]string

// Resolve applies a spec's overrides to a genre's defaults.
//
// An unknown name is an error rather than a no-op. Overriding by name is
// untyped by construction, so a misspelling would otherwise be silent — the
// session would run on the default while its author believed it was running on
// something else, which is the worst of both.
func Resolve(defaults Prompts, overrides map[string]string) (Prompts, error) {
	resolved := maps.Clone(defaults)
	if resolved == nil {
		resolved = Prompts{}
	}

	var unknown []string
	for name, text := range overrides {
		if _, known := resolved[name]; !known {
			unknown = append(unknown, name)
			continue
		}
		resolved[name] = text
	}

	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("no such prompt: %s (this genre has %s)",
			strings.Join(unknown, ", "), strings.Join(sortedNames(defaults), ", "))
	}
	return resolved, nil
}

func sortedNames(p Prompts) []string {
	names := make([]string, 0, len(p))
	for name := range p {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// voiceClause says how a voice sounds, in the designer's words, labelled as
// theirs; empty when they said nothing. lead names what it is for.
func voiceClause(style, lead string) string {
	style = strings.TrimSpace(style)
	if style == "" {
		return ""
	}
	return authorLead(lead) + style
}

// authorLead introduces what the game's author wrote, labelled as theirs, so
// the model keeps it apart from the platform's rules.
func authorLead(lead string) string { return lead + " (set by the game author): " }

// promptData fills the templates of a genre's prompts; what a genre has no
// use for stays empty.
type promptData struct {
	// Text is the length and style the game tells in, for ByLength and ByStyle.
	Text Text
	// Language names the player's language in itself, such as "Deutsch";
	// empty leaves the language to the model.
	Language string
	// InputExample is an action as Adventure's Outline receives it, with the
	// game's status fields.
	InputExample string
	// Status says whether the game has status fields.
	Status bool
	// Dice are the opening's random values, comma separated; empty leaves
	// them out.
	Dice string
}

// Simple is whether the session's language style is the simple one.
func (d promptData) Simple() bool { return d.Text.Style == StyleSimple }

// ByLength is the wording for the session's text length.
func (d promptData) ByLength(short, normal, long string) string {
	switch d.Text.Length {
	case LengthShort:
		return short
	case LengthLong:
		return long
	}
	return normal
}

// ByStyle is the wording for the session's language style; the normal style
// has none.
func (d promptData) ByStyle(simple, literary string) string {
	switch d.Text.Style {
	case StyleSimple:
		return simple
	case StyleLiterary:
		return literary
	}
	return ""
}

// renderPrompts fills each prompt's template. A template that does not parse
// or does not run is an error naming the prompt, as an override may carry it.
func renderPrompts(prompts Prompts, data promptData) (Prompts, error) {
	rendered := Prompts{}
	for name, text := range prompts {
		tmpl, err := template.New(name).Option("missingkey=error").Parse(text)
		if err != nil {
			return nil, fmt.Errorf("prompt %s: %w", name, err)
		}
		var b strings.Builder
		if err := tmpl.Execute(&b, data); err != nil {
			return nil, fmt.Errorf("prompt %s: %w", name, err)
		}
		rendered[name] = b.String()
	}
	return rendered, nil
}

// promptSource is what a session's prompts are filled from, again whenever
// the text length or style changes: the genre's templates, the same with the
// spec's overrides and the edits during play, and the data.
type promptSource struct {
	genre   Prompts
	session Prompts
	data    promptData
}

func newPromptSource(genre Prompts, overrides map[string]string, data promptData) (promptSource, error) {
	session, err := Resolve(genre, overrides)
	return promptSource{genre: maps.Clone(genre), session: session, data: data}, err
}

// fill is the prompts the session runs on, and the genre's own as they would run.
func (s promptSource) fill() (prompts, defaults Prompts, err error) {
	if prompts, err = renderPrompts(s.session, s.data); err != nil {
		return nil, nil, err
	}
	defaults, err = renderPrompts(s.genre, s.data)
	return prompts, defaults, err
}
