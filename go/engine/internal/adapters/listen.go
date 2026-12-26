package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Listener hears what passes between the blocks and the models, at the slots
// every call goes through: each prompt before it is sent, each reply once it
// is in. The context is the calling block's. It must not wait.
type Listener func(ctx context.Context, m ModelMessage)

// ModelMessage is one prompt or one reply, whole.
type ModelMessage struct {
	// Task is what the model is for: a model type, or TaskVoice.
	Task string
	// Reply says the model sent it; otherwise the block did.
	Reply bool
	// Model is the replying model's name, empty when unknown.
	Model string
	// Began is when a reply's call was made.
	Began time.Time
	Parts []Part
	// Err is why a call brought no reply.
	Err error
}

// Part is one labelled piece of a prompt or reply.
type Part struct {
	Label string `json:"label,omitempty"`
	Text  string `json:"text"`
}

// The labels of a prompt's parts.
const (
	PartSystem      = "system"
	PartGuardrail   = "guardrail"
	PartSummary     = "summary"
	PartTranscript  = "transcript"
	PartConstraints = "constraints"
	PartSchema      = "reply schema"
	PartInput       = "input"
	PartVoice       = "voice"
	PartInstruction = "instruction"
	PartBackground  = "background"
	PartSpeech      = "speech"
	PartContinues   = "continues"
)

func (l Listener) prompt(ctx context.Context, task string, parts ...Part) {
	if l == nil {
		return
	}
	var filled []Part
	for _, p := range parts {
		if p.Text != "" {
			filled = append(filled, p)
		}
	}
	l(ctx, ModelMessage{Task: task, Parts: filled})
}

func (l Listener) reply(ctx context.Context, task string, began time.Time, model, text string, err error) {
	if l == nil {
		return
	}
	m := ModelMessage{Task: task, Reply: true, Model: model, Began: began, Err: err}
	if err == nil {
		m.Parts = []Part{{Text: text}}
	}
	l(ctx, m)
}

// threadPrompt is what a call sends. A continued thread holds its System
// Message and what was said, so only a fresh one is sent them.
func threadPrompt(turn ThreadTurn, whole bool) []Part {
	var parts []Part
	if whole {
		var said strings.Builder
		for _, e := range turn.Transcript {
			if e.Constraints != "" {
				fmt.Fprintf(&said, "[constraints] %s\n", e.Constraints)
			}
			fmt.Fprintf(&said, "[input] %s\n[reply] %s\n", e.Input, e.Reply)
		}
		parts = append(parts, Part{PartSystem, turn.System}, Part{PartSummary, turn.Summary}, Part{PartTranscript, said.String()})
	}
	return append(parts, Part{PartConstraints, turn.Constraints}, schemaPart(turn.Schema), Part{PartInput, turn.Input})
}

func schemaPart(schema *Schema) Part {
	if schema == nil {
		return Part{}
	}
	body, _ := json.Marshal(schema.Body)
	return Part{PartSchema, string(body)}
}

// livePrompt is what a conversation opens with. A fork inherits everything
// from the one it goes on from.
func livePrompt(cfg LiveConfig, whole bool) []Part {
	if !whole {
		return []Part{{PartContinues, "the conversation before, as the provider keeps it"}}
	}
	var said strings.Builder
	for _, u := range cfg.History {
		who := "character"
		if u.Speaker == SpeakerPlayer {
			who = "player"
		}
		fmt.Fprintf(&said, "[%s] %s\n", who, u.Text)
	}
	return []Part{{PartSystem, cfg.Scenario}, {PartGuardrail, cfg.Guardrail}, {PartVoice, cfg.Voice}, {PartTranscript, said.String()}}
}

// listeningConn is a conversation whose instructions are heard on the way in;
// what is said in it crosses the wires.
type listeningConn struct {
	LiveConn
	listen Listener
}

func (c listeningConn) Instruct(ctx context.Context, text string) error {
	c.listen.prompt(ctx, string(ModelLive), Part{PartInstruction, text})
	return c.LiveConn.Instruct(ctx, text)
}

func (c listeningConn) Inform(ctx context.Context, text string) error {
	c.listen.prompt(ctx, string(ModelLive), Part{PartBackground, text})
	return c.LiveConn.Inform(ctx, text)
}

func (c listeningConn) SayAloud(ctx context.Context, text string) error {
	c.listen.prompt(ctx, string(ModelLive), Part{PartSpeech, text})
	return c.LiveConn.SayAloud(ctx, text)
}

// TaskVoice is the task of the model that makes a voice, which is no model
// type, as no tier lists one.
const TaskVoice = "voice"

// listeningVoices is a voice maker whose descriptions are heard.
type listeningVoices struct {
	Voices
	listen Listener
}

func (v listeningVoices) Create(ctx context.Context, name, description string) (string, error) {
	v.listen.prompt(ctx, TaskVoice, Part{PartInput, description})
	began := time.Now()
	id, err := v.Voices.Create(ctx, name, description)
	v.listen.reply(ctx, TaskVoice, began, "", id, err)
	return id, err
}
