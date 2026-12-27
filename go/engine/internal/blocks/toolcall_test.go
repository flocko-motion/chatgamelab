package blocks_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// The block hands its prompt and the player's text to the tool, passes the
// reply on and bills what the call cost.
func TestToolCallPassesTheReplyOn(t *testing.T) {
	tool := &scriptedTool{reply: "The player tries to cross."}
	b, out, states, usage := startToolCall(t, tool)

	b.TextInPort() <- "I cross"

	if got := receive(t, out, "the reply"); got != "The player tries to cross." {
		t.Errorf("passed on %q", got)
	}
	if calls := tool.seen(); len(calls) != 1 || calls[0] != [2]string{"rephrase it", "I cross"} {
		t.Errorf("the tool was asked %v", calls)
	}
	used := receive(t, usage, "the usage")
	if used.Node != "rephrase" || used.Model != "fake-tool" || used.InputTokens != 7 || used.OutputTokens != 5 {
		t.Errorf("billed %+v", used)
	}
	expectPhases(t, states, ports.PhaseReady, ports.PhaseWorking, ports.PhaseReady)
}

// A failure that may pass is asked again, and the player never hears of it.
func TestToolCallRetriesTransientErrors(t *testing.T) {
	tool := &scriptedTool{reply: "fine", errs: []error{transient(), transient(), transient(), transient()}}
	b, out, states, _ := startToolCall(t, tool)

	b.TextInPort() <- "I cross"

	if got := receive(t, out, "the reply after four failures"); got != "fine" {
		t.Errorf("passed on %q", got)
	}
	if n := len(tool.seen()); n != 5 {
		t.Errorf("the tool was asked %d times, want 5", n)
	}
	expectPhases(t, states, ports.PhaseReady, ports.PhaseWorking, ports.PhaseReady)
}

// Five attempts and still failing: the text goes out on the failure output,
// the block is ready again and says the provider is unreachable.
func TestToolCallGivesUpAfterFiveAttempts(t *testing.T) {
	tool := &scriptedTool{reply: "never", errs: []error{transient(), transient(), transient(), transient(), transient(), transient()}}
	b, out, states, _ := startToolCall(t, tool)
	failure := b.FailureOutPort()

	b.TextInPort() <- "I cross"

	if got := receive(t, failure, "the failed text"); got.Input != "I cross" {
		t.Errorf("the failure output carried %q, want the text the block was given", got)
	}
	failed := expectPhases(t, states, ports.PhaseReady, ports.PhaseWorking, ports.PhaseReady)
	if failed.Reason != ports.ReasonUnreachable {
		t.Errorf("reason %q, want %q", failed.Reason, ports.ReasonUnreachable)
	}
	if n := len(tool.seen()); n != 5 {
		t.Errorf("the tool was asked %d times, want 5", n)
	}
	select {
	case v, open := <-out:
		if open {
			t.Errorf("a failed call passed on %q", v)
		}
	default:
	}
}

// Five replies that cannot be used: the provider answered each time, so the
// failure is a bad reply, not an unreachable provider.
func TestToolCallNamesABadReplyAfterFiveAttempts(t *testing.T) {
	bad := adapters.BadReply("responses api", "empty output")
	tool := &scriptedTool{reply: "never", errs: []error{bad, bad, bad, bad, bad}}
	b, _, states, _ := startToolCall(t, tool)
	failure := b.FailureOutPort()

	b.TextInPort() <- "I cross"

	receive(t, failure, "the failed text")
	failed := expectPhases(t, states, ports.PhaseReady, ports.PhaseWorking, ports.PhaseReady)
	if failed.Reason != ports.ReasonBadReply {
		t.Errorf("reason %q, want %q", failed.Reason, ports.ReasonBadReply)
	}
	if n := len(tool.seen()); n != 5 {
		t.Errorf("the tool was asked %d times, want 5", n)
	}
}

// A failure that will not pass is not asked again: the call fails at once,
// naming a rejected key apart from anything else, and the block goes on with
// the next text.
func TestToolCallFailsAtOnceOnHardErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		err    error
		reason string
	}{
		"rejected key":  {fmt.Errorf("responses api: 401: %w", adapters.ErrKeyRejected), ports.ReasonKeyRejected},
		"unknown model": {errors.New("responses api: 404 model not found"), ports.ReasonFailed},
		"no platform":   {adapters.ErrUnset, ports.ReasonFailed},
	} {
		t.Run(name, func(t *testing.T) {
			tool := &scriptedTool{reply: "fine", errs: []error{tc.err}}
			b, out, states, _ := startToolCall(t, tool)
			failure := b.FailureOutPort()

			b.TextInPort() <- "I cross"

			receive(t, failure, "the failed text")
			failed := expectPhases(t, states, ports.PhaseReady, ports.PhaseWorking, ports.PhaseReady)
			if failed.Reason != tc.reason {
				t.Errorf("reason %q, want %q", failed.Reason, tc.reason)
			}
			if failed.Message != tc.err.Error() {
				t.Errorf("message %q, want the error %q", failed.Message, tc.err.Error())
			}
			if n := len(tool.seen()); n != 1 {
				t.Errorf("the tool was asked %d times, want 1", n)
			}

			b.TextInPort() <- "I wait"
			if got := receive(t, out, "the next reply"); got != "fine" {
				t.Errorf("after a failure, passed on %q", got)
			}
		})
	}
}

func startToolCall(t *testing.T, tool adapters.Tool) (*blocks.ToolCall, <-chan string, <-chan ports.State, <-chan ports.Usage) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	b := blocks.NewToolCall("rephrase", tool, "rephrase it")
	b.Backoff = make([]time.Duration, len(b.Backoff))
	out, states, usage := b.TextOutPort(), b.StateOutPort(), b.UsageOutPort()
	b.Start(ctx)
	return b, out, states, usage
}

// expectPhases reads the block's states in order and returns the last.
func expectPhases(t *testing.T, states <-chan ports.State, want ...ports.Phase) ports.State {
	t.Helper()
	var last ports.State
	for _, phase := range want {
		last = receive(t, states, string(phase))
		if last.Phase != phase {
			t.Fatalf("phase %q, want %q", last.Phase, phase)
		}
	}
	return last
}

func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatalf("never received %s", what)
	}
	var zero T
	return zero
}

func transient() error { return fmt.Errorf("responses api: 503: %w", adapters.ErrTransient) }

// scriptedTool fails with errs in turn, then answers reply.
type scriptedTool struct {
	reply string
	errs  []error

	mu    sync.Mutex
	calls [][2]string
}

func (s *scriptedTool) Query(_ context.Context, system, user string) (string, adapters.Usage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, [2]string{system, user})
	if len(s.calls) <= len(s.errs) {
		return "", adapters.Usage{}, s.errs[len(s.calls)-1]
	}
	return s.reply, adapters.Usage{Model: "fake-tool", InputTokens: 7, OutputTokens: 5}, nil
}

func (s *scriptedTool) seen() [][2]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][2]string(nil), s.calls...)
}

// A kept call answers once and remembers: restored, it gives its reply again
// without asking the tool, and asked anew it answers the same.
func TestKeptToolCallAnswersFromMemoryAfterARestart(t *testing.T) {
	tool := &countingTool{}
	first := blocks.NewToolCall("greeting", tool, "write")
	first.Keep = true
	ctx, cancel := context.WithCancel(context.Background())
	out := first.TextOutPort()
	first.Start(ctx)
	first.TextInPort() <- "brief"
	reply := <-out
	cancel()
	saved := first.ExportState()
	if saved != reply || tool.calls != 1 {
		t.Fatalf("kept %q after %d calls, want the reply %q after 1", saved, tool.calls, reply)
	}

	again := blocks.NewToolCall("greeting", tool, "write")
	again.Keep = true
	again.RestoreState(saved)
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	out2 := again.TextOutPort()
	again.Start(ctx2)
	if got := <-out2; got != reply {
		t.Errorf("restored, it gave %q, want %q", got, reply)
	}
	again.TextInPort() <- "brief"
	if got := <-out2; got != reply {
		t.Errorf("asked anew, it gave %q, want %q", got, reply)
	}
	if tool.calls != 1 {
		t.Errorf("the tool was asked %d times, want once", tool.calls)
	}
}

// Without Keep a call keeps nothing, so a resumed session answers only what
// it is sent anew.
func TestToolCallKeepsNothingUnlessAsked(t *testing.T) {
	b := blocks.NewToolCall("rephrase", &countingTool{}, "write")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := b.TextOutPort()
	b.Start(ctx)
	b.TextInPort() <- "an action"
	<-out
	if s := b.ExportState(); s != "" {
		t.Errorf("an unkept call exported %q", s)
	}
}

type countingTool struct {
	mu    sync.Mutex
	calls int
}

func (c *countingTool) Query(_ context.Context, _, user string) (string, adapters.Usage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	return "reply to " + user, adapters.Usage{}, nil
}

// textSink takes text, for a test to read what a wire brought.
type textSink struct {
	name string
	in   chan string
}

func (s *textSink) NodeName() string          { return s.name }
func (s *textSink) TextInPort() chan<- string { return s.in }

// A call with a schema answers JSON, and each wire takes the field it names:
// a text as it is, a tree as JSON.
func TestStructuredToolCallFeedsEachWireItsField(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	call := blocks.NewToolCall("brief", mock.Tool{}, "describe")
	call.Schema = &adapters.Schema{Name: "brief", Body: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"description": map[string]any{"type": "string"},
			"voice":       map[string]any{"type": "string", "enum": []any{"stone", "marin"}},
		},
		"required":             []any{"description", "voice"},
		"additionalProperties": false,
	}}
	description := &textSink{name: "description", in: make(chan string, 1)}
	voice := &textSink{name: "voice", in: make(chan string, 1)}

	g := ports.NewGraph("test")
	g.ConnectField(call, "description", description)
	g.ConnectField(call, "voice", voice)
	g.Start(ctx)
	call.TextInPort() <- "a troll"

	for _, tc := range []struct {
		sink *textSink
		want string
	}{{description, "[mock-tool] a troll"}, {voice, "stone"}} {
		select {
		case got := <-tc.sink.in:
			if got != tc.want {
				t.Errorf("%s got %q, want %q", tc.sink.name, got, tc.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s got nothing", tc.sink.name)
		}
	}
}

// A wire naming a field the schema lacks is a wiring mistake, caught where
// the graph is built.
func TestAWireToAFieldTheSchemaLacksIsRefused(t *testing.T) {
	call := blocks.NewToolCall("brief", mock.Tool{}, "describe")
	call.Schema = &adapters.Schema{Name: "brief", Body: map[string]any{
		"type": "object", "properties": map[string]any{"description": map[string]any{"type": "string"}},
		"required": []any{"description"}, "additionalProperties": false,
	}}
	defer func() {
		if recover() == nil {
			t.Error("a wire to a missing field was taken")
		}
	}()
	ports.NewGraph("test").ConnectField(call, "voices", &textSink{name: "x", in: make(chan string, 1)})
}

// An optional call's failure costs only texture: the graph is complete
// without a wire for it, and a failure is journalled as a warning.
func TestAnOptionalToolCallsFailureIsAWarning(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	player := blocks.NewPlayerInputText("player")
	call := blocks.NewToolCall("cast", &scriptedTool{errs: []error{errors.New("refused")}}, "cast it")
	call.Optional = true
	said := blocks.NewPlayerOutputText("out-text", "text")
	g := ports.NewGraph("optional")
	g.ConnectTextOut(player, call)
	g.ConnectTextOut(call, said)
	if err := g.Validate(); err != nil {
		t.Fatalf("an optional call needs no failure wire: %v", err)
	}
	warned := make(chan ports.JournalEntry, 4)
	journal := ports.NewJournal(10, nil)
	journal.Listen(func(e ports.JournalEntry) { warned <- e })
	g.UseJournal(journal)
	g.Start(ctx)

	player.Say("a troll")
	e := receive(t, warned, "the warning")
	if e.Source != "cast" || e.Level != ports.LevelWarning {
		t.Errorf("journalled %+v, want a warning from cast", e)
	}
}

// Without the setting a call's failure output must be wired.
func TestACallsFailureMustBeWired(t *testing.T) {
	player := blocks.NewPlayerInputText("player")
	call := blocks.NewToolCall("condense", mock.Tool{}, "condense it")
	said := blocks.NewPlayerOutputText("out-text", "text")
	g := ports.NewGraph("required")
	g.ConnectTextOut(player, call)
	g.ConnectTextOut(call, said)
	if err := g.Validate(); err == nil {
		t.Error("a call whose failure leads nowhere passed the completeness check")
	}
}

// voiceSink takes a voice, for a test to read what a voice wire brought.
type voiceSink struct{ in chan string }

func (s *voiceSink) NodeName() string           { return "speaker" }
func (s *voiceSink) VoiceInPort() chan<- string { return s.in }

// A cast's failure wired into a speaker's voice gives no voice, so the
// speaker stops waiting and speaks in the voice it is built with.
func TestAFailedCastGivesNoVoice(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cast := blocks.NewToolCall("cast", &scriptedTool{}, "cast it")
	cast.Optional = true
	cast.Schema = &adapters.Schema{Name: "cast", Body: map[string]any{
		"type":       "object",
		"properties": map[string]any{"voice": map[string]any{"type": "string"}},
	}}
	speaker := &voiceSink{in: make(chan string, 1)}
	g := ports.NewGraph("cast")
	g.ConnectFieldToVoice(cast, "voice", speaker)
	g.ConnectFailureToVoice(cast, speaker)
	g.Start(ctx)
	cast.TextInPort() <- "a troll"

	if got := receive(t, speaker.in, "the voice"); got != "" {
		t.Errorf("a failed cast gave the voice %q, want none", got)
	}
}
