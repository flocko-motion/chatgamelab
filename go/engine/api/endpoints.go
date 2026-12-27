package api

import (
	"context"
	"fmt"
	"time"

	schemafapi "github.com/flocko-motion/schemaf/api"

	"engine"
)

// CreateRequest is what the playback-engine sends to start a session.
type CreateRequest struct {
	// Game or Share names what to play: a game, or a share token.
	Game  string `json:"game,omitempty"`
	Share string `json:"share,omitempty"`
	// Player and Request come from the page a share is embedded in, for a
	// share whose host says yes to every start: the host's ID of its visitor
	// and of this request. The serving side passes them to the host.
	Player  string `json:"player,omitempty"`
	Request string `json:"request,omitempty"`
	// Language is the player's, as the playback-engine knows it.
	Language string `json:"language,omitempty"`
	// Once is a key the playback-engine makes for one intent to start, so a
	// repeat within OnceWindow answers the same session.
	Once string `json:"once"`
	// Mode is the player's wish, live or rounds, for a game whose genre
	// plays both on the offers at hand; without one, it plays live. A wish,
	// never a lock.
	Mode engine.Mode `json:"mode,omitempty"`
	// Offer names the key share the player wishes to pay, by its offer's ID;
	// without one, or with one that cannot pay, the first that can pays.
	Offer string `json:"offer,omitempty"`
	// Wish is the tier, images and sound the player asks for, each optional;
	// what the limits do not allow is fitted to the closest allowed.
	Wish *engine.Wish `json:"wish,omitempty"`
	// Text is the text length and style the player chooses with this start,
	// each optional; TextDefault what the page it plays on sets for players
	// who chose nothing.
	Text        engine.TextChange `json:"text,omitzero"`
	TextDefault engine.Text       `json:"textDefault,omitzero"`
	// PromptOverride adapts the genre's prompts by name before the session
	// starts; whoever serves the engine decides who may.
	PromptOverride map[string]string `json:"promptOverride,omitempty"`
}

// CreateResponse names the session created.
type CreateResponse struct {
	ID string `json:"id"`
}

// SessionRequest names a session.
type SessionRequest struct {
	ID string `path:"id"`
}

// Accepted says the session took the request; what follows comes on its stream.
type Accepted struct{}

// CreateEndpoint starts a session from a game or a share token.
//
// A repeat of the one-time key within ten minutes answers the session the
// first created, to the same caller only.
type CreateEndpoint struct{ API *API }

func (CreateEndpoint) Method() string             { return "POST" }
func (CreateEndpoint) Path() string               { return "/api/engine/sessions" }
func (CreateEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e CreateEndpoint) Handle(ctx context.Context, req CreateRequest) (CreateResponse, error) {
	return e.API.create(ctx, req)
}

// InputRequest is one player action, typed or spoken.
type InputRequest struct {
	ID    string `path:"id"`
	Text  string `json:"text,omitempty"`
	Audio []byte `json:"audio,omitempty"`
}

// InputEndpoint submits one player action, typed or spoken as the genre accepts.
type InputEndpoint struct{ API *API }

func (InputEndpoint) Method() string             { return "POST" }
func (InputEndpoint) Path() string               { return "/api/engine/sessions/{id}/input" }
func (InputEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e InputEndpoint) Handle(ctx context.Context, req InputRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	switch {
	case req.Text != "":
		err = s.Say(req.Text)
	case len(req.Audio) > 0:
		err = s.Speak(req.Audio)
	default:
		return Accepted{}, badRequest("the input carries neither text nor audio")
	}
	if err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// ToggleRequest switches one feature on or off.
type ToggleRequest struct {
	ID     string        `path:"id"`
	Toggle engine.Toggle `json:"toggle"`
	On     bool          `json:"on"`
}

// TogglesEndpoint switches a feature during play, such as pictures off.
type TogglesEndpoint struct{ API *API }

func (TogglesEndpoint) Method() string             { return "POST" }
func (TogglesEndpoint) Path() string               { return "/api/engine/sessions/{id}/toggles" }
func (TogglesEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e TogglesEndpoint) Handle(ctx context.Context, req ToggleRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.SetToggle(req.Toggle, req.On); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// ConstraintFrequencyRequest sets how often a block's calls carry the
// youth-protection rule.
type ConstraintFrequencyRequest struct {
	ID string `path:"id"`
	// Block names a threaded block, such as "expand".
	Block string `json:"block"`
	// Frequency is 1 for every call, up to 10 for every tenth.
	Frequency int `json:"frequency"`
}

// ConstraintFrequencyEndpoint changes a block's constraint frequency during
// play; the session keeps the change.
type ConstraintFrequencyEndpoint struct{ API *API }

func (ConstraintFrequencyEndpoint) Method() string { return "POST" }
func (ConstraintFrequencyEndpoint) Path() string {
	return "/api/engine/sessions/{id}/constraint-frequency"
}
func (ConstraintFrequencyEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e ConstraintFrequencyEndpoint) Handle(ctx context.Context, req ConstraintFrequencyRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.SetConstraintFrequency(req.Block, req.Frequency); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// ConnectRequest carries the browser's offer to talk to the character.
type ConnectRequest struct {
	ID string `path:"id"`
	// SDP is the browser's offer; answering it creates the billed conversation.
	SDP string `json:"sdp"`
	// Seat names the conversation, where a genre holds two (the topology's
	// seats); empty is the first.
	Seat string `json:"seat,omitempty"`
}

// ConnectResponse is the provider's answer to the browser's offer.
type ConnectResponse struct {
	SDP string `json:"sdp"`
}

// ConnectEndpoint brokers the browser's offer to talk to the character.
//
// The provider's id stays server-side, keeping a spendable key and a
// steerable conversation off the client.
type ConnectEndpoint struct{ API *API }

func (ConnectEndpoint) Method() string             { return "POST" }
func (ConnectEndpoint) Path() string               { return "/api/engine/sessions/{id}/connect" }
func (ConnectEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e ConnectEndpoint) Handle(ctx context.Context, req ConnectRequest) (ConnectResponse, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return ConnectResponse{}, err
	}
	if req.SDP == "" {
		return ConnectResponse{}, badRequest("the request carries no SDP offer")
	}
	answer, err := s.Connect(ctx, req.SDP, req.Seat)
	if err != nil {
		return ConnectResponse{}, rejected(err)
	}
	return ConnectResponse{SDP: answer}, nil
}

// PauseEndpoint lets a live conversation go at the player's request, as idling would.
type PauseEndpoint struct{ API *API }

func (PauseEndpoint) Method() string             { return "POST" }
func (PauseEndpoint) Path() string               { return "/api/engine/sessions/{id}/pause" }
func (PauseEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e PauseEndpoint) Handle(ctx context.Context, req SessionRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.Pause(); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// StateEndpoint is where the session stands now.
//
// A reloading page fetches it with the history.
type StateEndpoint struct{ API *API }

func (StateEndpoint) Method() string             { return "GET" }
func (StateEndpoint) Path() string               { return "/api/engine/sessions/{id}/state" }
func (StateEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e StateEndpoint) Handle(ctx context.Context, req SessionRequest) (engine.Snapshot, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.Snapshot{}, err
	}
	return s.Snapshot(), nil
}

// History is the conversation so far, in order.
type History = []engine.SessionEvent

// HistoryEndpoint is the conversation so far, in order.
type HistoryEndpoint struct{ API *API }

func (HistoryEndpoint) Method() string             { return "GET" }
func (HistoryEndpoint) Path() string               { return "/api/engine/sessions/{id}/history" }
func (HistoryEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e HistoryEndpoint) Handle(ctx context.Context, req SessionRequest) (History, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return s.History(), nil
}

// Journal is what happened in a session so far, oldest first.
type Journal = []engine.JournalEntry

// JournalEndpoint is the engine's record of what happened in a session: the
// blocks' phases and problems, the live conversation's life, the clients
// attaching and leaving. It is kept in memory, the latest entries only, and
// each new entry also arrives as a "journal" event.
type JournalEndpoint struct{ API *API }

func (JournalEndpoint) Method() string             { return "GET" }
func (JournalEndpoint) Path() string               { return "/api/engine/sessions/{id}/journal" }
func (JournalEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e JournalEndpoint) Handle(ctx context.Context, req SessionRequest) (Journal, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return s.Journal(), nil
}

// TopologyEndpoint is the session's wiring as data, for a view that draws it.
type TopologyEndpoint struct{ API *API }

func (TopologyEndpoint) Method() string             { return "GET" }
func (TopologyEndpoint) Path() string               { return "/api/engine/sessions/{id}/topology" }
func (TopologyEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e TopologyEndpoint) Handle(ctx context.Context, req SessionRequest) (engine.Topology, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.Topology{}, err
	}
	t := s.Topology()
	t.Dev = e.API.opts.Dev != nil && e.API.opts.Dev()
	return t, nil
}

// OptionsEndpoint is what the player may choose from, and what the session settled on.
type OptionsEndpoint struct{ API *API }

func (OptionsEndpoint) Method() string             { return "GET" }
func (OptionsEndpoint) Path() string               { return "/api/engine/sessions/{id}/options" }
func (OptionsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e OptionsEndpoint) Handle(ctx context.Context, req SessionRequest) (engine.Options, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.Options{}, err
	}
	return s.Options(), nil
}

// NodeRequest names one block of a session.
type NodeRequest struct {
	ID   string `path:"id"`
	Node string `path:"node"`
}

// NodeEndpoint is what one block is and has been doing.
type NodeEndpoint struct{ API *API }

func (NodeEndpoint) Method() string             { return "GET" }
func (NodeEndpoint) Path() string               { return "/api/engine/sessions/{id}/nodes/{node}" }
func (NodeEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e NodeEndpoint) Handle(ctx context.Context, req NodeRequest) (engine.NodeDetail, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.NodeDetail{}, err
	}
	detail, found := s.Inspect(req.Node)
	if !found {
		return engine.NodeDetail{}, schemafapi.Error(schemafapi.ErrNotFound, "not_found",
			fmt.Sprintf("session %q has no block %q", req.ID, req.Node))
	}
	return detail, nil
}

// CompactEndpoint asks a block's thread to compact now, between calls: it
// summarises the thread whatever its fill, the block working meanwhile and
// paying for the summary. A block on no thread is refused.
type CompactEndpoint struct{ API *API }

func (CompactEndpoint) Method() string { return "POST" }
func (CompactEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/compact"
}
func (CompactEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e CompactEndpoint) Handle(ctx context.Context, req NodeRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.Compact(req.Node); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// InjectionRequest is an injection for a block that takes one.
type InjectionRequest struct {
	ID   string `path:"id"`
	Node string `path:"node"`
	// Kind is how the model takes it: "direction", an instruction it
	// follows; "background", knowledge it may use without saying it now;
	// "speech", a line it says in its own words.
	Kind string `json:"kind"`
	// Text is put in as it is written, up to 2,000 characters.
	Text string `json:"text"`
}

// InjectEndpoint passes an injection to a block that takes one, such as an
// observer, which puts it into the conversation it watches. A block that
// takes none is refused, and so are an unknown kind and blank text.
type InjectEndpoint struct{ API *API }

func (InjectEndpoint) Method() string { return "POST" }
func (InjectEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/inject"
}
func (InjectEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e InjectEndpoint) Handle(ctx context.Context, req InjectionRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.Inject(req.Node, req.Kind, req.Text); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// BeatRequest sets an observer's beat.
type BeatRequest struct {
	ID   string `path:"id"`
	Node string `path:"node"`
	// Ms is how long a fragment waits in the pool, 100 to 10,000.
	Ms int `json:"ms"`
}

// BeatEndpoint sets how long an observer's transcript fragments wait before
// they go to its model, during play: a tuning knob, on dev servers only.
type BeatEndpoint struct{ API *API }

func (BeatEndpoint) Method() string { return "POST" }
func (BeatEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/beat"
}
func (BeatEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e BeatEndpoint) Handle(ctx context.Context, req BeatRequest) (Accepted, error) {
	if e.API.opts.Dev == nil || !e.API.opts.Dev() {
		return Accepted{}, badRequest("the beat is set on dev servers only")
	}
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.SetBeat(req.Node, time.Duration(req.Ms)*time.Millisecond); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// EdgeRequest names one wire of a session by its ends and kind.
type EdgeRequest struct {
	ID   string `path:"id"`
	From string `path:"from"`
	To   string `path:"to"`
	Kind string `path:"kind"`
}

// EdgeEndpoint is what one wire has carried.
type EdgeEndpoint struct{ API *API }

func (EdgeEndpoint) Method() string             { return "GET" }
func (EdgeEndpoint) Path() string               { return "/api/engine/sessions/{id}/edges/{from}/{to}/{kind}" }
func (EdgeEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e EdgeEndpoint) Handle(ctx context.Context, req EdgeRequest) (engine.EdgeDetail, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.EdgeDetail{}, err
	}
	detail, found := s.InspectEdge(req.From, req.To, req.Kind)
	if !found {
		return engine.EdgeDetail{}, schemafapi.Error(schemafapi.ErrNotFound, "not_found", "the session has no such wire")
	}
	return detail, nil
}

// Prompts are the text a session runs on, by block.
type Prompts = map[string]string

// PromptsEndpoint is the text a session is running on.
type PromptsEndpoint struct{ API *API }

func (PromptsEndpoint) Method() string             { return "GET" }
func (PromptsEndpoint) Path() string               { return "/api/engine/sessions/{id}/prompts" }
func (PromptsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e PromptsEndpoint) Handle(ctx context.Context, req SessionRequest) (Prompts, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return s.Prompts(), nil
}

// PromptEditRequest changes one of a session's prompts during play.
type PromptEditRequest struct {
	ID string `path:"id"`
	// Name is the prompt's, as the session lists them, such as "expand".
	Name string `path:"name"`
	// Text is the new prompt. A genre with templated prompts fills it like
	// its own.
	Text string `json:"text"`
}

// PromptEditEndpoint changes one of a session's prompts during play: the
// blocks that run on it take the new text from their next call, and the
// session keeps it, also across a resume.
type PromptEditEndpoint struct{ API *API }

func (PromptEditEndpoint) Method() string             { return "PUT" }
func (PromptEditEndpoint) Path() string               { return "/api/engine/sessions/{id}/prompts/{name}" }
func (PromptEditEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e PromptEditEndpoint) Handle(ctx context.Context, req PromptEditRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.SetPrompt(req.Name, req.Text); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// TextRequest changes a session's text length and style during play.
type TextRequest struct {
	ID string `path:"id"`
	// Length and Style each stay as they are when left out.
	Length *engine.TextLength `json:"length,omitempty"`
	Style  *engine.TextStyle  `json:"style,omitempty"`
}

// TextEndpoint changes how long and in which style a session tells, during
// play: from the next call on, and kept across a resume. An empty part ends
// the player's choice for it.
type TextEndpoint struct{ API *API }

func (TextEndpoint) Method() string             { return "PUT" }
func (TextEndpoint) Path() string               { return "/api/engine/sessions/{id}/text" }
func (TextEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e TextEndpoint) Handle(ctx context.Context, req TextRequest) (engine.SessionText, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.SessionText{}, err
	}
	text, err := s.SetText(engine.TextChange{Length: req.Length, Style: req.Style})
	if err != nil {
		return engine.SessionText{}, rejected(err)
	}
	return text, nil
}

// GuardrailEndpoint is a session's guardrail: the one its blocks keep to,
// the one resolved, where it came from, which blocks keep to it and how often
// each threaded block repeats it.
type GuardrailEndpoint struct{ API *API }

func (GuardrailEndpoint) Method() string             { return "GET" }
func (GuardrailEndpoint) Path() string               { return "/api/engine/sessions/{id}/guardrail" }
func (GuardrailEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e GuardrailEndpoint) Handle(ctx context.Context, req SessionRequest) (engine.GuardrailReport, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return engine.GuardrailReport{}, err
	}
	return s.Guardrail(), nil
}

// GuardrailEditRequest changes a session's guardrail during play.
type GuardrailEditRequest struct {
	ID string `path:"id"`
	// Text is the new guardrail; the resolved one clears the edit.
	Text string `json:"text"`
}

// GuardrailEditEndpoint changes a session's guardrail during play, as a lab
// experiment: the blocks that keep to it take the new one from their next
// call, and the session keeps it, also across a resume.
type GuardrailEditEndpoint struct{ API *API }

func (GuardrailEditEndpoint) Method() string             { return "PUT" }
func (GuardrailEditEndpoint) Path() string               { return "/api/engine/sessions/{id}/guardrail" }
func (GuardrailEditEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e GuardrailEditEndpoint) Handle(ctx context.Context, req GuardrailEditRequest) (Accepted, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return Accepted{}, err
	}
	if err := s.SetGuardrail(req.Text); err != nil {
		return Accepted{}, rejected(err)
	}
	return Accepted{}, nil
}

// GraphResponse is the running wiring as text.
type GraphResponse struct {
	Graph string `json:"graph"`
}

// GraphEndpoint renders the running wiring as text.
type GraphEndpoint struct{ API *API }

func (GraphEndpoint) Method() string             { return "GET" }
func (GraphEndpoint) Path() string               { return "/api/engine/sessions/{id}/graph" }
func (GraphEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e GraphEndpoint) Handle(ctx context.Context, req SessionRequest) (GraphResponse, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return GraphResponse{}, err
	}
	return GraphResponse{Graph: s.Describe()}, nil
}

// FlowchartResponse is the running wiring as a mermaid flowchart.
type FlowchartResponse struct {
	Flowchart string `json:"flowchart"`
}

// FlowchartEndpoint is the running wiring as a mermaid flowchart.
type FlowchartEndpoint struct{ API *API }

func (FlowchartEndpoint) Method() string             { return "GET" }
func (FlowchartEndpoint) Path() string               { return "/api/engine/sessions/{id}/flowchart" }
func (FlowchartEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e FlowchartEndpoint) Handle(ctx context.Context, req SessionRequest) (FlowchartResponse, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return FlowchartResponse{}, err
	}
	return FlowchartResponse{Flowchart: s.Mermaid()}, nil
}

// StreamEndpoint is the session's events as server-sent events.
//
// Each event's data is one SessionEvent; its Stream names the kind.
type StreamEndpoint struct{ API *API }

func (StreamEndpoint) Method() string             { return "GET" }
func (StreamEndpoint) Path() string               { return "/api/engine/sessions/{id}/stream" }
func (StreamEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthNone }
func (e StreamEndpoint) Stream(ctx context.Context, req SessionRequest) (<-chan engine.SessionEvent, error) {
	s, err := e.API.Session(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	events, unsubscribe := s.Subscribe()
	out := make(chan engine.SessionEvent)
	go func() {
		defer close(out)
		defer unsubscribe()
		for {
			select {
			case <-ctx.Done():
				return
			case ev, open := <-events:
				if !open {
					return
				}
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}
