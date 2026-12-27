package genre

import (
	"fmt"
	"slices"
)

// TextLength is how much a game tells at a time.
type TextLength string

const (
	LengthShort  TextLength = "short"
	LengthNormal TextLength = "normal"
	LengthLong   TextLength = "long"
)

// TextStyle is the language style a game tells in, on top of the scenario's
// own style.
type TextStyle string

const (
	StyleSimple   TextStyle = "simple"
	StyleNormal   TextStyle = "normal"
	StyleLiterary TextStyle = "literary"
)

// Text is a length and a style, each set on its own; empty is not set.
type Text struct {
	Length TextLength `json:"length,omitempty"`
	Style  TextStyle  `json:"style,omitempty"`
}

// Or is the text with fallback's length and style where it sets none.
func (t Text) Or(fallback Text) Text {
	if t.Length == "" {
		t.Length = fallback.Length
	}
	if t.Style == "" {
		t.Style = fallback.Style
	}
	return t
}

// Known is the text without a length or a style there is none of.
func (t Text) Known() Text {
	if (Text{Length: t.Length}).Check() != nil {
		t.Length = ""
	}
	if (Text{Style: t.Style}).Check() != nil {
		t.Style = ""
	}
	return t
}

// Check refuses a length or a style there is none of; not set is fine.
func (t Text) Check() error {
	if !slices.Contains([]TextLength{"", LengthShort, LengthNormal, LengthLong}, t.Length) {
		return fmt.Errorf("unknown text length %q; known: short, normal, long", t.Length)
	}
	if !slices.Contains([]TextStyle{"", StyleSimple, StyleNormal, StyleLiterary}, t.Style) {
		return fmt.Errorf("unknown text style %q; known: simple, normal, literary", t.Style)
	}
	return nil
}

// TextChange is what a player asks to change of a text's length and style;
// nil leaves a part as it is, empty ends the choice for it.
type TextChange struct {
	Length *TextLength `json:"length,omitempty"`
	Style  *TextStyle  `json:"style,omitempty"`
}

// With is the text after a change.
func (t Text) With(ch TextChange) Text {
	if ch.Length != nil {
		t.Length = *ch.Length
	}
	if ch.Style != nil {
		t.Style = *ch.Style
	}
	return t
}

// The language styles as the prompts ask for them, after a lead such as
// "Write in ", and in short where a call repeats them.
const (
	simpleStyle = "simple language: short sentences, everyday words, one idea per sentence. " +
		"Explain a special term when it first appears."
	literaryStyle = "a rich literary voice drawn from the scenario: wide vocabulary, vivid imagery, varied rhythm."

	simpleReminder   = "simple language: short sentences, everyday words."
	literaryReminder = "a rich literary voice: wide vocabulary, vivid imagery."
)

// styleLine is the part of a prompt's template that asks for the language
// style, between before and after; the normal style leaves all of it out.
func styleLine(before, lead, after string) string {
	return styleTemplate(before, lead+simpleStyle, lead+literaryStyle, after)
}

// telling words the length and the style for a prompt that goes with every
// call, each under a label of its own. The normal style is named as well: a
// conversation that was simple or literary before still holds that prompt.
func telling(short, normal, long, lead string) string {
	return `[Length] {{.ByLength "` + short + `" "` + normal + `" "` + long + `"}}. [Language level] ` +
		`{{with .ByStyle "` + lead + simpleReminder + `" "` + lead + literaryReminder + `"}}{{.}}{{else}}` +
		lead + `the scenario's own style.{{end}}`
}

// newestTelling follows telling where a conversation may hold earlier ones.
const newestTelling = " Ignore every earlier [Length] and [Language level]: only these hold now."

func styleTemplate(before, simple, literary, after string) string {
	return `{{with .ByStyle "` + simple + `" "` + literary + `"}}` + before + `{{.}}` + after + `{{end}}`
}

// textDirection words a changed length and style for a live conversation
// under way, whose instructions are fixed when it opens. lengths says how
// much a character speaks at a time, by length.
func textDirection(lengths map[TextLength]string) func(before, now Text) string {
	return func(before, now Text) string {
		direction := "From now on:"
		if now.Length != before.Length {
			direction += " Speak " + lengths[now.Length] + " at a time."
		}
		if now.Style != before.Style {
			switch now.Style {
			case StyleSimple:
				direction += " Speak in " + simpleStyle
			case StyleLiterary:
				direction += " Speak in " + literaryStyle
			default:
				direction += " Speak in the scenario's own style."
			}
		}
		return direction
	}
}
