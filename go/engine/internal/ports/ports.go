// Package ports defines the typed edges a genre's wiring is built from.
// Ports are keyed to a data type, so one block type can serve many roles.
package ports

import (
	"context"
	"strings"
	"time"
)

type (
	AudioChunk []byte
	PropMap    map[string]string
	// ImageData is a picture, and the name of the text it was made for: the
	// name that text's utterance opens with (Opening). Empty when it belongs to
	// none, as a game's standing picture does.
	ImageData struct {
		Bytes []byte
		Name  string
	}
	// Injection is text put into a live conversation from the side. Its kind
	// says how the model takes it.
	Injection struct {
		Kind InjectionKind
		Text string
		// To is the seat it is meant for where several conversations share
		// one observer; empty reaches every one.
		To string
		// Request is the character's request it answers, by id; empty, it
		// answers none.
		Request string
	}
	InjectionKind string
	// Request is the character of a live conversation asking for help. It
	// carries no question: what is needed is in the transcript. It is sent
	// again once settled, with the answer the character got and who gave it.
	Request struct {
		ID     string
		At     time.Time
		By     Answerer
		Answer string
		Waited time.Duration
	}
	Answerer string
	// Fragment is a piece of a live conversation's transcript: who said it,
	// what, and when. StartMs and EndMs are the provider's, from the
	// conversation's start, zero where it gives none; At is when it arrived.
	Fragment struct {
		Speaker string
		Text    string
		StartMs int64
		EndMs   int64
		At      time.Time
	}
	// Piece is streamed text: a reply arriving piece by piece. A type of its
	// own, so a block taking whole text is never wired to a stream.
	Piece string
)

// The stream's markers. A reply ends with PieceClose; PieceDiscard drops the
// reply still open, as when a broken stream is retried; a piece starting with
// PieceReplace replaces the open reply's text with the rest of the piece, as
// when a reply is cleaned up after it streamed; a piece starting with PieceOpen
// carries the name of the reply that follows, for what is made for that reply
// elsewhere, such as its picture.
const (
	PieceClose Piece = ""
	// PieceDiscard is ASCII CAN, "cancel", which no model writes.
	PieceDiscard Piece = "\x18"
	// PieceReplace is ASCII SUB, "substitute", which no model writes.
	PieceReplace Piece = "\x1a"
	// PieceOpen is ASCII STX, "start of text", which no model writes.
	PieceOpen Piece = "\x02"
)

// The kinds of injection, after what a live model does with each.
const (
	// InjectDirection is an instruction the model follows; it may interrupt.
	InjectDirection InjectionKind = "direction"
	// InjectBackground is knowledge the model may use, without saying it now.
	InjectBackground InjectionKind = "background"
	// InjectSpeech is something the model says aloud, in its own words.
	InjectSpeech InjectionKind = "speech"
)

// Who answered a request; empty while it is open.
const (
	AnsweredByObserver Answerer = "observer"
	// AnsweredByFallback is the live block itself, with no answer in time.
	AnsweredByFallback Answerer = "fallback"
	// AnsweredByNobody is a conversation that ended first.
	AnsweredByNobody Answerer = "nobody"
)

// InjectionKinds lists every kind, in the order a client offers them.
var InjectionKinds = []InjectionKind{InjectDirection, InjectBackground, InjectSpeech}

// AudioDiscard is the audio stream's one marker, an empty chunk: it drops the
// spoken reply still playing and queued, as when a broken stream is retried.
var AudioDiscard = AudioChunk{}

// Discard reports whether the chunk is AudioDiscard.
func (c AudioChunk) Discard() bool { return len(c) == 0 }

// Replacement is the piece that replaces the open reply's text with text.
func Replacement(text string) Piece { return PieceReplace + Piece(text) }

// Opening is the piece that names the reply that follows it.
func Opening(name string) Piece { return PieceOpen + Piece(name) }

// Opens says whether the piece is an Opening, and the name it gives.
func (p Piece) Opens() (name string, opens bool) {
	return strings.CutPrefix(string(p), string(PieceOpen))
}

// Source ports hand out a fresh channel per call: consumers sharing one would steal from each other.
// SecondaryTextOut exists because a struct satisfies an interface once; split a block needing a third.
type (
	AudioOut         interface{ AudioOutPort() <-chan AudioChunk }
	TextOut          interface{ TextOutPort() <-chan string }
	SecondaryTextOut interface{ SecondaryTextOutPort() <-chan string }
	ImageOut         interface{ ImageOutPort() <-chan ImageData }
	PropsOut         interface{ PropsOutPort() <-chan PropMap }
	StreamOut        interface{ StreamOutPort() <-chan Piece }
	InjectionOut     interface{ InjectionOutPort() <-chan Injection }
	RequestOut       interface{ RequestOutPort() <-chan Request }
	TranscriptOut    interface{ TranscriptOutPort() <-chan Fragment }
	// PlayerLinesOut is the player's words in a spoken conversation, as they
	// are understood: streamed text, each line closed.
	PlayerLinesOut interface{ PlayerLinesOutPort() <-chan Piece }
	// StructuredOut is a reply as JSON of a schema; a wire takes one of its
	// fields (Graph.ConnectField), which HasField says the schema has.
	StructuredOut interface {
		StructuredOutPort() <-chan string
		HasField(name string) bool
	}
	// FailureOut carries a block's call that failed for good; its normal
	// outputs then carry nothing.
	FailureOut interface{ FailureOutPort() <-chan Failure }
)

// Phase is what a block is doing; a block reports its initial phase, then only changes.
type Phase string

const (
	PhaseReady   Phase = "ready"
	PhaseWorking Phase = "working"
)

// Reasons a block's call failed, named as the session's problems are. A
// failure is the block's: what happens next is its failure edge's.
const (
	ReasonKeyRejected = "key_rejected"
	ReasonUnreachable = "unreachable"
	// ReasonBadReply: every attempt answered something the block could not use.
	ReasonBadReply = "bad_reply"
	// ReasonNothingHeard: the model heard no words in the player's speech.
	ReasonNothingHeard = "nothing_heard"
	ReasonFailed       = "failed"
)

// State is a block reporting on itself, named so a gate can tell reporters apart.
type State struct {
	Node  string `json:"node"`
	Phase Phase  `json:"phase"`
	// Reason and Message are set with the PhaseReady that follows a call that
	// failed for good: the provider's reason, kept for the graph view.
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
	// Done, with PhaseReady, is a block whose work was done before, as a
	// resumed session finds it: it counts to a gate as a finished cycle, and
	// nothing shows it working, as nothing ran.
	Done bool `json:"done,omitempty"`
}

// Failure is a block's call that failed for good: the input it was given,
// and the provider's reason, named as State's.
type Failure struct {
	Node    string `json:"node"`
	Input   string `json:"input,omitempty"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

// Failed says the report follows a call that failed for good.
func (s State) Failed() bool { return s.Reason != "" }

type StateOut interface{ StateOutPort() <-chan State }

// Usage is a block's cumulative spend for the session: totals, so a dropped event costs
// accuracy only for an instant and a late subscriber sees the whole session.
type Usage struct {
	Node              string `json:"node"`
	Model             string `json:"model"`
	InputTokens       int64  `json:"inputTokens,omitempty"`
	CachedInputTokens int64  `json:"cachedInputTokens,omitempty"`
	OutputTokens      int64  `json:"outputTokens,omitempty"`
	// The audio tokens are a speaking model's audio, billed apart from text.
	AudioInputTokens       int64   `json:"audioInputTokens,omitempty"`
	CachedAudioInputTokens int64   `json:"cachedAudioInputTokens,omitempty"`
	AudioOutputTokens      int64   `json:"audioOutputTokens,omitempty"`
	AudioSeconds           float64 `json:"audioSeconds,omitempty"`
	Images                 int64   `json:"images,omitempty"`
}

type UsageOut interface{ UsageOutPort() <-chan Usage }
type StateIn interface{ StateInPort() chan<- State }

type (
	AudioIn  interface{ AudioInPort() chan<- AudioChunk }
	TextIn   interface{ TextInPort() chan<- string }
	ImageIn  interface{ ImageInPort() chan<- ImageData }
	PropsIn  interface{ PropsInPort() chan<- PropMap }
	StreamIn interface{ StreamInPort() chan<- Piece }
	// InjectionIn takes text put into a live conversation from the side.
	InjectionIn interface{ InjectionInPort() chan<- Injection }
	// RequestIn takes the requests of a live conversation's character.
	RequestIn interface{ RequestInPort() chan<- Request }
	// TranscriptIn takes a live conversation's transcript, both speakers.
	TranscriptIn interface{ TranscriptInPort() chan<- Fragment }
	// SecondaryTextIn is a block's second text input, apart from its first.
	SecondaryTextIn interface{ SecondaryTextInPort() chan<- string }
	// VoiceIn takes the voice a conversation speaks in, by id.
	VoiceIn interface{ VoiceInPort() chan<- string }
	// FallbackVoiceIn takes the voice a conversation speaks in when its own
	// is refused, by name.
	FallbackVoiceIn interface{ FallbackVoiceInPort() chan<- string }
	// OpeningIn takes the cue that opens the game, apart from the turns.
	OpeningIn interface{ OpeningInPort() chan<- string }
	// PlayerTextIn takes what the player typed into a conversation that is
	// otherwise spoken, apart from the instructions on its text input.
	PlayerTextIn interface{ PlayerTextInPort() chan<- string }
	// FailureIn takes failures whole, as a sink that reports them does.
	FailureIn interface{ FailureInPort() chan<- Failure }
)

type Kind int

const (
	KindAudio Kind = iota
	KindText
	KindImage
	KindProps
	KindState
	KindStream
	// KindFailure is a failure edge, drawn apart from the normal flow.
	KindFailure
	KindInjection
	// KindSetting is a game setting reaching the block that reads it: drawn,
	// not carried, as the block holds the value from the start.
	KindSetting
	KindTranscript
	// KindRequest is a live conversation's character asking for help.
	KindRequest
)

func (k Kind) String() string {
	switch k {
	case KindAudio:
		return "audio"
	case KindText:
		return "text"
	case KindImage:
		return "image"
	case KindProps:
		return "props"
	case KindState:
		return "state"
	case KindStream:
		return "stream"
	case KindFailure:
		return "failure"
	case KindInjection:
		return "injection"
	case KindSetting:
		return "setting"
	case KindTranscript:
		return "transcript"
	case KindRequest:
		return "request"
	}
	return "unknown"
}

// Sink is an output block whose arrivals become one stream on the session's event stream.
type Sink interface {
	Named
	Stream() string
	Arrivals() chan string
}

// InputMode is how a player supplies input, which picks the client's control (mute toggle vs hold button).
type InputMode string

const (
	InputText            InputMode = "text"
	InputAudioFullDuplex InputMode = "audio-full-duplex"
	InputAudioPushToTalk InputMode = "audio-push-to-talk"
)

// Imagery says how many pictures a genre makes, which decides where a client places them.
type Imagery string

const (
	ImageryNone Imagery = ""
	// ImageryStanding is the character being spoken to, held in view for the whole session.
	ImageryStanding Imagery = "standing"
	ImageryPerTurn  Imagery = "per-turn"
)

// DisplayOption is a choice a genre offers in how a client shows its game. It
// changes nothing in the game, so the engine only names it: the client offers
// the values, keeps the player's pick and draws it.
type DisplayOption struct {
	Name string `json:"name"`
	// Values are what it can be set to; the first is the default.
	Values []string `json:"values"`
}

// Switchable is a block whose work a session toggle turns off and on during play.
type Switchable interface{ SetActive(on bool) }

// Named lets a block report itself in graph errors and traces; otherwise its Go type name is used.
type Named interface{ NodeName() string }

// RequiresInputs lists the kinds a block cannot run without, for graph validation.
type RequiresInputs interface{ RequiredInputs() []Kind }

// RequiresOutputs lists the kinds something must consume, so a character nobody can hear fails validation.
type RequiresOutputs interface{ RequiredOutputs() []Kind }

// GameSetting is a node that stands for a field of the game, as its author
// set it in the editor: drawn as an input above the block that reads it, never
// as a block, as it processes nothing. Field names the field; empty: the
// node's name says what it holds.
type GameSetting interface{ SettingField() string }

// PlayerInput is a node the player feeds, such as the microphone: drawn as
// where the story starts. A node with no input that is no PlayerInput is a
// block like any other, such as one showing a picture that already exists.
type PlayerInput interface{ PlayerInput() }

// Origin is a block that starts its work itself, as a source does, though
// answers flow back into it; the completeness check walks from it.
type Origin interface{ Origin() }

// Starter is implemented by blocks that run their own loop.
type Starter interface{ Start(ctx context.Context) }

// Resumable blocks hold opaque provider-side state that must survive a restart.
// Both methods run while the block's own loop keeps going, so guard what they touch.
type Resumable interface {
	ExportState() string
	RestoreState(string)
}

// Gatekeeper waits for each feeding block to go working then ready before play begins.
// A gating block must complete that cycle even when it has nothing to do, or the gate never opens.
type Gatekeeper interface {
	ExpectReporters(n int)
}

// Releasable is a node held until released; with no release edge it is never held, so it cannot deadlock.
type Releasable interface {
	ExpectReleases(n int)
}
