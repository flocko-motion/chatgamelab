package engine

import "engine/internal/genre"

// TextLength is how much a game tells at a time: short, normal or long.
type TextLength = genre.TextLength

const (
	LengthShort  = genre.LengthShort
	LengthNormal = genre.LengthNormal
	LengthLong   = genre.LengthLong
)

// TextStyle is the language style a game tells in: simple, normal or literary.
type TextStyle = genre.TextStyle

const (
	StyleSimple   = genre.StyleSimple
	StyleNormal   = genre.StyleNormal
	StyleLiterary = genre.StyleLiterary
)

// Text is a text length and style, each set on its own; empty is not set.
type Text = genre.Text

// NormalText is what holds where nobody set anything.
func NormalText() Text { return Text{Length: LengthNormal, Style: StyleNormal} }
