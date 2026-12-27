package engine

import (
	"strings"
	"sync"

	"engine/internal/blocks"
	"engine/internal/ports"
)

// TextDiscard on the text stream drops the open utterance; an empty value closes it.
const TextDiscard = string(ports.PieceDiscard)

// AudioDiscard, an empty audio frame, drops the speech playing and queued.
var AudioDiscard = string(ports.AudioDiscard)

// TextReplace starts a value that replaces the open utterance's text.
const TextReplace = string(ports.PieceReplace)

// TextOpen starts a value that names the utterance that follows; an image
// event for that utterance carries the same name (Picture).
const TextOpen = string(ports.PieceOpen)

// Picture is the value of an image event that belongs to one utterance, as
// JSON. Any other image event's value is the image itself.
type Picture = blocks.Picture

// Snapshot is everything a client needs to rebuild its view without having
// watched the session happen — which is what a page reload is.
//
// It carries current values rather than a log: the latest phase per block, the
// running cost, the status fields. History is separate, because the
// conversation is a sequence and these are not.
type Snapshot struct {
	// Started is false while the init stem is still running.
	Started bool `json:"started"`
	// Phases is what each block is doing, keyed by node name.
	Phases map[string]string `json:"phases"`
	// Props are the status values a genre tracks.
	Props map[string]string `json:"props"`
	Usage UsageReport       `json:"usage"`
	// Conversation is where a live genre's conversation stands: waiting to be
	// opened, running, or let go. Empty for a genre that holds none.
	//
	// It is here rather than on the stream because it is the one thing a
	// reloading page cannot be shown: the invitation to connect was sent while
	// that page did not exist, and a live connection cannot be replayed. A page
	// that is not told sits waiting for a moment that has already passed.
	Conversation string `json:"conversation,omitempty"`

	// Settled is what the session runs on.
	Settled *Settled `json:"settled,omitempty"`
	// Text is the text length and style the game tells in.
	Text SessionText `json:"text"`
	// Over is the game's end, so a reloading page shows it instead of the controls.
	Over *Over `json:"over,omitempty"`
}

// recorder keeps what a reloading client will ask for. The engine holds it
// because the client cannot: a session outlives any one page.
type recorder struct {
	mu sync.Mutex

	phases map[string]string
	props  map[string]string

	// history is the conversation, in order. Audio and phase churn are left out
	// on purpose: they are how a session sounded and felt as it happened, not
	// what it was, and replaying thirty audio frames per utterance into a
	// reloaded page would be neither useful nor cheap.
	history []SessionEvent

	// open is the utterance still streaming on each of spokenStreams, kept
	// whole once closed.
	open map[string]*strings.Builder
	// name is what the utterance on the text stream opened with, until it closes.
	name string

	// over is why the game ended, kept apart and replayed last: a line still
	// on its way when the game ended belongs before it.
	over *SessionEvent
}

// spokenStreams are the streams whose utterances fill in piece by piece, in
// the order one still open is told: the player's line comes before the reply.
var spokenStreams = []string{"said", "text", "text-b"}

// historyStreams is what a reload needs to redraw the conversation.
var historyStreams = map[string]bool{
	"text": true,
	// The second character's lines, where a genre has two, and their names.
	"text-b": true,
	"cast":   true,
	// The player's lines, so a reload replays both speakers.
	"said": true,
	// Why the game is over: its last line.
	StreamOver: true,
	"image":    true,
	"props":    true,
	"error":    true,
	// Phase changes are in here for one reason: the transition back to ready is
	// what says an utterance ended, and without it a replayed conversation runs
	// together into a single paragraph.
	"state": true,
}

const historyLimit = 2000

func newRecorder() *recorder {
	open := make(map[string]*strings.Builder, len(spokenStreams))
	for _, stream := range spokenStreams {
		open[stream] = &strings.Builder{}
	}
	return &recorder{phases: map[string]string{}, props: map[string]string{}, open: open}
}

// record keeps a history event and returns what it kept, to store in order.
// Text is kept as one event per finished utterance, its name before it and the close after.
func (r *recorder) record(e SessionEvent) []SessionEvent {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !historyStreams[e.Stream] {
		return nil
	}
	if e.Stream == StreamOver {
		r.over = &e
		return []SessionEvent{e}
	}
	kept := []SessionEvent{e}
	if open, spoken := r.open[e.Stream]; spoken {
		if name, opens := ports.Piece(e.Value).Opens(); opens && e.Stream == "text" {
			r.name = name
			return nil
		}
		if replacement, ok := strings.CutPrefix(e.Value, TextReplace); ok {
			open.Reset()
			open.WriteString(replacement)
			return nil
		}
		switch e.Value {
		case TextDiscard:
			open.Reset()
			return nil
		case "":
			kept = r.finish(e.Stream)
		default:
			kept = nil
			if e.Stream == "said" && open.Len() == 0 {
				// The player's line ends the reply before it, as on the page, so
				// the history tells the conversation in the order it was had.
				kept = append(r.finish("text"), r.finish("text-b")...)
			}
			open.WriteString(e.Value)
		}
	}
	r.history = append(r.history, kept...)
	r.trim()
	return kept
}

// finish ends the utterance open on a stream and returns it as the history
// keeps it: its name, its text, the close. Nothing open is nothing kept.
// Called with mu held.
func (r *recorder) finish(stream string) []SessionEvent {
	open := r.open[stream]
	if open.Len() == 0 {
		return nil
	}
	var kept []SessionEvent
	if stream == "text" && r.name != "" {
		kept = append(kept, SessionEvent{Stream: stream, Value: TextOpen + r.name})
		r.name = ""
	}
	kept = append(kept, SessionEvent{Stream: stream, Value: open.String()}, SessionEvent{Stream: stream})
	open.Reset()
	return kept
}

// restore takes a stored history back, with the status values its last
// props event carried.
func (r *recorder) restore(history []SessionEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range history {
		if !historyStreams[e.Stream] {
			continue
		}
		if e.Stream == StreamOver {
			r.over = &e
			continue
		}
		r.history = append(r.history, e)
		if e.Stream != "props" {
			continue
		}
		if props := readProps(e.Value); props != nil {
			r.props = props
		}
	}
	r.trim()
}

// trim keeps the newest events. A conversation long enough to hit the limit
// has lost nothing a player would scroll back to. Called with mu held.
func (r *recorder) trim() {
	cut := len(r.history) - historyLimit
	if cut <= 0 {
		return
	}
	// The oldest utterance keeps its name, or its picture would not find it.
	if _, opens := ports.Piece(r.history[cut-1].Value).Opens(); opens {
		cut--
	}
	r.history = r.history[cut:]
}

// unfinished is the text still streaming, which the player sees already.
func (r *recorder) unfinished() []SessionEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []SessionEvent
	for _, stream := range spokenStreams {
		if text := r.open[stream].String(); text != "" {
			out = append(out, SessionEvent{Stream: stream, Value: text})
		}
	}
	return out
}

func (r *recorder) recordPhase(node, phase string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.phases[node] = phase
}

func (r *recorder) recordProps(props map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.props = props
}

func (r *recorder) snapshot(started bool, usage UsageReport, conversation string) Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()

	phases := make(map[string]string, len(r.phases))
	for node, phase := range r.phases {
		phases[node] = phase
	}
	props := make(map[string]string, len(r.props))
	for key, value := range r.props {
		props[key] = value
	}
	return Snapshot{
		Started:      started,
		Phases:       phases,
		Props:        props,
		Usage:        usage,
		Conversation: conversation,
	}
}

func (r *recorder) replay() []SessionEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Empty rather than nil: a session nobody has spoken in yet still has a
	// history, and it is an empty one. A nil slice encodes as JSON null, which
	// a client iterating what it was handed cannot read.
	out := append(make([]SessionEvent, 0, len(r.history)+2), r.history...)
	if r.name != "" {
		// The page gets the rest of the utterance under way live; its name
		// went out before the page was there.
		out = append(out, SessionEvent{Stream: "text", Value: TextOpen + r.name})
	}
	if r.over != nil {
		out = append(out, *r.over)
	}
	return out
}

// conversed says a stored history holds something said by either side: the
// game had begun, since nobody speaks before the gate opens.
func conversed(history []SessionEvent) bool {
	for _, e := range history {
		if _, opens := ports.Piece(e.Value).Opens(); opens {
			continue
		}
		if (e.Stream == "text" || e.Stream == "text-b" || e.Stream == "said") && e.Value != "" {
			return true
		}
	}
	return false
}
