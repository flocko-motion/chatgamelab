package blocks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"engine/internal/adapters"
	"engine/internal/ports"
)

// ToolCall is a single-shot text transformation: its role (rephrase,
// translate, condense, …) is the system prompt it is built with, and the text
// it receives is the user message.
//
// Its output is structural, so it has no switch. A failure that may pass is
// retried; one that will not, or an exhausted retry, sends the text on the
// failure output, and the block goes on with the next.
type ToolCall struct {
	failing
	name   string
	system tunable[string]
	tool   adapters.Tool

	// Backoff is the wait before each retry of a failure that may pass, so a
	// call is made len(Backoff)+1 times at most. Set before Start.
	Backoff []time.Duration

	// Schema, when set, has it answer in JSON of the schema, on its
	// structured output, whose fields wires take (Graph.ConnectField); a
	// reply that does not fit is made again. Unset, it answers in text on its
	// text output. Set before Start.
	Schema *adapters.Schema

	// Keep makes it answer once and remember: its reply survives a restart,
	// and a resumed session gets it again from memory, without a call, as a
	// game's first words are written once. Off, a resumed call answers only
	// what it is sent anew. Set before Start.
	Keep bool

	// Optional says its failure costs only texture: the game plays on
	// without its reply. The failure output need not be wired, and a failure
	// is journalled as a warning. Set before Start.
	Optional bool

	journal *ports.Journal

	// Guarded because ExportState is called while the loop runs.
	mu   sync.Mutex
	kept string

	in         ports.TextInput
	out        ports.TextBroadcast
	structured ports.TextBroadcast
	state      ports.StateBroadcast
	meter      meter
}

func NewToolCall(name string, tool adapters.Tool, system string) *ToolCall {
	// A missing adapter is a wiring mistake; it surfaces where the graph is built.
	if tool == nil {
		panic("blocks: " + name + " needs a tool adapter")
	}
	return &ToolCall{
		name:    name,
		system:  newTunable(system),
		tool:    tool,
		Backoff: []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second},
		in:      make(ports.TextInput, 16),
		meter:   meter{name: name},
	}
}

func (b *ToolCall) NodeName() string { return b.name }

func (b *ToolCall) UseJournal(j *ports.Journal) { b.journal = j }

// RequiredOutputs has the failure output, unless the call is optional.
func (b *ToolCall) RequiredOutputs() []ports.Kind {
	if b.Optional {
		return nil
	}
	return b.failing.RequiredOutputs()
}

// SetSystem changes its system message from the next call on.
func (b *ToolCall) SetSystem(system string) { b.system.set(system) }

func (b *ToolCall) TextInPort() chan<- string  { return b.in }
func (b *ToolCall) TextOutPort() <-chan string { return b.out.Subscribe() }

// StructuredOutPort carries the reply as JSON of the schema.
func (b *ToolCall) StructuredOutPort() <-chan string { return b.structured.Subscribe() }

// HasField says whether the schema has a field, for a wire to take it.
func (b *ToolCall) HasField(name string) bool { return b.Schema != nil && b.Schema.Has(name) }

// send puts a reply out where it goes: JSON on the structured output, text
// on the text output.
func (b *ToolCall) send(reply string) {
	if b.Schema != nil {
		b.structured.Send(reply)
		return
	}
	b.out.Send(reply)
}
func (b *ToolCall) RequiredInputs() []ports.Kind { return []ports.Kind{ports.KindText} }

// UsageOutPort reports what the calls have cost.
func (b *ToolCall) UsageOutPort() <-chan ports.Usage { return b.meter.usage.Subscribe() }

// StateOutPort reports what this block is doing, with the provider's reason
// after a failed call.
func (b *ToolCall) StateOutPort() <-chan ports.State { return b.state.Subscribe() }

func (b *ToolCall) Start(ctx context.Context) {
	go func() {
		defer func() {
			b.out.Close()
			b.structured.Close()
			b.failure.Close()
			b.state.Close()
			b.meter.usage.Close()
		}()

		b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady})

		// A reply kept from before a restart is given again, with the cycle a
		// gate counts, as nothing will ask anew.
		// Nothing runs, so it says it was done before rather than work.
		if kept := b.keptReply(); kept != "" {
			b.send(kept)
			b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady, Done: true})
		}

		for {
			select {
			case <-ctx.Done():
				return
			case text, open := <-b.in:
				if !open {
					return
				}

				// Asked again once it has answered, a kept call answers the
				// same, from memory, without showing work.
				if kept := b.keptReply(); kept != "" {
					b.send(kept)
					continue
				}
				b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseWorking})
				reply, err := b.query(ctx, text)
				if ctx.Err() != nil {
					return
				}
				if err != nil {
					if b.Optional {
						b.journal.Warn(b.name, "failed", err.Error()+"; the game plays on without it")
					}
					b.fail(&b.state, b.name, text, err)
					continue
				}
				b.keep(reply)
				b.send(reply)
				b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady})
			}
		}
	}()
}

// ask makes one call: in text, or in JSON of the schema, tidied and checked.
func (b *ToolCall) ask(ctx context.Context, text string) (string, adapters.Usage, error) {
	if b.Schema == nil {
		return b.tool.Query(ctx, b.system.get(), text)
	}
	structured, ok := b.tool.(adapters.SchemaTool)
	if !ok {
		return "", adapters.Usage{}, errors.New(b.name + ": its tool answers only in text, and it has a schema")
	}
	reply, used, err := structured.QuerySchema(ctx, b.system.get(), text, *b.Schema)
	if err != nil {
		return "", used, err
	}
	fields, err := b.Schema.Check(adapters.JSONObject(reply))
	if err != nil {
		return "", used, adapters.BadReply(b.name, err.Error())
	}
	// The fields as the schema has them, without what the reply added.
	fitted, err := json.Marshal(fields)
	if err != nil {
		return "", used, err
	}
	return string(fitted), used, nil
}

// keptReply is the reply kept, "" when it keeps none.
func (b *ToolCall) keptReply() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kept
}

func (b *ToolCall) keep(reply string) {
	if !b.Keep {
		return
	}
	b.mu.Lock()
	b.kept = reply
	b.mu.Unlock()
}

// ExportState is the reply kept, for a restart; "" when it keeps none.
func (b *ToolCall) ExportState() string {
	if !b.Keep {
		return ""
	}
	return b.keptReply()
}

// RestoreState takes the reply kept before a restart back.
func (b *ToolCall) RestoreState(s string) {
	if !b.Keep {
		return
	}
	b.mu.Lock()
	b.kept = s
	b.mu.Unlock()
}

// query asks the tool, retrying a failure that may pass after each backoff,
// and a reply that does not fit the schema.
func (b *ToolCall) query(ctx context.Context, text string) (string, error) {
	return askWithBackoff(ctx, b.Backoff, &b.meter, func(ctx context.Context) (string, adapters.Usage, error) {
		return b.ask(ctx, text)
	})
}

// askWithBackoff makes a call, and makes it again after each backoff while
// its failure may pass or its reply could not be used; every attempt is
// billed on the meter. It gives up when the backoffs or the context run out;
// a last reply that could not be used stays a bad reply, as the provider did
// answer.
func askWithBackoff(ctx context.Context, backoff []time.Duration, m *meter, ask func(context.Context) (string, adapters.Usage, error)) (string, error) {
	for attempt := 0; ; attempt++ {
		reply, used, err := ask(ctx)
		m.bill(used)
		if err == nil {
			return reply, nil
		}
		if !errors.Is(err, adapters.ErrTransient) && !errors.Is(err, adapters.ErrBadReply) {
			return "", err
		}
		if attempt == len(backoff) {
			if errors.Is(err, adapters.ErrBadReply) {
				return "", fmt.Errorf("%d attempts, the last: %w", attempt+1, err)
			}
			return "", errExhausted{err}
		}
		if !sleep(ctx, backoff[attempt]) {
			return "", ctx.Err()
		}
	}
}

// failing is a block's failure output: each call that failed for good, with
// the input it was given. The completeness check refuses it unwired.
type failing struct{ failure ports.FailureBroadcast }

// FailureOutPort carries each call that failed for good.
func (f *failing) FailureOutPort() <-chan ports.Failure { return f.failure.Subscribe() }

// RequiredOutputs has the failure output: what a failure leads to is the
// genre's to say.
func (f *failing) RequiredOutputs() []ports.Kind { return []ports.Kind{ports.KindFailure} }

// fail sends the failure, then reports the block ready again with the
// provider's reason.
func (f *failing) fail(state *ports.StateBroadcast, name, input string, err error) {
	why := reason(err)
	f.failure.Send(ports.Failure{Node: name, Input: input, Reason: why, Message: err.Error()})
	state.Send(ports.State{Node: name, Phase: ports.PhaseReady, Reason: why, Message: err.Error()})
}

// errExhausted is a failure that might have passed, still there after the
// last attempt: the provider is unreachable.
type errExhausted struct{ error }

func (e errExhausted) Unwrap() error { return e.error }

func reason(err error) string {
	var exhausted errExhausted
	switch {
	case errors.As(err, &exhausted):
		return ports.ReasonUnreachable
	case errors.Is(err, adapters.ErrBadReply):
		return ports.ReasonBadReply
	case errors.Is(err, adapters.ErrKeyRejected):
		return ports.ReasonKeyRejected
	case errors.Is(err, errNothingHeard):
		return ports.ReasonNothingHeard
	}
	return ports.ReasonFailed
}

// sleep waits d, and reports false if the context ended first.
func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
