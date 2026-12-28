package ports

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Graph is a genre's wiring of inputs, blocks and sinks; cycles are allowed (NPC-Live feeds back on purpose).
type Graph struct {
	Name      string
	inspector *inspector
	nodes     []any
	// shared is state several blocks share, such as a thread.
	shared []Shared
	edges  []Edge
	pumps  []pump
	// listener hears every value on every wire; nil: nobody listens.
	listener func(Passage)
	// layout is where each block is drawn, by name.
	layout Layout
	// journal is handed to every node that notes into it, at Start.
	journal *Journal
	// voices are the graph's voices, in the order declared.
	voices []voice
}

// pump moves one wire's values once the graph starts; seen hears each value
// before it is delivered.
type pump func(ctx context.Context, seen func(any))

// Passage is one value crossing a wire: the sending and the receiving block,
// and the wire's kind and port.
type Passage struct {
	From, To string
	Kind     Kind
	Port     string
	Value    any
}

// Listen has fn hear every value on every wire, before the receiving block
// does, so what a value causes is heard after it. Set before Start; fn is
// called from many goroutines and must not wait.
func (g *Graph) Listen(fn func(Passage)) { g.listener = fn }

// voice is one voice the graph speaks in: its name and the block that speaks.
type voice struct {
	name    string
	speaker any
}

// VoiceMaker is a block that makes a voice of its own for the game, kept on
// the key that pays, rather than speak in a provider's built-in voice.
type VoiceMaker interface {
	MakesVoice()
}

// MakesVoices reports whether a block of the graph makes a voice of its own.
func (g *Graph) MakesVoices() bool {
	for _, n := range g.nodes {
		if _, ok := n.(VoiceMaker); ok {
			return true
		}
	}
	return false
}

// Speaks declares one voice the graph speaks in, by name, and the block that
// speaks in it, so whoever builds a game sees which voices there are to
// choose.
func (g *Graph) Speaks(name string, speaker any) {
	g.voices = append(g.voices, voice{name: name, speaker: speaker})
}

// VoiceSlot is one voice the graph speaks in: its name, and whether a block
// that makes a voice of its own feeds the block that speaks it (Maker).
type VoiceSlot struct {
	Name  string
	Maker bool
}

// Voices are the voices the graph speaks in, in the order declared.
func (g *Graph) Voices() []VoiceSlot {
	out := make([]VoiceSlot, 0, len(g.voices))
	for _, v := range g.voices {
		slot := VoiceSlot{Name: v.name}
		for _, e := range g.edges {
			if _, maker := e.From.(VoiceMaker); maker && e.To == v.speaker {
				slot.Maker = true
			}
		}
		out = append(out, slot)
	}
	return out
}

// setting is a field of the game as a block reads it, for the drawing: the
// block holds the value from the start, so nothing flows.
type setting struct {
	name, field string
}

func (s *setting) NodeName() string     { return s.name }
func (s *setting) SettingField() string { return s.field }

// Setting draws a field of the game, as its author set it, reaching the block
// that reads it, and keeps its value for the reader to inspect. The block has
// the value already, from its configuration; this only shows where it goes.
func (g *Graph) Setting(dst any, field, value string) {
	src := &setting{name: field + ">" + NodeName(dst), field: field}
	g.connect(src, dst, KindSetting, func(context.Context, func(any)) {})
	g.inspector.observe(src, dst, KindSetting, value)
}

// UseJournal is where the graph's nodes note what happened; set before Start.
func (g *Graph) UseJournal(j *Journal) { g.journal = j }

type Edge struct {
	From, To any
	Kind     Kind
	// Port names the input it reaches where a block takes two of one kind
	// from the same source, so the drawing keeps them apart; empty: the
	// kind says it.
	Port string
}

func NewGraph(name string) *Graph { return &Graph{Name: name, inspector: newInspector()} }

func NodeName(n any) string {
	if named, ok := n.(Named); ok {
		return named.NodeName()
	}
	return fmt.Sprintf("%T", n)
}

// Track registers a node that has no edges yet, so the graph still starts it.
func (g *Graph) Track(n any) { g.track(n) }

func (g *Graph) track(n any) {
	for _, existing := range g.nodes {
		if existing == n {
			return
		}
	}
	g.nodes = append(g.nodes, n)
}

func (g *Graph) connect(src, dst any, kind Kind, p pump) {
	g.track(src)
	g.track(dst)
	g.edges = append(g.edges, Edge{From: src, To: dst, Kind: kind})
	g.pumps = append(g.pumps, p)
}

func pumpChan[T any](ctx context.Context, src <-chan T, dst chan<- T, seen func(any)) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-src:
			if !ok {
				return
			}
			if seen != nil {
				seen(v)
			}
			select {
			case <-ctx.Done():
				return
			case dst <- v:
			}
		}
	}
}

func (g *Graph) ConnectAudioOut(src AudioOut, dst AudioIn) {
	stream := src.AudioOutPort()
	g.connect(src, dst, KindAudio, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.AudioInPort(), seen)
	})
}

func (g *Graph) ConnectTextOut(src TextOut, dst TextIn) {
	stream := src.TextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.TextInPort(), seen)
	})
}

func (g *Graph) ConnectSecondaryTextOut(src SecondaryTextOut, dst TextIn) {
	stream := src.SecondaryTextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.TextInPort(), seen)
	})
}

// ConnectPlayerLines wires the player's words, as a conversation understood
// them, into a block that takes streamed text.
func (g *Graph) ConnectPlayerLines(src PlayerLinesOut, dst StreamIn) {
	stream := src.PlayerLinesOutPort()
	g.connect(src, dst, KindStream, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.StreamInPort(), seen)
	})
}

// ConnectField wires one field of a structured reply into a block's text
// input: the wire takes the field, so a reply with several feeds several
// blocks, each the part it reads. A field the reply's schema lacks is a
// wiring mistake, caught where the graph is built.
func (g *Graph) ConnectField(src StructuredOut, field string, dst TextIn) {
	g.connectField(src, field, dst, dst.TextInPort())
}

// ConnectFieldToSecondary wires one field of a structured reply into a
// block's second text input.
func (g *Graph) ConnectFieldToSecondary(src StructuredOut, field string, dst SecondaryTextIn) {
	g.connectField(src, field, dst, dst.SecondaryTextInPort())
}

func (g *Graph) connectField(src StructuredOut, field string, dst any, in chan<- string) {
	if !src.HasField(field) {
		panic(fmt.Sprintf("ports: %s has no field %q to wire to %s", NodeName(src), field, NodeName(dst)))
	}
	stream := src.StructuredOutPort()
	fields := make(chan string)
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go func() {
			defer close(fields)
			for reply := range stream {
				if value, ok := fieldOf(reply, field); ok {
					select {
					case fields <- value:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
		go pumpChan(ctx, fields, in, seen)
	})
	g.edges[len(g.edges)-1].Port = field
}

// fieldOf is one field of a JSON object as text: a string as it is, any
// other value as JSON; false when the reply has no such field.
func fieldOf(reply, field string) (string, bool) {
	var object map[string]json.RawMessage
	if json.Unmarshal([]byte(reply), &object) != nil {
		return "", false
	}
	raw, ok := object[field]
	if !ok {
		return "", false
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text, true
	}
	return string(raw), true
}

// ConnectFieldToVoice wires one field of a structured reply into the voice a
// conversation speaks in, by name.
func (g *Graph) ConnectFieldToVoice(src StructuredOut, field string, dst VoiceIn) {
	g.connectField(src, field, dst, dst.VoiceInPort())
}

// ConnectFieldToFallbackVoice wires one field of a structured reply into the
// voice a conversation falls back to when its own is refused, by name.
func (g *Graph) ConnectFieldToFallbackVoice(src StructuredOut, field string, dst FallbackVoiceIn) {
	g.connectField(src, field, dst, dst.FallbackVoiceInPort())
	g.edges[len(g.edges)-1].Port = "fallback voice"
}

// ConnectFailureToVoice wires a call's failure into a conversation's voice
// as no voice (""): the speaker waits for none and speaks in the voice it is
// built with.
func (g *Graph) ConnectFailureToVoice(src FailureOut, dst VoiceIn) {
	stream, voice := src.FailureOutPort(), dst.VoiceInPort()
	none := make(chan string)
	g.connect(src, dst, KindFailure, func(ctx context.Context, seen func(any)) {
		go func() {
			defer close(none)
			for failure := range stream {
				seen(failure)
				select {
				case none <- "":
				case <-ctx.Done():
					return
				}
			}
		}()
		// The failure is what crossed, not the empty name made of it.
		go pumpChan(ctx, none, voice, func(any) {})
	})
	g.edges[len(g.edges)-1].Port = "voice"
}

// ConnectStructured wires a structured reply whole, as JSON, into a block
// that takes text, such as a sink a client reads it from.
func (g *Graph) ConnectStructured(src StructuredOut, dst TextIn) {
	stream := src.StructuredOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.TextInPort(), seen)
	})
}

// ConnectVoiceOut wires a voice, by id, into the conversation that speaks in it.
func (g *Graph) ConnectVoiceOut(src TextOut, dst VoiceIn) {
	stream, voice := src.TextOutPort(), dst.VoiceInPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, voice, seen)
	})
	g.edges[len(g.edges)-1].Port = "voice"
}

// ConnectSecondaryToSecondary wires a block's second text output into
// another's second text input.
func (g *Graph) ConnectSecondaryToSecondary(src SecondaryTextOut, dst SecondaryTextIn) {
	stream := src.SecondaryTextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.SecondaryTextInPort(), seen)
	})
	g.edges[len(g.edges)-1].Port = "secondary"
}

// ConnectTextOutToSecondary wires text into a block's second text input.
func (g *Graph) ConnectTextOutToSecondary(src TextOut, dst SecondaryTextIn) {
	stream := src.TextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.SecondaryTextInPort(), seen)
	})
}

// ConnectPlayerText wires what the player types into a spoken conversation.
func (g *Graph) ConnectPlayerText(src TextOut, dst PlayerTextIn) {
	stream := src.TextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.PlayerTextInPort(), seen)
	})
}

// ConnectOpening wires the cue that opens the game.
func (g *Graph) ConnectOpening(src TextOut, dst OpeningIn) {
	stream := src.TextOutPort()
	g.connect(src, dst, KindText, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.OpeningInPort(), seen)
	})
}

// ConnectFailure wires a block's failure output to a block that takes
// failures whole, such as an error sink or the problem sink.
func (g *Graph) ConnectFailure(src FailureOut, dst FailureIn) {
	stream := src.FailureOutPort()
	g.connect(src, dst, KindFailure, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.FailureInPort(), seen)
	})
}

// ConnectStreamOut wires streamed text, which only a block taking a stream accepts.
func (g *Graph) ConnectStreamOut(src StreamOut, dst StreamIn) {
	stream := src.StreamOutPort()
	g.connect(src, dst, KindStream, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.StreamInPort(), seen)
	})
}

// Shared is resumable state several blocks share, exported once under its own name.
type Shared interface {
	Named
	Resumable
}

// Share registers shared state, so ExportState and RestoreState reach it.
func (g *Graph) Share(s Shared) { g.shared = append(g.shared, s) }

func (g *Graph) ConnectImageOut(src ImageOut, dst ImageIn) {
	stream := src.ImageOutPort()
	g.connect(src, dst, KindImage, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.ImageInPort(), seen)
	})
}

// ConnectTranscript wires a live conversation's transcript, both speakers.
func (g *Graph) ConnectTranscript(src TranscriptOut, dst TranscriptIn) {
	stream := src.TranscriptOutPort()
	g.connect(src, dst, KindTranscript, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.TranscriptInPort(), seen)
	})
}

// ConnectInjectionOut wires text put into a live conversation from the side.
func (g *Graph) ConnectInjectionOut(src InjectionOut, dst InjectionIn) {
	stream := src.InjectionOutPort()
	g.connect(src, dst, KindInjection, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.InjectionInPort(), seen)
	})
}

// ConnectRequest wires the requests of a live conversation's character to
// the block that answers them.
func (g *Graph) ConnectRequest(src RequestOut, dst RequestIn) {
	stream := src.RequestOutPort()
	g.connect(src, dst, KindRequest, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.RequestInPort(), seen)
	})
}

// ConnectState wires a block's report on itself, which is how the init stem reaches the gate.
func (g *Graph) ConnectState(src StateOut, dst StateIn) {
	stream := src.StateOutPort()
	g.connect(src, dst, KindState, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.StateInPort(), seen)
	})
}

func (g *Graph) ConnectPropsOut(src PropsOut, dst PropsIn) {
	stream := src.PropsOutPort()
	g.connect(src, dst, KindProps, func(ctx context.Context, seen func(any)) {
		go pumpChan(ctx, stream, dst.PropsInPort(), seen)
	})
}

// Start launches blocks, then pumps; subscribing at Connect time stops an early emitter outrunning consumers.
func (g *Graph) Start(ctx context.Context) {
	// Waiters learn their counts before anything can arrive.
	for _, n := range g.nodes {
		incoming := 0
		for _, e := range g.edges {
			if e.To == n && e.Kind == KindState {
				incoming++
			}
		}
		if gate, ok := n.(Gatekeeper); ok {
			gate.ExpectReporters(incoming)
		}
		if held, ok := n.(Releasable); ok {
			held.ExpectReleases(incoming)
		}
	}

	for _, n := range g.nodes {
		if j, ok := n.(Journaling); ok {
			j.UseJournal(g.journal)
		}
	}
	for _, n := range g.nodes {
		if s, ok := n.(Starter); ok {
			s.Start(WithNode(ctx, NodeName(n)))
		}
	}
	for i, p := range g.pumps {
		p(ctx, g.watch(g.edges[i]))
	}
}

// Validate checks completeness, which the type system cannot: required edges present, nothing stranded.
func (g *Graph) Validate() error {
	var problems []string

	for _, n := range g.nodes {
		req, ok := n.(RequiresInputs)
		if !ok {
			continue
		}
		for _, kind := range req.RequiredInputs() {
			if !g.hasIncoming(n, kind) {
				problems = append(problems,
					fmt.Sprintf("%s has no incoming %s edge", NodeName(n), kind))
			}
		}
	}

	for _, n := range g.nodes {
		req, ok := n.(RequiresOutputs)
		if !ok {
			continue
		}
		for _, kind := range req.RequiredOutputs() {
			if !g.hasOutgoing(n, kind) {
				problems = append(problems,
					fmt.Sprintf("nothing consumes %s on %s", kind, NodeName(n)))
			}
		}
	}

	for _, n := range g.nodes {
		if g.hasAnyIncoming(n) || g.hasAnyOutgoing(n) {
			continue
		}
		// A lone gate is a genre that needs no preparation.
		if _, isGate := n.(Gatekeeper); isGate {
			continue
		}
		problems = append(problems, fmt.Sprintf("%s is connected to nothing", NodeName(n)))
	}

	for _, n := range g.nodes {
		if _, isGate := n.(Gatekeeper); isGate {
			continue
		}
		if !g.reachable(n) {
			problems = append(problems,
				fmt.Sprintf("%s is unreachable from any source", NodeName(n)))
		}
	}

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("graph %q invalid:\n  - %s", g.Name, strings.Join(problems, "\n  - "))
}

// hasIncoming counts a failure edge as text, as one into a text input
// carries the failed call's input.
func (g *Graph) hasIncoming(n any, kind Kind) bool {
	for _, e := range g.edges {
		if e.To == n && (e.Kind == kind || kind == KindText && e.Kind == KindFailure) {
			return true
		}
	}
	return false
}

func (g *Graph) hasOutgoing(n any, kind Kind) bool {
	for _, e := range g.edges {
		if e.From == n && e.Kind == kind {
			return true
		}
	}
	return false
}

func (g *Graph) hasAnyIncoming(n any) bool {
	for _, e := range g.edges {
		if e.To == n {
			return true
		}
	}
	return false
}

func (g *Graph) hasAnyOutgoing(n any) bool {
	for _, e := range g.edges {
		if e.From == n {
			return true
		}
	}
	return false
}

// reachableFromSources walks forward from every node with no inbound edge,
// and from every origin.
func (g *Graph) reachableFromSources() []any {
	seen := map[any]bool{}
	var walk func(n any)
	walk = func(n any) {
		if seen[n] {
			return
		}
		seen[n] = true
		for _, e := range g.edges {
			if e.From == n {
				walk(e.To)
			}
		}
	}
	for _, n := range g.nodes {
		if _, origin := n.(Origin); origin || !g.hasAnyIncoming(n) {
			walk(n)
		}
	}
	out := make([]any, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	return out
}

func (g *Graph) reachable(target any) bool {
	for _, n := range g.reachableFromSources() {
		if n == target {
			return true
		}
	}
	return false
}

// Describe renders the wiring as text.
func (g *Graph) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "graph %q\n", g.Name)
	for _, e := range g.edges {
		fmt.Fprintf(&b, "  %-22s --%s--> %s\n", NodeName(e.From), e.Kind, NodeName(e.To))
	}
	return b.String()
}

// ExportState collects every resumable block's state, keyed by node name.
func (g *Graph) ExportState() map[string]string {
	state := map[string]string{}
	for name, r := range g.resumables() {
		if v := r.ExportState(); v != "" {
			state[name] = v
		}
	}
	return state
}

// resumables are the resumable blocks and the shared state, by name.
func (g *Graph) resumables() map[string]Resumable {
	all := map[string]Resumable{}
	for _, n := range g.nodes {
		if r, ok := n.(Resumable); ok {
			all[NodeName(n)] = r
		}
	}
	for _, s := range g.shared {
		all[s.NodeName()] = s
	}
	return all
}

// RestoreState errors on an unknown name: the wiring changed under a stored session, so it must invalidate.
func (g *Graph) RestoreState(state map[string]string) error {
	known := g.resumables()

	var unknown []string
	for name := range state {
		if _, found := known[name]; !found {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return fmt.Errorf("graph %q has no resumable block named %s; the wiring changed under this session",
			g.Name, strings.Join(unknown, ", "))
	}

	for name, r := range known {
		if v, found := state[name]; found {
			r.RestoreState(v)
		}
	}
	return nil
}

// Sinks is the genre's event schema, read off the wiring so it cannot drift
// from it. Several sinks may share a stream, as error sinks of different
// codes share `error`.
func (g *Graph) Sinks() []Sink {
	var sinks []Sink
	for _, n := range g.nodes {
		if sink, ok := n.(Sink); ok {
			sinks = append(sinks, sink)
		}
	}
	return sinks
}

// Topology is the wiring in drawable form; showing players how a turn is assembled is part of the product.
type Topology struct {
	// Name is the genre; Title is this particular game.
	Name  string         `json:"name"`
	Title string         `json:"title,omitempty"`
	Nodes []TopologyNode `json:"nodes"`
	Edges []TopologyEdge `json:"edges"`
	// Inputs and Imagery are stated by the genre; a client picks its controls and layout from them.
	Inputs  []string `json:"inputs"`
	Imagery string   `json:"imagery"`
	// Display are the genre's own choices in how the game is shown, for the
	// client's settings; most genres have none.
	Display []DisplayOption `json:"display,omitempty"`
	// Switches are the toggles that turn a block of this wiring off and on
	// during play, such as images where a block makes pictures; a client
	// offers only these.
	Switches []string `json:"switches"`
	// Theme and Language come from the session's spec, for the playback-engine to apply.
	Theme    string `json:"theme,omitempty"`
	Language string `json:"language,omitempty"`
	// StatusLabels name the status fields in the player's language, by the
	// game's own names; a field without one shows its name.
	StatusLabels map[string]string `json:"statusLabels,omitempty"`
	// Dev lets a developer rearrange the drawing and copy the layout back into code.
	Dev bool `json:"dev,omitempty"`
	// Seats are the live conversations a browser opens, one connection each,
	// by the seat it names when it connects; empty is one conversation, the
	// default seat.
	Seats []string `json:"seats,omitempty"`
}

type TopologyNode struct {
	Name string `json:"name"`
	Role string `json:"role"`
	// Field is the game field a setting stands for, such as "voiceStyle".
	Field string `json:"field,omitempty"`
	// Place is where the block is drawn; a block the layout misses has none.
	Place *Place `json:"place,omitempty"`
}

// Place is a block's centre in the drawing, in its own units: x runs left to
// right, y top to bottom.
type Place struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Layout places a genre's blocks by name. A wiring changes only with code, so
// its drawing is placed by hand, in a reading order a person chose.
type Layout map[string]Place

// Arrange gives the graph its drawing.
func (g *Graph) Arrange(layout Layout) { g.layout = layout }

type TopologyEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"`
	// Port tells two wires of one kind between the same blocks apart.
	Port string `json:"port,omitempty"`
}

func (g *Graph) Topology() Topology {
	// Inputs is left for the genre to fill.
	t := Topology{Name: g.Name, Inputs: []string{}}
	for _, n := range g.nodes {
		node := TopologyNode{Name: NodeName(n), Role: g.role(n)}
		if s, ok := n.(GameSetting); ok {
			node.Field = s.SettingField()
		}
		if place, ok := g.layout[node.Name]; ok {
			node.Place = &place
		}
		t.Nodes = append(t.Nodes, node)
	}
	for _, e := range g.edges {
		t.Edges = append(t.Edges, TopologyEdge{
			From: NodeName(e.From),
			To:   NodeName(e.To),
			Kind: e.Kind.String(),
			Port: e.Port,
		})
	}
	return t
}

// role ignores control edges: a microphone with a release wired in is still a source.
func (g *Graph) role(n any) string {
	// A gate is drawn as such, whatever its edges: it is where the init stem joins the turn loop.
	if _, isGate := n.(Gatekeeper); isGate {
		return "gate"
	}
	// A field of the game is an input, whatever reads it.
	if _, isSetting := n.(GameSetting); isSetting {
		return "setting"
	}

	in, out, onlyFailures := false, false, true
	for _, e := range g.edges {
		if e.Kind == KindState {
			continue
		}
		if e.To == n {
			in = true
			onlyFailures = onlyFailures && e.Kind == KindFailure
		}
		if e.From == n {
			out = true
		}
	}

	_, player := n.(PlayerInput)
	switch {
	// Only the player's inputs are sources; a block without inputs that
	// makes something itself is drawn as a block.
	case !in && out && player:
		return "source"
	// A sink that only failures reach: where a block's failed call goes.
	case in && !out && onlyFailures:
		return "failure"
	case in && !out:
		return "sink"
	default:
		return "block"
	}
}

// Mermaid renders the wiring as a flowchart for the project's documentation.
func (g *Graph) Mermaid() string {
	var b strings.Builder
	b.WriteString("graph TB\n")
	for _, n := range g.nodes {
		name := NodeName(n)
		switch g.role(n) {
		case "source":
			fmt.Fprintf(&b, "  %s[/%s/]\n", id(name), name)
		case "sink", "failure":
			fmt.Fprintf(&b, "  %s[\\%s\\]\n", id(name), name)
		case "gate":
			fmt.Fprintf(&b, "  %s{{%s}}\n", id(name), name)
		default:
			fmt.Fprintf(&b, "  %s([%s])\n", id(name), name)
		}
	}
	for _, e := range g.edges {
		fmt.Fprintf(&b, "  %s -- %s --> %s\n", id(NodeName(e.From)), e.Kind, id(NodeName(e.To)))
	}
	return b.String()
}

func id(name string) string { return strings.ReplaceAll(name, "-", "_") }

// watch hears the values on one wire: for the inspector, and for whoever listens.
func (g *Graph) watch(e Edge) func(any) {
	from, to := NodeName(e.From), NodeName(e.To)
	return func(v any) {
		g.inspector.observe(e.From, e.To, e.Kind, v)
		if g.listener != nil {
			g.listener(Passage{From: from, To: to, Kind: e.Kind, Port: e.Port, Value: v})
		}
	}
}

type nodeKey struct{}

// WithNode names the block a context belongs to. Each block starts under its
// own name, so whatever it calls can tell who called.
func WithNode(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, nodeKey{}, name)
}

// NodeOf is the block a context belongs to, "" for none.
func NodeOf(ctx context.Context) string {
	name, _ := ctx.Value(nodeKey{}).(string)
	return name
}

// ObserveUsage merges every block's spending reports into one stream, by introspection like ObserveStates.
func (g *Graph) ObserveUsage(ctx context.Context) <-chan Usage {
	out := make(chan Usage, 128)

	var wg sync.WaitGroup
	for _, n := range g.nodes {
		reporter, ok := n.(UsageOut)
		if !ok {
			continue
		}
		wg.Add(1)
		go func(stream <-chan Usage) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case used, alive := <-stream:
					if !alive {
						return
					}
					select {
					case out <- used:
					case <-ctx.Done():
						return
					}
				}
			}
		}(reporter.UsageOutPort())
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// ObserveStates merges every block's state reports by introspection; the gate takes its selection via edges.
func (g *Graph) ObserveStates(ctx context.Context) <-chan State {
	out := make(chan State, 128)

	var wg sync.WaitGroup
	for _, n := range g.nodes {
		reporter, ok := n.(StateOut)
		if !ok {
			continue
		}
		wg.Add(1)
		go func(stream <-chan State) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case state, alive := <-stream:
					if !alive {
						return
					}
					select {
					case out <- state:
					case <-ctx.Done():
						return
					}
				}
			}
		}(reporter.StateOutPort())
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
