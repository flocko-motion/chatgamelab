package blocks

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"engine/internal/adapters"
	"engine/internal/ports"
)

// StreamToolCall is a tool call on a text stream: its indicator finds the
// spans to process in the text as it streams, each span goes to the tool, and
// the answer replaces exactly that span. Everything else passes on at once.
// Its role (translate, …) is the system prompt it is built with, and the span
// is the user message.
//
// It answers a span it has answered before from memory, its own, which
// starts empty. A call that fails, or does not answer in time, leaves the span
// as it came: the stream goes on, so the block has no failure output.
//
// It always reads its input, while answers are awaited and while nobody
// reads its output, so the block feeding it never waits; what it passes on
// keeps the order it came in, a close or a discard behind the text before it.
type StreamToolCall struct {
	name      string
	system    tunable[string]
	tool      adapters.Tool
	indicator Indicator

	// Backoff is the wait before each retry of a failure that may pass,
	// within AnswerFor. Set before Start.
	Backoff []time.Duration
	// AnswerFor bounds a span's answer, its retries included; past it the
	// span passes on as it came. Set before Start.
	AnswerFor time.Duration
	// HoldChars and HoldFor bound a span the indicator holds open: longer,
	// or held longer, its text passes on as it came. Set before Start.
	HoldChars int
	HoldFor   time.Duration

	in    ports.StreamInput
	out   ports.StreamBroadcast
	state ports.StateBroadcast
	meter meter
	queue pieceQueue
	// read closes once reading has stopped, after which no call starts.
	read  chan struct{}
	calls sync.WaitGroup

	mu sync.Mutex
	// known holds every answer given, by span; asking the answers awaited.
	known   map[string]string
	asking  map[string]*answer
	working int
	// failed is the last call that failed while others ran, reported once
	// none runs.
	failed error
}

// Indicator finds the spans a StreamToolCall processes.
type Indicator interface {
	// Judge says what to do with the start of the text the block has
	// received and not yet passed on.
	Judge(text string) Judgement
	// Tidy makes the tool's reply the span's replacement; "" when the
	// reply cannot be used.
	Tidy(reply string) string
}

// Judgement is an indicator's answer: pass so much text on, hold it for
// more, or take a span to the tool.
type Judgement struct {
	verdict    verdict
	n          int
	start, end int
}

type verdict int

const (
	verdictPass verdict = iota
	verdictHold
	verdictTake
)

// Pass passes the text's first n bytes on: nothing to process there.
func Pass(n int) Judgement { return Judgement{verdict: verdictPass, n: n} }

// Hold waits for more text: a span may be opening.
func Hold() Judgement { return Judgement{verdict: verdictHold} }

// Take takes the span text[start:end] to the tool; what comes before it
// passes on, and its answer replaces it.
func Take(start, end int) Judgement { return Judgement{verdict: verdictTake, start: start, end: end} }

func NewStreamToolCall(name string, tool adapters.Tool, system string, indicator Indicator) *StreamToolCall {
	// A missing adapter or indicator is a wiring mistake; it surfaces where the graph is built.
	if tool == nil || indicator == nil {
		panic("blocks: " + name + " needs a tool adapter and an indicator")
	}
	return &StreamToolCall{
		name:      name,
		system:    newTunable(system),
		tool:      tool,
		indicator: indicator,
		Backoff:   []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second},
		AnswerFor: 5 * time.Second,
		HoldChars: 64,
		HoldFor:   5 * time.Second,
		in:        make(ports.StreamInput, 64),
		meter:     meter{name: name},
		queue:     pieceQueue{ready: make(chan struct{}, 1)},
		read:      make(chan struct{}),
		known:     map[string]string{},
		asking:    map[string]*answer{},
	}
}

func (b *StreamToolCall) NodeName() string { return b.name }

// SetSystem changes its system message from the next call on.
func (b *StreamToolCall) SetSystem(system string) { b.system.set(system) }

func (b *StreamToolCall) StreamInPort() chan<- ports.Piece  { return b.in }
func (b *StreamToolCall) StreamOutPort() <-chan ports.Piece { return b.out.Subscribe() }
func (b *StreamToolCall) RequiredInputs() []ports.Kind      { return []ports.Kind{ports.KindStream} }

// UsageOutPort reports what the calls have cost.
func (b *StreamToolCall) UsageOutPort() <-chan ports.Usage { return b.meter.usage.Subscribe() }

// StateOutPort reports it working while answers are awaited.
func (b *StreamToolCall) StateOutPort() <-chan ports.State { return b.state.Subscribe() }

func (b *StreamToolCall) Start(ctx context.Context) {
	b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady})
	go b.reading(ctx)
	go b.write(ctx)
}

// answer is a span's replacement, ready once done is closed.
type answer struct {
	done chan struct{}
	text string
}

// part is what is passed on in turn: text as it is, or a span's answer.
type part struct {
	text   string
	answer *answer
	// whole, on a replacement, is the parts its one piece is made of.
	whole []part
}

// reading judges the input as it arrives and queues what to pass on.
func (b *StreamToolCall) reading(ctx context.Context) {
	defer func() {
		b.queue.close()
		close(b.read)
	}()
	var held string
	var timer *time.Timer
	var expired <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case p, open := <-b.in:
			if !open {
				b.queue.push(part{text: held})
				return
			}
			_, opens := p.Opens()
			switch {
			case p == ports.PieceClose:
				// What is held passes as it came: the reply ends here.
				b.queue.push(part{text: held})
				b.queue.mark(p)
				held = ""
			case p == ports.PieceDiscard:
				held = ""
				b.queue.mark(p)
			case opens:
				// A name, no text to judge.
				b.queue.push(part{text: held})
				b.queue.mark(p)
				held = ""
			case strings.HasPrefix(string(p), string(ports.PieceReplace)):
				// The open reply is replaced whole, so its text is judged to
				// the end and goes on as one piece.
				held = ""
				var whole []part
				b.judge(ctx, strings.TrimPrefix(string(p), string(ports.PieceReplace)), true, func(p part) { whole = append(whole, p) })
				b.queue.push(part{whole: whole})
			default:
				held = b.judge(ctx, held+string(p), false, b.queue.push)
			}
		case <-expired:
			// Held too long: its first character passes, and the rest is
			// judged again.
			timer, expired = nil, nil
			n := firstRune(held)
			b.queue.push(part{text: held[:n]})
			held = b.judge(ctx, held[n:], false, b.queue.push)
		}
		switch {
		case held == "" && timer != nil:
			timer.Stop()
			timer, expired = nil, nil
		case held != "" && timer == nil:
			timer = time.NewTimer(b.HoldFor)
			expired = timer.C
		}
	}
}

// judge puts out what the indicator passes or takes from text, and returns
// what it holds. final has nothing held: no more text will come.
func (b *StreamToolCall) judge(ctx context.Context, text string, final bool, put func(part)) string {
	for text != "" {
		j := b.indicator.Judge(text)
		cut := 0
		switch j.verdict {
		case verdictPass:
			cut = boundary(text, min(j.n, len(text)))
		case verdictTake:
			start, end := boundary(text, j.start), boundary(text, j.end)
			if 0 <= start && start < end && end <= len(text) {
				if start > 0 {
					put(part{text: text[:start]})
				}
				put(part{answer: b.ask(ctx, text[start:end])})
				text = text[end:]
				continue
			}
		case verdictHold:
			if !final && utf8.RuneCountInString(text) <= b.HoldChars {
				return text
			}
		}
		// A judgement that moves nothing on, or holds past the bound,
		// passes the first character, so the stream never stops.
		if cut <= 0 {
			cut = firstRune(text)
		}
		put(part{text: text[:cut]})
		text = text[cut:]
	}
	return ""
}

// ask is the span's answer: from memory, the one already awaited, or a new
// call; once the block stops, the span as it came.
func (b *StreamToolCall) ask(ctx context.Context, span string) *answer {
	b.mu.Lock()
	if a, ok := b.asking[span]; ok {
		b.mu.Unlock()
		return a
	}
	known, ok := b.known[span]
	if ok || ctx.Err() != nil {
		b.mu.Unlock()
		if !ok {
			known = span
		}
		a := &answer{done: make(chan struct{}), text: known}
		close(a.done)
		return a
	}
	a := &answer{done: make(chan struct{})}
	b.asking[span] = a
	b.working++
	first := b.working == 1
	b.calls.Add(1)
	b.mu.Unlock()

	if first {
		b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseWorking})
	}
	go b.call(ctx, span, a)
	return a
}

// call asks the tool for a span, within AnswerFor; a failure leaves the span
// as it came, and is not remembered.
func (b *StreamToolCall) call(ctx context.Context, span string, a *answer) {
	defer b.calls.Done()
	ctx, cancel := context.WithTimeout(ctx, b.AnswerFor)
	reply, err := askWithBackoff(ctx, b.Backoff, &b.meter, func(ctx context.Context) (string, adapters.Usage, error) {
		reply, used, err := b.tool.Query(ctx, b.system.get(), span)
		if err != nil {
			return "", used, err
		}
		if reply = b.indicator.Tidy(reply); reply == "" {
			return "", used, adapters.BadReply(b.name, "nothing left of the reply once tidied")
		}
		return reply, used, nil
	})
	cancel()

	b.mu.Lock()
	delete(b.asking, span)
	a.text = span
	if err == nil {
		a.text = reply
		b.known[span] = reply
	} else {
		b.failed = err
	}
	b.working--
	idle, failed := b.working == 0, b.failed
	if idle {
		b.failed = nil
	}
	b.mu.Unlock()
	close(a.done)

	switch {
	case idle && failed != nil:
		b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady, Reason: reason(failed), Message: failed.Error()})
	case idle:
		b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady})
	}
}

// write passes the queue on in order, each answer once it is ready.
func (b *StreamToolCall) write(ctx context.Context) {
	defer func() {
		// No call starts once reading has stopped, and none bills after
		// the outputs close.
		<-b.read
		b.calls.Wait()
		b.out.Close()
		b.state.Close()
		b.meter.usage.Close()
	}()
	for {
		p, ok := b.queue.pop(ctx)
		if !ok {
			return
		}
		if p.whole != nil {
			var text strings.Builder
			for _, w := range p.whole {
				s, ok := resolve(ctx, w)
				if !ok {
					return
				}
				text.WriteString(s)
			}
			b.out.Send(ports.Replacement(text.String()))
			continue
		}
		s, ok := resolve(ctx, p)
		if !ok {
			return
		}
		b.out.Send(ports.Piece(s))
	}
}

// resolve is a part's text, waiting for its answer.
func resolve(ctx context.Context, p part) (string, bool) {
	if p.answer == nil {
		return p.text, true
	}
	select {
	case <-p.answer.done:
		return p.answer.text, true
	case <-ctx.Done():
		return "", false
	}
}

// boundary moves i forward to the start of a character, so no piece splits one.
func boundary(s string, i int) int {
	for i > 0 && i < len(s) && !utf8.RuneStart(s[i]) {
		i++
	}
	return i
}

// firstRune is the length of s's first character.
func firstRune(s string) int {
	_, n := utf8.DecodeRuneInString(s)
	return n
}

// pieceQueue is the ordered, unbounded queue between reading and writing, so
// reading never waits for an answer or a reader.
type pieceQueue struct {
	mu     sync.Mutex
	parts  []part
	closed bool
	ready  chan struct{}
}

// push queues a part; empty text, which is no piece, is left out.
func (q *pieceQueue) push(p part) {
	if p.text == "" && p.answer == nil && p.whole == nil {
		return
	}
	q.add(p)
}

// mark queues a close or a discard, which pass on as they are, though one
// is empty.
func (q *pieceQueue) mark(p ports.Piece) { q.add(part{text: string(p)}) }

func (q *pieceQueue) add(p part) {
	q.mu.Lock()
	q.parts = append(q.parts, p)
	q.mu.Unlock()
	q.wake()
}

func (q *pieceQueue) wake() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *pieceQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.wake()
}

// pop is the next part, waiting for one; false once the queue is closed and
// empty, or the context ends.
func (q *pieceQueue) pop(ctx context.Context) (part, bool) {
	for {
		q.mu.Lock()
		if len(q.parts) > 0 {
			p := q.parts[0]
			q.parts = q.parts[1:]
			q.mu.Unlock()
			return p, true
		}
		closed := q.closed
		q.mu.Unlock()
		if closed {
			return part{}, false
		}
		select {
		case <-q.ready:
		case <-ctx.Done():
			return part{}, false
		}
	}
}
