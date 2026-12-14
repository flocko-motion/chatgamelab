package blocks_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// braces finds the inside of {…}, so a test reads what was taken and what
// passed. An unclosed brace is held; anything else passes.
type braces struct{}

func (braces) Judge(text string) blocks.Judgement {
	open := strings.IndexByte(text, '{')
	if open < 0 {
		return blocks.Pass(len(text))
	}
	if open > 0 {
		return blocks.Pass(open)
	}
	end := strings.IndexByte(text, '}')
	if end < 0 {
		return blocks.Hold()
	}
	return blocks.Take(1, end)
}

func (braces) Tidy(reply string) string { return strings.TrimSpace(reply) }

// upperTool answers a span in capitals, counts each span it was asked, and
// can be made to fail or to wait.
type upperTool struct {
	fail bool
	wait chan struct{}

	mu    sync.Mutex
	asked []string
}

func (u *upperTool) Query(ctx context.Context, system, user string) (string, adapters.Usage, error) {
	u.mu.Lock()
	u.asked = append(u.asked, user)
	u.mu.Unlock()
	if u.wait != nil {
		select {
		case <-u.wait:
		case <-ctx.Done():
			return "", adapters.Usage{}, ctx.Err()
		}
	}
	if u.fail {
		return "", adapters.Usage{}, transient()
	}
	return " " + strings.ToUpper(user) + "\n", adapters.Usage{Model: "fake-tool", InputTokens: 3, OutputTokens: 1}, nil
}

func (u *upperTool) seen() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.asked...)
}

func startStreamToolCall(t *testing.T, tool adapters.Tool, set ...func(*blocks.StreamToolCall)) (*blocks.StreamToolCall, <-chan ports.Piece, <-chan ports.Usage) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	b := blocks.NewStreamToolCall("translate", tool, "translate it", braces{})
	b.Backoff = []time.Duration{0, 0}
	for _, s := range set {
		s(b)
	}
	out, usage := b.StreamOutPort(), b.UsageOutPort()
	b.Start(ctx)
	return b, out, usage
}

// read collects what the block passes on up to its next close, as the page
// reads one utterance.
func read(t *testing.T, out <-chan ports.Piece) string {
	t.Helper()
	var got strings.Builder
	for {
		piece := receive(t, out, "the rest of the utterance, read so far: "+got.String())
		if piece == ports.PieceClose {
			return got.String()
		}
		got.WriteString(string(piece))
	}
}

func send(b *blocks.StreamToolCall, pieces ...ports.Piece) {
	for _, p := range pieces {
		b.StreamInPort() <- p
	}
}

// Text with nothing to take passes on as it came; a span, even one split
// across pieces, is replaced by the answer, and the marks around it stay.
func TestStreamToolCallReplacesTheSpansInPlace(t *testing.T) {
	tool := &upperTool{}
	b, out, _ := startStreamToolCall(t, tool)

	send(b, "Hello ", "there. ", ports.PieceClose)
	if got := read(t, out); got != "Hello there. " {
		t.Errorf("plain text read %q", got)
	}

	send(b, "Good. {la", "u", "gh} And on.", ports.PieceClose)
	if got := read(t, out); got != "Good. {LAUGH} And on." {
		t.Errorf("read %q, want the span answered in place", got)
	}
	if asked := tool.seen(); len(asked) != 1 || asked[0] != "laugh" {
		t.Errorf("the tool was asked %q, want only the span", asked)
	}
}

// A span seen before is answered from the block's memory and billed once; a
// failed answer keeps the span as it came, and is asked again next time.
func TestStreamToolCallRemembersAnswersButNotFailures(t *testing.T) {
	tool := &upperTool{}
	b, out, usage := startStreamToolCall(t, tool)
	send(b, "{sigh} {sigh}", ports.PieceClose, "{sigh}", ports.PieceClose)
	if got := read(t, out) + read(t, out); got != "{SIGH} {SIGH}{SIGH}" {
		t.Errorf("read %q", got)
	}
	if n := len(tool.seen()); n != 1 {
		t.Errorf("the tool was asked %d times, want once", n)
	}
	if used := receive(t, usage, "the bill"); used.Node != "translate" || used.Model != "fake-tool" || used.InputTokens != 3 {
		t.Errorf("billed %+v", used)
	}

	failing := &upperTool{fail: true}
	b, out, _ = startStreamToolCall(t, failing)
	for range 2 {
		send(b, "{cough}", ports.PieceClose)
		if got := read(t, out); got != "{cough}" {
			t.Errorf("after a failure read %q, want the span unchanged", got)
		}
	}
	if n := len(failing.seen()); n != 6 {
		t.Errorf("the failing tool was asked %d times, want each span asked with its retries (2×3)", n)
	}
}

// A close and a discard stay behind the text before them, however long its
// answer takes.
func TestStreamToolCallKeepsTheOrder(t *testing.T) {
	tool := &upperTool{wait: make(chan struct{})}
	b, out, _ := startStreamToolCall(t, tool)

	send(b, "a {b} c", ports.PieceClose, "d", ports.PieceDiscard, "e", ports.PieceClose)
	if got := receive(t, out, "the text before the span") + receive(t, out, "the mark opening it"); got != "a {" {
		t.Fatalf("first pieces %q", got)
	}
	select {
	case p := <-out:
		t.Fatalf("passed %q before the span's answer", p)
	case <-time.After(50 * time.Millisecond):
	}
	close(tool.wait)

	var got []ports.Piece
	for len(got) < 7 {
		got = append(got, receive(t, out, "the rest"))
	}
	want := []ports.Piece{"B", "} c", ports.PieceClose, "d", ports.PieceDiscard, "e", ports.PieceClose}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

// A span that does not close is held only so long: past the length bound,
// or the time bound, it passes on as it came.
func TestStreamToolCallHoldsAnOpenSpanOnlySoLong(t *testing.T) {
	tool := &upperTool{}
	b, out, _ := startStreamToolCall(t, tool, func(b *blocks.StreamToolCall) { b.HoldChars = 10 })

	send(b, "{abcdefghijklmn", " and {x}", ports.PieceClose)
	if got := read(t, out); got != "{abcdefghijklmn and {X}" {
		t.Errorf("read %q, want the long brace passed and the later span taken", got)
	}

	b, out, _ = startStreamToolCall(t, tool, func(b *blocks.StreamToolCall) { b.HoldFor = 30 * time.Millisecond })
	send(b, "wait {ab")
	var got strings.Builder
	for got.String() != "wait {ab" {
		got.WriteString(string(receive(t, out, "the held text, after the time bound; read "+got.String())))
	}
}

// The block reads its input while an answer is awaited and nobody reads its
// output, so the block feeding it never waits: a live voice never stalls on
// its text.
func TestStreamToolCallAlwaysReadsItsInput(t *testing.T) {
	tool := &upperTool{wait: make(chan struct{})}
	defer close(tool.wait)
	b, _, _ := startStreamToolCall(t, tool)

	done := make(chan struct{})
	go func() {
		send(b, "{x}")
		for range 2000 {
			send(b, "word ")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the block stopped reading its input")
	}
}

// A call that does not answer in time leaves the span as it came.
func TestStreamToolCallPassesASlowSpanOnAsItCame(t *testing.T) {
	tool := &upperTool{wait: make(chan struct{})}
	defer close(tool.wait)
	b, out, _ := startStreamToolCall(t, tool, func(b *blocks.StreamToolCall) { b.AnswerFor = 30 * time.Millisecond })

	send(b, "a {b} c", ports.PieceClose)
	if got := read(t, out); got != "a {b} c" {
		t.Errorf("read %q, want the span unchanged", got)
	}
}

// A replacement of the open reply is judged whole and passes on as one
// replacement, its spans answered.
func TestStreamToolCallAnswersTheSpansOfAReplacement(t *testing.T) {
	b, out, _ := startStreamToolCall(t, &upperTool{})

	send(b, "draft {x", ports.Replacement("clean {y} and {z"), ports.PieceClose)
	if got := receive(t, out, "the text before the held span"); got != "draft " {
		t.Fatalf("first piece %q", got)
	}
	if got := receive(t, out, "the replacement"); got != ports.Replacement("clean {Y} and {z") {
		t.Errorf("replacement %q, want its span answered and the open brace passed", got)
	}
	if got := receive(t, out, "the close"); got != ports.PieceClose {
		t.Errorf("then %q, want the close", got)
	}
}
