package engine

import (
	"errors"

	"engine/internal/genre"
)

// Problem names why a session cannot start or go on, so the playback-engine
// can tell the player in its own words.
type Problem string

const (
	// ProblemNoKey: no key is available for the game.
	ProblemNoKey Problem = "no_key"
	// ProblemGenre: the available key cannot run the game's genre.
	ProblemGenre Problem = "genre"
	// ProblemNoPlays: the share has no plays left.
	ProblemNoPlays Problem = "no_plays"
	// ProblemKeyRejected: the provider refuses the key.
	ProblemKeyRejected Problem = "key_rejected"
	// ProblemUnreachable: the provider does not answer.
	ProblemUnreachable Problem = "unreachable"
	// ProblemNoCredit: the provider takes the key, but the account behind it
	// has no credit left; nothing runs until it is topped up.
	ProblemNoCredit Problem = "no_credit"
	// ProblemStale: the session was stored by another engine version, or its
	// wiring changed, and can no longer be resumed.
	ProblemStale Problem = "stale"
	// ProblemUnknown: there is no such session.
	ProblemUnknown Problem = "unknown"
	// ProblemDenied: whoever asked may not play this.
	ProblemDenied Problem = "denied"
	// ProblemPaused: the workshop it belongs to is paused; it goes on once
	// the workshop does.
	ProblemPaused Problem = "paused"
	// ProblemFailed: anything else.
	ProblemFailed Problem = "failed"
	// ProblemOver: the game is over; it is read back, never played on.
	ProblemOver Problem = "over"
	// ProblemHostRefused: the website the game is embedded in did not let
	// it start: it said no, or did not answer.
	ProblemHostRefused Problem = "host_refused"
	// ProblemChooseMode: the game's genre plays live or in rounds on the
	// offers at hand, and the player is to choose; asked again with a mode,
	// it starts.
	ProblemChooseMode Problem = "choose_mode"
)

// Problems is every problem, the source of the generated TypeScript union.
func Problems() []Problem {
	return []Problem{
		ProblemNoKey, ProblemGenre, ProblemNoPlays, ProblemKeyRejected, ProblemUnreachable,
		ProblemNoCredit, ProblemStale, ProblemUnknown, ProblemDenied, ProblemPaused, ProblemFailed,
		ProblemOver, ProblemHostRefused, ProblemChooseMode,
	}
}

// ErrorCode names an error the game goes on after, the value of an `error`
// event, so the playback-engine can tell the player in its own words.
type ErrorCode string

const (
	// ErrorTurnFailed: a call of the player's turn failed, so the turn was
	// dropped; the player may send their line again.
	ErrorTurnFailed ErrorCode = genre.CodeTurnFailed
	// ErrorImageFailed: a picture could not be made; the turn stands.
	ErrorImageFailed ErrorCode = genre.CodeImageFailed
	// ErrorVoiceFailed: nothing came through of what the player said; they
	// speak again or type.
	ErrorVoiceFailed ErrorCode = genre.CodeVoiceFailed
	// ErrorFeaturesReduced: what pays for the session no longer allows a
	// feature the player had, such as images or audio; the game goes on
	// without it. It says nothing of why.
	ErrorFeaturesReduced ErrorCode = "features_reduced"
	// ErrorEquipFailed: the settled offer's models could not be put to use,
	// which no valid offer leads to. Its text is the error, a detail the
	// player reads after a lead in their language.
	ErrorEquipFailed ErrorCode = "equip_failed"
	// ErrorTierLowered: what pays for the session no longer allows the tier
	// it ran at, so it goes on at a lower one; its params name both, as
	// "from" and "to".
	ErrorTierLowered ErrorCode = "tier_lowered"
	// ErrorInputRefused: the session did not take a typed line, as while
	// the player has yet to choose or once the game is over. Its text is the
	// line, for the player to send again; its "reason" param is why, for
	// whoever debugs.
	ErrorInputRefused ErrorCode = "input_refused"
)

// ErrorCodes is every error code, the source of the generated TypeScript union.
func ErrorCodes() []ErrorCode {
	return []ErrorCode{ErrorTurnFailed, ErrorImageFailed, ErrorVoiceFailed, ErrorFeaturesReduced, ErrorEquipFailed, ErrorTierLowered, ErrorInputRefused}
}

// ErrorReport is an error the game goes on after, as JSON in an `error`
// event's value: the code, the text the failed block was given, and what
// else the code names, such as a tier_lowered's "from" and "to".
type ErrorReport struct {
	Code   ErrorCode         `json:"code"`
	Text   string            `json:"text"`
	Params map[string]string `json:"params,omitempty"`
}

// Refusal is an error that names its problem. It travels as JSON in a
// transport's error body and on the `problem` stream.
type Refusal struct {
	Problem Problem `json:"problem"`
	Message string  `json:"message"`
}

func (r *Refusal) Error() string {
	if r.Message == "" {
		return string(r.Problem)
	}
	return r.Message
}

// Is matches any refusal of the same problem, so errors.Is(err, ErrStale)
// holds whatever the message.
func (r *Refusal) Is(target error) bool {
	t, ok := target.(*Refusal)
	return ok && t.Problem == r.Problem
}

// Refuse makes a refusal; a platform returns one from its create function.
func Refuse(problem Problem, message string) error {
	return &Refusal{Problem: problem, Message: message}
}

// Sentinels for errors.Is; each matches every refusal of its problem.
var (
	ErrKeyRejected = &Refusal{Problem: ProblemKeyRejected}
	ErrUnreachable = &Refusal{Problem: ProblemUnreachable}
	ErrNoCredit    = &Refusal{Problem: ProblemNoCredit}
	ErrStale       = &Refusal{Problem: ProblemStale}
	ErrUnknown     = &Refusal{Problem: ProblemUnknown}
)

// RefusalOf reads an error as a refusal, ProblemFailed for any other error.
func RefusalOf(err error) *Refusal {
	var r *Refusal
	if errors.As(err, &r) {
		return &Refusal{Problem: r.Problem, Message: err.Error()}
	}
	return &Refusal{Problem: ProblemFailed, Message: err.Error()}
}
