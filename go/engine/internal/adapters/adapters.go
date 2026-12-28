// Package adapters is the seam between a block and whatever executes it; the
// SessionSpec settles model, platform and key before the graph is built.
package adapters

import (
	"context"
	"errors"
)

// EventKind is the mechanism by which something arrived; who spoke is Speaker.
type EventKind int

const (
	// EventStarted says the session is running and will accept commands.
	EventStarted EventKind = iota
	// EventConnect carries what the browser needs to open its own audio connection.
	EventConnect
	EventAudio
	EventText
	EventUsage
	EventClosed
	EventError
	// EventUnhandled is a provider event the adapter has no use for: Name is
	// its type, Text its payload, so an unwired one shows instead of vanishing.
	EventUnhandled
	// EventRequest is the character asking for help: it waits for an Assist
	// that quotes RequestID. What it needs is in the transcript.
	EventRequest
)

func (k EventKind) String() string {
	switch k {
	case EventStarted:
		return "started"
	case EventConnect:
		return "connect"
	case EventAudio:
		return "audio"
	case EventText:
		return "text"
	case EventUsage:
		return "usage"
	case EventClosed:
		return "closed"
	case EventError:
		return "error"
	case EventUnhandled:
		return "unhandled"
	case EventRequest:
		return "request"
	}
	return "unknown"
}

// Speaker says whose half of the conversation a transcript fragment belongs to.
type Speaker int

const (
	SpeakerCharacter Speaker = iota
	SpeakerPlayer
)

// LiveEvent is one thing that happened on a live conversation. StartMs and EndMs
// are the API's only ordering, so reconstruction reads them, never arrival order.
type LiveEvent struct {
	Kind    EventKind
	Speaker Speaker
	// Name is the provider's own name for an unhandled event.
	Name string
	// RequestID is what the answer to a request quotes.
	RequestID string
	Audio     []byte
	Text      string
	StartMs   int64
	EndMs     int64
	Usage     Usage
	// CloseReason "content" is the provider's safety filter, distinct from a disconnect.
	CloseReason string
	Err         error
}

// LiveConfig keeps Scenario and Guardrail apart to the wire, so designer text
// cannot reach the platform's constraint.
type LiveConfig struct {
	Voice     string
	Scenario  string
	Guardrail string

	// Offer is the browser's SDP offer; answering it creates, and bills, the session.
	Offer string

	// ResumeFrom names the conversation to fork; empty starts a fresh one.
	ResumeFrom string

	// History seeds a fresh session when no fork is possible: both speakers, oldest
	// first, from the transcript the engine keeps in process memory only.
	History []Utterance

	// Sending hears each request right before it is sent: whole when it
	// carries all of the above, else a fork, which inherits it. voice is the
	// one it asks for, the provider's default included. Nil hears nothing.
	Sending func(whole bool, voice string)

	// CarriedOn hears an error the adapter carries on after, such as a fork
	// refused before a fresh session is seeded. Nil hears nothing.
	CarriedOn func(error)
}

// ErrVoiceRefused marks a conversation that did not open because the provider
// refused the voice asked for: the caller may ask again in another.
var ErrVoiceRefused = errors.New("the provider refused the voice")

// Sends tells the listener, if there is one, that a request goes out. Every
// adapter calls it for every request, as only it knows what it sends.
func (c LiveConfig) Sends(whole bool, voice string) {
	if c.Sending != nil {
		c.Sending(whole, voice)
	}
}

// CarriesOn tells the listener, if there is one, of an error the adapter
// carries on after.
func (c LiveConfig) CarriesOn(err error) {
	if c.CarriedOn != nil {
		c.CarriedOn(err)
	}
}

// Utterance is one thing somebody said, for restoring a conversation.
type Utterance struct {
	Speaker Speaker
	Text    string
}

// LiveConn is the engine's control connection to one conversation; audio bypasses it.
type LiveConn interface {
	// ID is what a resume quotes, so whoever may resume must keep it.
	ID() string
	// Answer is the SDP answer the browser needs to complete its connection.
	Answer() string
	// Instruct appends an instruction the model follows, which may interrupt
	// its speech; re-injecting the guardrail keeps the character.
	Instruct(ctx context.Context, text string) error
	// Inform appends knowledge the model may use, without saying it now.
	Inform(ctx context.Context, text string) error
	// SayAloud appends something for the model to say, in its own words.
	SayAloud(ctx context.Context, text string) error
	// Assist answers a request of the model's, by its id, with something for
	// it to say in its own words.
	Assist(ctx context.Context, requestID, text string) error
	// Typed hands the model a line the player typed rather than said, for
	// the character to answer aloud as it would a spoken one. Speaking says
	// the character is talking just now, and is to stop for the line.
	Typed(ctx context.Context, text string, speaking bool) error
	Events() <-chan LiveEvent
	Close() error
}

// Live creates conversations.
type Live interface {
	Open(ctx context.Context, cfg LiveConfig) (LiveConn, error)
}

// Usage is what a call cost, in the units the provider bills. Tokens are
// text tokens; the Audio tokens are a speaking model's audio, in and out,
// billed at their own rate.
type Usage struct {
	Model                  string `json:"model"`
	InputTokens            int64  `json:"inputTokens,omitempty"`
	CachedInputTokens      int64  `json:"cachedInputTokens,omitempty"`
	OutputTokens           int64  `json:"outputTokens,omitempty"`
	AudioInputTokens       int64  `json:"audioInputTokens,omitempty"`
	CachedAudioInputTokens int64  `json:"cachedAudioInputTokens,omitempty"`
	AudioOutputTokens      int64  `json:"audioOutputTokens,omitempty"`
	// AudioSeconds is audio billed by its length: the time a live session is
	// open, where a silent minute costs a minute, or the length of a clip a
	// model heard.
	AudioSeconds float64 `json:"audioSeconds,omitempty"`
	Images       int64   `json:"images,omitempty"`
}

// Context is how much a call's input held, cached or not, text and audio
// alike: what it took of the model's context window.
func (u Usage) Context() int64 {
	return u.InputTokens + u.CachedInputTokens + u.AudioInputTokens + u.CachedAudioInputTokens
}

// HeardAudio says the call's input carried audio, as a Realtime session
// holds earlier spoken replies as audio.
func (u Usage) HeardAudio() bool { return u.AudioInputTokens+u.CachedAudioInputTokens > 0 }

// Add folds in another call's usage, so a block reports its running total.
func (u *Usage) Add(other Usage) {
	if other.Model != "" {
		u.Model = other.Model
	}
	u.InputTokens += other.InputTokens
	u.CachedInputTokens += other.CachedInputTokens
	u.OutputTokens += other.OutputTokens
	u.AudioInputTokens += other.AudioInputTokens
	u.CachedAudioInputTokens += other.CachedAudioInputTokens
	u.AudioOutputTokens += other.AudioOutputTokens
	u.AudioSeconds += other.AudioSeconds
	u.Images += other.Images
}

// Price is supplied by the caller: providers publish no prices through their APIs.
type Price struct {
	InputPerMTok       float64 `json:"inputPerMTok,omitempty"`
	CachedInputPerMTok float64 `json:"cachedInputPerMTok,omitempty"`
	OutputPerMTok      float64 `json:"outputPerMTok,omitempty"`
	// The audio rates price a speaking or hearing model's audio tokens.
	AudioInputPerMTok       float64 `json:"audioInputPerMTok,omitempty"`
	CachedAudioInputPerMTok float64 `json:"cachedAudioInputPerMTok,omitempty"`
	AudioOutputPerMTok      float64 `json:"audioOutputPerMTok,omitempty"`
	// AudioPerMinute prices audio billed by its length: a live session's
	// open time, or a clip a model heard.
	AudioPerMinute float64 `json:"audioPerMinute,omitempty"`
	PerImage       float64 `json:"perImage,omitempty"`
}

// Cost is an estimate; only the provider's bill is authoritative.
func (p Price) Cost(u Usage) float64 {
	const perMillion = 1_000_000
	return float64(u.InputTokens)/perMillion*p.InputPerMTok +
		float64(u.CachedInputTokens)/perMillion*p.CachedInputPerMTok +
		float64(u.OutputTokens)/perMillion*p.OutputPerMTok +
		float64(u.AudioInputTokens)/perMillion*p.AudioInputPerMTok +
		float64(u.CachedAudioInputTokens)/perMillion*p.CachedAudioInputPerMTok +
		float64(u.AudioOutputTokens)/perMillion*p.AudioOutputPerMTok +
		u.AudioSeconds/60*p.AudioPerMinute +
		float64(u.Images)*p.PerImage
}

// ImageRequest carries only the prompt; size and quality come with the tier.
type ImageRequest struct {
	Prompt string
}

// Image generates one picture.
type Image interface {
	Generate(ctx context.Context, req ImageRequest) ([]byte, Usage, error)
}

// KeyFunc yields the key per connection or request, so no adapter stores a secret.
type KeyFunc func(ctx context.Context) (string, error)

// Tool is a single-shot text transformation; the role is config.
type Tool interface {
	Query(ctx context.Context, system, user string) (string, Usage, error)
}

// Effort is how hard a model thinks before it answers; empty leaves it to
// the model.
type Effort string

// EffortLow thinks briefly: enough for a sum, soon enough for someone waiting.
const EffortLow Effort = "low"

// EffortTool is a Tool whose calls can each say how hard to think.
type EffortTool interface {
	QueryEffort(ctx context.Context, system, user string, effort Effort) (string, Usage, error)
}

// QueryEffort asks with an effort where the tool takes one, and plainly
// where it does not: effort is a wish, not a condition.
func QueryEffort(ctx context.Context, tool Tool, system, user string, effort Effort) (string, Usage, error) {
	if t, ok := tool.(EffortTool); ok && effort != "" {
		return t.QueryEffort(ctx, system, user, effort)
	}
	return tool.Query(ctx, system, user)
}

// SchemaTool is a Tool that also answers in JSON of a schema, which the
// provider holds it to in strict mode. A call with a schema needs one.
type SchemaTool interface {
	QuerySchema(ctx context.Context, system, user string, schema Schema) (string, Usage, error)
}

// ImageTool is a Tool that also looks at a picture: the user's words, then
// the picture, answered in JSON of a schema.
type ImageTool interface {
	QueryImage(ctx context.Context, system, user string, image []byte, schema Schema) (string, Usage, error)
}
