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

// TextChange is what a player asks to change of it: nil leaves a part as it
// is, empty ends their choice for it.
type TextChange = genre.TextChange

// NormalText is what holds where nobody set anything.
func NormalText() Text { return Text{Length: LengthNormal, Style: StyleNormal} }

// SessionText is a session's text length and style: what the player chose,
// and what holds where they chose nothing.
type SessionText struct {
	Own     Text `json:"own"`
	Default Text `json:"default"`
}

// text is the length and style the session tells in, both set.
func (spec SessionSpec) text() Text { return spec.Text.Or(spec.fallbackText()) }

// fallbackText is what holds where the player chose nothing, both set.
func (spec SessionSpec) fallbackText() Text { return spec.TextDefault.Or(NormalText()) }

// Text is the session's text length and style, as it stands.
func (s *Session) Text() SessionText {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.textView()
}

// textView is Text. Called with mu held.
func (s *Session) textView() SessionText {
	return SessionText{Own: s.spec.Text, Default: s.spec.fallbackText()}
}

// SetText changes the player's choice of text length and style during play:
// the blocks take it from their next call, and what was told stays. It is
// stored with the spec, so a resumed session keeps it.
func (s *Session) SetText(ch TextChange) (SessionText, error) {
	if err := (Text{}).With(ch).Check(); err != nil {
		return SessionText{}, err
	}
	s.textMu.Lock()
	defer s.textMu.Unlock()
	s.mu.Lock()
	next := s.spec
	s.mu.Unlock()
	next.Text = next.Text.With(ch)
	if err := s.wiring.SetText(next.text()); err != nil {
		return SessionText{}, err
	}
	s.mu.Lock()
	s.spec.Text = next.Text
	view := s.textView()
	s.mu.Unlock()
	s.checkpoint()
	return view, nil
}
