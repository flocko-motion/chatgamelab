package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"engine/internal/adapters"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// streamRecord carries the recorder's lines in the store; no page is sent them.
const streamRecord = "record"

// lineKind says what one line of the log stands for; the legend explains each.
type lineKind string

const (
	lineLaunched  lineKind = "launched"
	lineResumed   lineKind = "resumed"
	lineAttached  lineKind = "attached"
	lineDetached  lineKind = "detached"
	lineMessage   lineKind = "message"
	lineUtterance lineKind = "utterance"
	linePrompt    lineKind = "prompt"
	lineReply     lineKind = "reply"
)

// How an utterance ended, when it did not simply finish.
const (
	endDropped    = "dropped"
	endUnfinished = "unfinished"
)

// recordLine is one line of the log, as stored.
type recordLine struct {
	Kind lineKind  `json:"kind"`
	At   time.Time `json:"at"`
	// Began is when an utterance's first piece came, or a reply's call was made.
	Began time.Time `json:"began,omitzero"`
	From  string    `json:"from,omitempty"`
	To    string    `json:"to,omitempty"`
	// Wire is the kind of wire a value crossed, and Port its input's name
	// where two wires of a kind join the same blocks.
	Wire  string          `json:"wire,omitempty"`
	Port  string          `json:"port,omitempty"`
	Model string          `json:"model,omitempty"`
	Parts []adapters.Part `json:"parts,omitempty"`
	End   string          `json:"end,omitempty"`
	Page  *Page           `json:"page,omitempty"`
}

// Page is where a session is played: the address its page was loaded from,
// and the device and browser as the browser names them.
type Page struct {
	Server string `json:"server,omitempty"`
	Device string `json:"device,omitempty"`
}

// wireRecorder writes down what crosses the wires and what passes between the
// blocks and the models, in one order, and stores each line with the session
// as it happens. Callers never wait on the store.
type wireRecorder struct {
	save func(context.Context, SessionEvent) error
	// lost is told once when lines begin to be lost to a failing store.
	lost func(error)

	mu     sync.Mutex
	queue  []recordLine
	open   map[speaking]*utterance
	closed bool

	// saving lets one goroutine at a time write the queue, in order.
	saving  sync.Mutex
	failing bool // guarded by saving
	ready   chan struct{}
	kept    chan struct{}
}

// speaking names an utterance still under way: its wire, and the speaker on a
// wire that carries several.
type speaking struct{ from, to, wire, port, speaker string }

type utterance struct {
	began, last time.Time
	text        strings.Builder
	quiet       *time.Timer
}

func newWireRecorder(save func(context.Context, SessionEvent) error, lost func(error)) *wireRecorder {
	return &wireRecorder{
		save: save, lost: lost, open: map[speaking]*utterance{},
		ready: make(chan struct{}, 1), kept: make(chan struct{}),
	}
}

// add stamps a line and queues it. Called with mu held.
func (r *wireRecorder) add(l recordLine) {
	if r.closed {
		return
	}
	if l.At.IsZero() {
		l.At = time.Now()
	}
	l.At = l.At.UTC()
	if !l.Began.IsZero() {
		l.Began = l.Began.UTC()
	}
	r.queue = append(r.queue, l)
	select {
	case r.ready <- struct{}{}:
	default:
	}
}

// mark notes a moment of the session's own, such as a restart.
func (r *wireRecorder) mark(kind lineKind, detail string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.add(recordLine{Kind: kind, Parts: []adapters.Part{{Text: detail}}})
}

func (r *wireRecorder) page(kind lineKind, page Page) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.add(recordLine{Kind: kind, Page: &page})
}

// wire hears one value on a wire. Audio is left out; a stream's pieces and a
// transcript's fragments gather into utterances.
func (r *wireRecorder) wire(p ports.Passage) {
	key := speaking{from: p.From, to: p.To, wire: p.Kind.String(), port: p.Port}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch v := p.Value.(type) {
	case ports.AudioChunk:
	case ports.Piece:
		r.piece(key, v)
	case ports.Fragment:
		key.speaker = v.Speaker
		// One speaks after the other, so an utterance also ends as the other
		// side begins.
		for other := range r.open {
			if other.speaker != key.speaker && other.from == key.from && other.to == key.to && other.wire == key.wire {
				r.finish(other, "")
			}
		}
		u := r.hear(key, v.Text)
		if u.quiet != nil {
			u.quiet.Stop()
		}
		silence := blocks.SilenceAfter(u.text.String())
		u.quiet = time.AfterFunc(silence, func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			// The speaker may have gone on, or begun anew, just before.
			if r.open[key] == u && time.Since(u.last) >= silence {
				r.finish(key, "")
			}
		})
	case ports.PropMap:
		var lines []string
		for _, name := range slices.Sorted(maps.Keys(v)) {
			lines = append(lines, name+": "+v[name])
		}
		r.add(key.line(lineMessage, strings.Join(lines, "\n")))
	default:
		r.add(key.line(lineMessage, ports.Describe(v)))
	}
}

// piece follows a stream's markers: the close finishes the utterance, a
// discard drops it, a replacement takes its text's place.
func (r *wireRecorder) piece(key speaking, piece ports.Piece) {
	if _, opens := piece.Opens(); opens {
		// A name is not said.
		return
	}
	switch replacement, replaces := strings.CutPrefix(string(piece), string(ports.PieceReplace)); {
	case piece == ports.PieceClose:
		r.finish(key, "")
	case piece == ports.PieceDiscard:
		r.finish(key, endDropped)
	case replaces:
		u := r.hear(key, "")
		u.text.Reset()
		u.text.WriteString(replacement)
	default:
		r.hear(key, string(piece))
	}
}

// hear adds text to the utterance under way, or begins one. Called with mu held.
func (r *wireRecorder) hear(key speaking, text string) *utterance {
	now := time.Now()
	u, ok := r.open[key]
	if !ok {
		u = &utterance{began: now}
		r.open[key] = u
	}
	u.last = now
	u.text.WriteString(text)
	return u
}

// finish turns the utterance under way into its line. Called with mu held.
func (r *wireRecorder) finish(key speaking, end string) {
	u, ok := r.open[key]
	if !ok {
		return
	}
	if u.quiet != nil {
		u.quiet.Stop()
	}
	delete(r.open, key)
	r.add(key.utterance(u, end))
}

func (key speaking) line(kind lineKind, text string) recordLine {
	return recordLine{
		Kind: kind, From: key.from, To: key.to, Wire: key.wire, Port: key.port,
		Parts: []adapters.Part{{Text: text}},
	}
}

func (key speaking) utterance(u *utterance, end string) recordLine {
	text := u.text.String()
	if key.speaker != "" {
		text = key.speaker + ": " + text
	}
	l := key.line(lineUtterance, text)
	l.Began, l.At, l.End = u.began.UTC(), u.last.UTC(), end
	return l
}

// model hears a prompt or a reply; the context names the block.
func (r *wireRecorder) model(ctx context.Context, m adapters.ModelMessage) {
	block, model := ports.NodeOf(ctx), m.Task+" model"
	l := recordLine{Kind: linePrompt, From: block, To: model, Parts: m.Parts}
	if m.Reply {
		l = recordLine{Kind: lineReply, From: model, To: block, Model: m.Model, Began: m.Began, Parts: m.Parts}
		if m.Err != nil {
			l.Parts = []adapters.Part{{Label: "failed", Text: m.Err.Error()}}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.add(l)
}

// store writes every line queued so far.
func (r *wireRecorder) store(ctx context.Context) {
	r.saving.Lock()
	defer r.saving.Unlock()
	r.write(ctx)
}

// read stores what is queued, has load read the store, and answers the
// utterances under way as the queue was taken. Nothing is stored meanwhile, so
// a line is in one of the two, never in both or neither.
func (r *wireRecorder) read(ctx context.Context, load func() error) (unfinished []recordLine, err error) {
	r.saving.Lock()
	defer r.saving.Unlock()
	unfinished = r.write(ctx)
	return unfinished, load()
}

// write stores the queue and answers the utterances under way as it was
// taken. Called with saving held.
func (r *wireRecorder) write(ctx context.Context) (unfinished []recordLine) {
	r.mu.Lock()
	queue := r.queue
	r.queue = nil
	for key, u := range r.open {
		unfinished = append(unfinished, key.utterance(u, endUnfinished))
	}
	r.mu.Unlock()
	for _, l := range queue {
		blob, err := json.Marshal(l)
		if err != nil {
			continue
		}
		err = r.save(ctx, SessionEvent{Stream: streamRecord, Value: string(blob)})
		if err != nil && !r.failing {
			r.lost(err)
		}
		r.failing = err != nil
	}
	return unfinished
}

// keep stores lines as they come until the session ends, and then the rest,
// the utterances cut off by the end among them.
func (r *wireRecorder) keep(ctx context.Context) {
	defer close(r.kept)
	for {
		select {
		case <-r.ready:
			r.store(context.WithoutCancel(ctx))
		case <-ctx.Done():
			r.mu.Lock()
			for key := range r.open {
				r.finish(key, endUnfinished)
			}
			r.closed = true
			r.mu.Unlock()
			// One bound for all that is left, so a failing store does not hold
			// the session's end.
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
			defer cancel()
			r.store(last)
			return
		}
	}
}

// saveRecord stores one line with the session, no key in it.
func (s *Session) saveRecord(ctx context.Context, ev SessionEvent) error {
	ctx, cancel := context.WithTimeout(ctx, saveTimeout)
	defer cancel()
	ev.Value = s.keys.blot(ev.Value)
	return s.saveEvent(ctx, ev)
}

// recordLost tells the journal that the store takes no lines.
func (s *Session) recordLost(err error) {
	s.journal.Warn(JournalSession, "save-failed", streamRecord+": "+err.Error())
}

// keyring knows every key the session's adapters were given, to blot them out
// of what the session's log holds, also after another key pays.
type keyring struct {
	mu   sync.Mutex
	keys map[string]bool
}

// watch is the key function, with each key it yields known.
func (k *keyring) watch(keys KeyFunc) KeyFunc {
	if keys == nil {
		return nil
	}
	return func(ctx context.Context) (string, error) {
		key, err := keys(ctx)
		if key != "" {
			k.mu.Lock()
			defer k.mu.Unlock()
			if k.keys == nil {
				k.keys = map[string]bool{}
			}
			k.keys[key] = true
		}
		return key, err
	}
}

// blot shortens every known key in a text.
func (k *keyring) blot(text string) string {
	k.mu.Lock()
	defer k.mu.Unlock()
	for key := range k.keys {
		text = strings.ReplaceAll(text, key, shortKey(key))
	}
	return text
}

// listenToModels has every slot tell the recorder what passes through it.
func (s *Session) listenToModels() {
	s.slots.voices.Listen = s.wires.model
	s.slots.live.Listen = s.wires.model
	s.slots.tool.Listen = s.wires.model
	s.slots.image.Listen = s.wires.model
	s.slots.thread.Listen = s.wires.model
	s.slots.hearing.Listen = s.wires.model
}

// PageAttached marks in the log that a page opened the session; the function
// it answers marks the page leaving.
func (s *Session) PageAttached(page Page) (detached func()) {
	s.wires.page(lineAttached, page)
	return func() { s.wires.page(lineDetached, Page{}) }
}

// readRecord takes the recorder's lines out of a stored session's events.
func readRecord(events []SessionEvent) []recordLine {
	var lines []recordLine
	for _, e := range events {
		var l recordLine
		if e.Stream == streamRecord && json.Unmarshal([]byte(e.Value), &l) == nil {
			lines = append(lines, l)
		}
	}
	return lines
}

// route is who sent a line to whom, over what: empty for a mark.
func (l recordLine) route() string {
	if l.From == "" && l.To == "" {
		return ""
	}
	route := l.From + " → " + l.To
	switch {
	case l.Port != "":
		route += fmt.Sprintf(" (%s: %s)", l.Wire, l.Port)
	case l.Wire != "":
		route += fmt.Sprintf(" (%s)", l.Wire)
	}
	return route
}
