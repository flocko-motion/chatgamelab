package ports

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// The last few values through a node, kept so a reader can ask what a block
// actually did rather than inferring it from the conversation. Small on
// purpose: this is a window, not a log, and the event stream is where a full
// record belongs.
const (
	recentPerPort = 3
	valueLimit    = 400
)

// Sample is one value seen on an edge.
type Sample struct {
	// At is when the value crossed, because "the last three" says nothing about
	// whether they arrived seconds or minutes apart.
	At    time.Time `json:"at"`
	Kind  string    `json:"kind"`
	Value string    `json:"value"`
	// Peer is the block at the other end, which is what makes a sample
	// meaningful: "text from rephrase" says more than "text".
	Peer string `json:"peer"`
}

// NodeDetail is everything the graph knows about one node.
type NodeDetail struct {
	Name    string   `json:"name"`
	Role    string   `json:"role"`
	Type    string   `json:"type"`
	Inputs  []Sample `json:"inputs"`
	Outputs []Sample `json:"outputs"`
}

type inspector struct {
	mu      sync.Mutex
	inputs  map[any][]Sample
	outputs map[any][]Sample
	// edges is keyed by the triple that identifies one, rather than by position:
	// an index would shift the moment a genre gains a wire.
	edges map[edgeKey][]Sample
}

type edgeKey struct {
	from, to, kind string
}

func newInspector() *inspector {
	return &inspector{
		inputs:  map[any][]Sample{},
		outputs: map[any][]Sample{},
		edges:   map[edgeKey][]Sample{},
	}
}

func (i *inspector) observe(src, dst any, kind Kind, value any) {
	sample := Sample{At: time.Now().UTC(), Kind: kind.String(), Value: describe(value)}

	i.mu.Lock()
	defer i.mu.Unlock()

	out := sample
	out.Peer = NodeName(dst)
	i.outputs[src] = appendRecent(i.outputs[src], out)

	in := sample
	in.Peer = NodeName(src)
	i.inputs[dst] = appendRecent(i.inputs[dst], in)

	key := edgeKey{from: NodeName(src), to: NodeName(dst), kind: kind.String()}
	i.edges[key] = appendRecent(i.edges[key], sample)
}

func appendRecent(samples []Sample, sample Sample) []Sample {
	samples = append(samples, sample)
	if len(samples) > recentPerPort {
		samples = samples[len(samples)-recentPerPort:]
	}
	return samples
}

// describe renders a value for a human, cut to a modal's size.
func describe(value any) string { return truncate(Describe(value)) }

// Describe renders a value whole, as text. Media is summarised rather than
// carried: a reader wants to know that audio went past and how much of it.
func Describe(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case Piece:
		switch typed {
		case PieceClose:
			return "(end of reply)"
		case PieceDiscard:
			return "(discard the open reply)"
		}
		if name, opens := typed.Opens(); opens {
			return "(open reply " + name + ")"
		}
		return string(typed)
	case Injection:
		return string(typed.Kind) + ": " + typed.Text
	case Request:
		if typed.By != "" {
			return fmt.Sprintf("answered by %s after %.1f s: %s", typed.By, typed.Waited.Seconds(), typed.Answer)
		}
		return "the character asks for help (" + typed.ID + ")"
	case Fragment:
		return typed.Speaker + ": " + typed.Text
	case AudioChunk:
		return fmt.Sprintf("audio, %d bytes", len(typed))
	case ImageData:
		return fmt.Sprintf("image, %d bytes", len(typed.Bytes))
	case PropMap:
		return fmt.Sprint(map[string]string(typed))
	case State:
		if typed.Failed() {
			return fmt.Sprintf("%s, after a failed call (%s): %s", typed.Phase, typed.Reason, typed.Message)
		}
		return string(typed.Phase)
	case Failure:
		return fmt.Sprintf("%s: %s\nthe input it was given: %s", typed.Reason, typed.Message, typed.Input)
	case Usage:
		return typed.Model
	default:
		return fmt.Sprint(value)
	}
}

func truncate(s string) string {
	if len(s) <= valueLimit {
		return s
	}
	return s[:valueLimit] + "…"
}

// Inspect reports what the graph knows about one node, or false if the wiring
// has no such block.
func (g *Graph) Inspect(name string) (NodeDetail, bool) {
	for _, n := range g.nodes {
		if NodeName(n) != name {
			continue
		}

		g.inspector.mu.Lock()
		// Empty rather than nil: a sink has no outputs and a source has no
		// inputs, and a client that reads a list should be handed a list.
		detail := NodeDetail{
			Name:    name,
			Role:    g.role(n),
			Type:    strings.TrimPrefix(fmt.Sprintf("%T", n), "*blocks."),
			Inputs:  append(make([]Sample, 0, recentPerPort), g.inspector.inputs[n]...),
			Outputs: append(make([]Sample, 0, recentPerPort), g.inspector.outputs[n]...),
		}
		g.inspector.mu.Unlock()
		return detail, true
	}
	return NodeDetail{}, false
}

// EdgeDetail is what one wire has carried.
type EdgeDetail struct {
	From   string   `json:"from"`
	To     string   `json:"to"`
	Kind   string   `json:"kind"`
	Recent []Sample `json:"recent"`
}

// InspectEdge reports the last few values a wire carried, or false if the
// wiring has no such edge.
func (g *Graph) InspectEdge(from, to, kind string) (EdgeDetail, bool) {
	known := false
	for _, e := range g.edges {
		if NodeName(e.From) == from && NodeName(e.To) == to && e.Kind.String() == kind {
			known = true
			break
		}
	}
	if !known {
		return EdgeDetail{}, false
	}

	g.inspector.mu.Lock()
	defer g.inspector.mu.Unlock()
	return EdgeDetail{
		From:   from,
		To:     to,
		Kind:   kind,
		Recent: append(make([]Sample, 0, recentPerPort), g.inspector.edges[edgeKey{from, to, kind}]...),
	}, true
}
