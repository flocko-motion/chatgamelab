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
