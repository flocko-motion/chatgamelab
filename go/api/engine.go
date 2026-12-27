// package: api / the engine, mounted in-process
// type:    wiring
// job:     declares one endpoint per engine route behind the platform's access policy, and supplies the engine's create and resume functions
// limits:  session creation and resume live in session/, on the secure core; the engine owns the routes' work and their JSON (-> engine/api)
package api

import (
	"cgl/core"
	"context"
	"errors"
	"net/http"
	"net/url"

	"cgl/log"
	"cgl/obj"
	"cgl/session"
	"engine"
	engineapi "engine/api"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// Engine is the engine's transport; the platform's engine endpoints call its endpoints.
var Engine *engineapi.API

func init() {
	Engine = engineapi.New(engineapi.Options{
		Dev:    schemafapi.DevMode,
		Create: createSession,
		Resume: resumeSession,
		Caller: engineCaller,
	})
}

// The engine's request and response types, as the platform's endpoints name them.
type (
	EngineCreateReq     = engineapi.CreateRequest
	EngineCreateResp    = engineapi.CreateResponse
	EngineInputReq      = engineapi.InputRequest
	EngineAccepted      = engineapi.Accepted
	EngineToggleReq     = engineapi.ToggleRequest
	EngineFrequencyReq  = engineapi.ConstraintFrequencyRequest
	EngineConnectReq    = engineapi.ConnectRequest
	EngineConnectResp   = engineapi.ConnectResponse
	EngineSessionReq    = engineapi.SessionRequest
	EngineSnapshot      = engine.Snapshot
	EngineHistory       = engineapi.History
	EngineJournal       = engineapi.Journal
	EngineTopology      = engine.Topology
	EngineOptions       = engine.Options
	EngineNodeReq       = engineapi.NodeRequest
	EngineNodeDetail    = engine.NodeDetail
	EngineInjectionReq  = engineapi.InjectionRequest
	EngineBeatReq       = engineapi.BeatRequest
	EngineEdgeReq       = engineapi.EdgeRequest
	EngineEdgeDetail    = engine.EdgeDetail
	EnginePrompts       = engineapi.Prompts
	EnginePromptEditReq = engineapi.PromptEditRequest
	EngineTextReq       = engineapi.TextRequest
	EngineText          = engine.SessionText
	EngineGuardrail     = engine.GuardrailReport
	EngineGuardrailReq  = engineapi.GuardrailEditRequest
	EngineGraphResp     = engineapi.GraphResponse
	EngineFlowchartResp = engineapi.FlowchartResponse
	EngineSessionEvent  = engine.SessionEvent
)

// engineSession asks the secure core whether the caller may play the
// session a request names, or look into it (core.OpenSession): a session a
// guest from a share link plays is reachable with its id, one an account
// owns only by that account, and either only while its player may still
// play it and its workshop is not paused. A session the platform no longer
// holds, deleted or purged, is dropped from memory and unknown.
func engineSession(ctx context.Context, id string, use core.SessionUse) (context.Context, uuid.UUID, error) {
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return ctx, uuid.Nil, engineapi.Refusal(engine.Refuse(engine.ProblemUnknown, "there is no session "+id))
	}
	if err := core.OpenSession(ctx, sessionID, use); err != nil {
		var refusal *engine.Refusal
		if errors.As(err, &refusal) {
			if refusal.Problem == engine.ProblemUnknown {
				Engine.Forget(id)
			}
			return ctx, uuid.Nil, engineapi.Refusal(err)
		}
		return ctx, uuid.Nil, err
	}
	return ctx, sessionID, nil
}

// EngineCreateSessionEndpoint starts a session from a game or a share token.
//
// A game for a signed-in player, a share token for a guest or a signed-in
// player. A repeat of the one-time key within ten minutes answers the session
// the first created, to the same caller only. Counts towards the token lock,
// as it may look up a share token.
type EngineCreateSessionEndpoint struct{}

func (EngineCreateSessionEndpoint) Method() string             { return "POST" }
func (EngineCreateSessionEndpoint) Path() string               { return "/api/engine/sessions" }
func (EngineCreateSessionEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineCreateSessionEndpoint) Handle(ctx context.Context, req EngineCreateReq) (EngineCreateResp, error) {
	if err := tokenLocked(); err != nil {
		return EngineCreateResp{}, err
	}
	return engineapi.CreateEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineInputEndpoint submits one player action to a session, typed or spoken.
//
// As the genre accepts; an accepted input counts as one of the session's
// messages.
type EngineInputEndpoint struct{}

func (EngineInputEndpoint) Method() string             { return "POST" }
func (EngineInputEndpoint) Path() string               { return "/api/engine/sessions/{id}/input" }
func (EngineInputEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineInputEndpoint) Handle(ctx context.Context, req EngineInputReq) (EngineAccepted, error) {
	ctx, sessionID, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	if err := beforeTurn(ctx, sessionID); err != nil {
		return EngineAccepted{}, engineapi.Refusal(err)
	}
	accepted, err := engineapi.InputEndpoint{API: Engine}.Handle(ctx, req)
	if err != nil {
		return accepted, err
	}
	core.CountMessage(ctx, sessionID)
	return accepted, nil
}

// EngineTogglesEndpoint switches a feature of a session during play.
//
// Such as pictures off; on only as far as the session's offer allows.
type EngineTogglesEndpoint struct{}

func (EngineTogglesEndpoint) Method() string             { return "POST" }
func (EngineTogglesEndpoint) Path() string               { return "/api/engine/sessions/{id}/toggles" }
func (EngineTogglesEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineTogglesEndpoint) Handle(ctx context.Context, req EngineToggleReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.TogglesEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineConstraintFrequencyEndpoint sets how often a block of a session
// repeats the youth-protection rule.
//
// Staff and heads only. 1 repeats it with every call, up to 10 with every
// tenth; the session keeps the change. The System Message and the opening
// always carry the rule.
type EngineConstraintFrequencyEndpoint struct{}

func (EngineConstraintFrequencyEndpoint) Method() string { return "POST" }
func (EngineConstraintFrequencyEndpoint) Path() string {
	return "/api/engine/sessions/{id}/constraint-frequency"
}
func (EngineConstraintFrequencyEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineConstraintFrequencyEndpoint) Handle(ctx context.Context, req EngineFrequencyReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	if !core.MayEditGuardrail(ctx) {
		return EngineAccepted{}, engineapi.Refusal(engine.Refuse(engine.ProblemDenied, "only staff and heads change how often the youth-protection rule repeats"))
	}
	return engineapi.ConstraintFrequencyEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineConnectEndpoint brokers the browser's offer to talk to a session's character.
//
// The provider's id stays server-side, keeping a spendable key and a
// steerable conversation off the client.
type EngineConnectEndpoint struct{}

func (EngineConnectEndpoint) Method() string             { return "POST" }
func (EngineConnectEndpoint) Path() string               { return "/api/engine/sessions/{id}/connect" }
func (EngineConnectEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineConnectEndpoint) Handle(ctx context.Context, req EngineConnectReq) (EngineConnectResp, error) {
	ctx, sessionID, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineConnectResp{}, err
	}
	if err := beforeTurn(ctx, sessionID); err != nil {
		return EngineConnectResp{}, engineapi.Refusal(err)
	}
	return engineapi.ConnectEndpoint{API: Engine}.Handle(ctx, req)
}

// beforeTurn settles who pays for the session's next turn, typed, spoken or
// a live conversation opened (session.BeforeTurn). Without a payer it is a
// refusal saying what a start would answer, and the session stays.
func beforeTurn(ctx context.Context, sessionID uuid.UUID) error {
	live, err := Engine.Session(ctx, sessionID.String())
	if err != nil {
		return err
	}
	return session.BeforeTurn(ctx, sessionID, live)
}

// EnginePauseEndpoint lets a session's live conversation go at the player's request.
//
// As idling would.
type EnginePauseEndpoint struct{}

func (EnginePauseEndpoint) Method() string             { return "POST" }
func (EnginePauseEndpoint) Path() string               { return "/api/engine/sessions/{id}/pause" }
func (EnginePauseEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EnginePauseEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.PauseEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineStateEndpoint answers where a session stands now.
//
// A reloading page fetches it with the history.
type EngineStateEndpoint struct{}

func (EngineStateEndpoint) Method() string             { return "GET" }
func (EngineStateEndpoint) Path() string               { return "/api/engine/sessions/{id}/state" }
func (EngineStateEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineStateEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineSnapshot, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineSnapshot{}, err
	}
	return engineapi.StateEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineHistoryEndpoint answers a session's conversation so far, in order.
type EngineHistoryEndpoint struct{}

func (EngineHistoryEndpoint) Method() string             { return "GET" }
func (EngineHistoryEndpoint) Path() string               { return "/api/engine/sessions/{id}/history" }
func (EngineHistoryEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineHistoryEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineHistory, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return nil, err
	}
	return engineapi.HistoryEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineJournalEndpoint answers what happened in a session so far, as the
// engine saw it: phases, problems, the live conversation's life, pages
// attaching and leaving. Kept in memory, the latest entries only.
type EngineJournalEndpoint struct{}

func (EngineJournalEndpoint) Method() string             { return "GET" }
func (EngineJournalEndpoint) Path() string               { return "/api/engine/sessions/{id}/journal" }
func (EngineJournalEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineJournalEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineJournal, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return nil, err
	}
	return engineapi.JournalEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineTopologyEndpoint answers a session's wiring as data, for a view that draws it.
type EngineTopologyEndpoint struct{}

func (EngineTopologyEndpoint) Method() string             { return "GET" }
func (EngineTopologyEndpoint) Path() string               { return "/api/engine/sessions/{id}/topology" }
func (EngineTopologyEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineTopologyEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineTopology, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineTopology{}, err
	}
	return engineapi.TopologyEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineOptionsEndpoint answers what the player of a session may choose from.
//
// And what the session settled on.
type EngineOptionsEndpoint struct{}

func (EngineOptionsEndpoint) Method() string             { return "GET" }
func (EngineOptionsEndpoint) Path() string               { return "/api/engine/sessions/{id}/options" }
func (EngineOptionsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineOptionsEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineOptions, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineOptions{}, err
	}
	return engineapi.OptionsEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineNodeEndpoint answers what one block of a session is and has been doing.
type EngineNodeEndpoint struct{}

func (EngineNodeEndpoint) Method() string             { return "GET" }
func (EngineNodeEndpoint) Path() string               { return "/api/engine/sessions/{id}/nodes/{node}" }
func (EngineNodeEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineNodeEndpoint) Handle(ctx context.Context, req EngineNodeReq) (EngineNodeDetail, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineNodeDetail{}, err
	}
	return engineapi.NodeEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineCompactEndpoint asks a block's thread to compact now.
//
// The thread summarises whatever its fill, the block working meanwhile and
// paying for the summary; for testing how well compaction keeps a story. A
// block on no thread is refused.
type EngineCompactEndpoint struct{}

func (EngineCompactEndpoint) Method() string { return "POST" }
func (EngineCompactEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/compact"
}
func (EngineCompactEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineCompactEndpoint) Handle(ctx context.Context, req EngineNodeReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.CompactEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineInjectEndpoint puts text into a session's live conversation through a block.
//
// The block, such as an observer, puts it in as a direction the model
// follows, background it may use, or a line it says. Anyone playing the
// session may inject. A block that takes none is refused, and so are an
// unknown kind and blank text.
type EngineInjectEndpoint struct{}

func (EngineInjectEndpoint) Method() string { return "POST" }
func (EngineInjectEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/inject"
}
func (EngineInjectEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineInjectEndpoint) Handle(ctx context.Context, req EngineInjectionReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.InjectEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineBeatEndpoint sets how long an observer's transcript fragments wait
// before they go to its model, during play: a tuning knob, on dev servers only.
type EngineBeatEndpoint struct{}

func (EngineBeatEndpoint) Method() string { return "POST" }
func (EngineBeatEndpoint) Path() string {
	return "/api/engine/sessions/{id}/nodes/{node}/beat"
}
func (EngineBeatEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineBeatEndpoint) Handle(ctx context.Context, req EngineBeatReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.BeatEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineEdgeEndpoint answers what one wire of a session has carried.
//
// The wire is named by its ends and its kind.
type EngineEdgeEndpoint struct{}

func (EngineEdgeEndpoint) Method() string { return "GET" }
func (EngineEdgeEndpoint) Path() string {
	return "/api/engine/sessions/{id}/edges/{from}/{to}/{kind}"
}
func (EngineEdgeEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineEdgeEndpoint) Handle(ctx context.Context, req EngineEdgeReq) (EngineEdgeDetail, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineEdgeDetail{}, err
	}
	return engineapi.EdgeEndpoint{API: Engine}.Handle(ctx, req)
}

// EnginePromptsEndpoint answers the text a session is running on, by block.
type EnginePromptsEndpoint struct{}

func (EnginePromptsEndpoint) Method() string             { return "GET" }
func (EnginePromptsEndpoint) Path() string               { return "/api/engine/sessions/{id}/prompts" }
func (EnginePromptsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EnginePromptsEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EnginePrompts, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return nil, err
	}
	return engineapi.PromptsEndpoint{API: Engine}.Handle(ctx, req)
}

// EnginePromptEditEndpoint changes one of a session's prompts during play.
//
// Every player of the session may, to see how the AI's answers change: the
// youth-protection rule travels with the calls on its own, so no prompt can
// drop it. The blocks that run on the prompt take the new text from their
// next call; the session keeps it, also across a resume.
type EnginePromptEditEndpoint struct{}

func (EnginePromptEditEndpoint) Method() string { return "PUT" }
func (EnginePromptEditEndpoint) Path() string {
	return "/api/engine/sessions/{id}/prompts/{name}"
}
func (EnginePromptEditEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EnginePromptEditEndpoint) Handle(ctx context.Context, req EnginePromptEditReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	return engineapi.PromptEditEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineTextEndpoint changes how long and in which style a session tells,
// during play, and keeps it as its player's preference for later games.
//
// Each part left out stays as it is; an empty one ends the player's choice
// for it, and what the embedding page or the workshop sets holds again. The
// session takes the change from its next call.
type EngineTextEndpoint struct{}

func (EngineTextEndpoint) Method() string             { return "PUT" }
func (EngineTextEndpoint) Path() string               { return "/api/engine/sessions/{id}/text" }
func (EngineTextEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineTextEndpoint) Handle(ctx context.Context, req EngineTextReq) (EngineText, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineText{}, err
	}
	if err := keepText(ctx, req.ID, engine.TextChange{Length: req.Length, Style: req.Style}); err != nil {
		return EngineText{}, err
	}
	return engineapi.TextEndpoint{API: Engine}.Handle(ctx, req)
}

// keepText keeps a change of text length and style as the preference of a
// session's player.
func keepText(ctx context.Context, id string, ch engine.TextChange) error {
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	_, err = core.SetPlayerText(ctx, sessionID, core.TextChanges{Length: ch.Length, Style: ch.Style})
	return err
}

// EngineGuardrailEndpoint answers a session's guardrail, the youth-protection
// rule its blocks keep to: the one now and the one resolved, where it came
// from, which blocks keep to it and how often each repeats it. mayEdit says
// whether the caller may change it: staff and heads, in their own session.
type EngineGuardrailEndpoint struct{}

func (EngineGuardrailEndpoint) Method() string             { return "GET" }
func (EngineGuardrailEndpoint) Path() string               { return "/api/engine/sessions/{id}/guardrail" }
func (EngineGuardrailEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineGuardrailEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineGuardrail, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineGuardrail{}, err
	}
	report, err := engineapi.GuardrailEndpoint{API: Engine}.Handle(ctx, req)
	if err != nil {
		return report, err
	}
	report.MayEdit = core.MayEditGuardrail(ctx)
	return report, nil
}

// EngineGuardrailEditEndpoint changes a session's guardrail during play.
//
// Staff and heads only, in their own session: a lab experiment with
// guardrails, looser or stricter. The blocks that keep to it take the new one
// from their next call; what was done stays. The resolved guardrail clears
// the edit.
type EngineGuardrailEditEndpoint struct{}

func (EngineGuardrailEditEndpoint) Method() string             { return "PUT" }
func (EngineGuardrailEditEndpoint) Path() string               { return "/api/engine/sessions/{id}/guardrail" }
func (EngineGuardrailEditEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineGuardrailEditEndpoint) Handle(ctx context.Context, req EngineGuardrailReq) (EngineAccepted, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.PlaySession)
	if err != nil {
		return EngineAccepted{}, err
	}
	if !core.MayEditGuardrail(ctx) {
		return EngineAccepted{}, engineapi.Refusal(engine.Refuse(engine.ProblemDenied, "only staff and heads change the guardrail"))
	}
	return engineapi.GuardrailEditEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineGraphEndpoint renders a session's running wiring as text.
type EngineGraphEndpoint struct{}

func (EngineGraphEndpoint) Method() string             { return "GET" }
func (EngineGraphEndpoint) Path() string               { return "/api/engine/sessions/{id}/graph" }
func (EngineGraphEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineGraphEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineGraphResp, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineGraphResp{}, err
	}
	return engineapi.GraphEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineFlowchartEndpoint renders a session's running wiring as a mermaid flowchart.
type EngineFlowchartEndpoint struct{}

func (EngineFlowchartEndpoint) Method() string             { return "GET" }
func (EngineFlowchartEndpoint) Path() string               { return "/api/engine/sessions/{id}/flowchart" }
func (EngineFlowchartEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineFlowchartEndpoint) Handle(ctx context.Context, req EngineSessionReq) (EngineFlowchartResp, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return EngineFlowchartResp{}, err
	}
	return engineapi.FlowchartEndpoint{API: Engine}.Handle(ctx, req)
}

// EngineStreamEndpoint streams a session's events as server-sent events.
//
// Each event's data is one SessionEvent; its Stream names the kind.
type EngineStreamEndpoint struct{}

func (EngineStreamEndpoint) Method() string             { return "GET" }
func (EngineStreamEndpoint) Path() string               { return "/api/engine/sessions/{id}/stream" }
func (EngineStreamEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineStreamEndpoint) Stream(ctx context.Context, req EngineSessionReq) (<-chan EngineSessionEvent, error) {
	ctx, _, err := engineSession(ctx, req.ID, core.InspectSession)
	if err != nil {
		return nil, err
	}
	return engineapi.StreamEndpoint{API: Engine}.Stream(ctx, req)
}

// EngineLiveEndpoint opens the duplex WebSocket a session of a voice genre needs.
//
// The browser sends binary frames of microphone audio and text frames of
// typed input, a JSON LiveInput; it receives the session's events back,
// binary frames for audio and text frames of JSON SessionEvent for everything
// else. A rejected input comes back as an `error` event.
type EngineLiveEndpoint struct{}

func (EngineLiveEndpoint) Method() string             { return "GET" }
func (EngineLiveEndpoint) Path() string               { return "/api/engine/sessions/{id}/live" }
func (EngineLiveEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EngineLiveEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	ctx, _, err := engineSession(r.Context(), r.PathValue("id"), core.PlaySession)
	if err != nil {
		return err
	}
	sessionID, _ := uuid.Parse(r.PathValue("id"))
	return engineapi.LiveEndpoint{API: Engine, Guard: func(ctx context.Context, turn bool) error {
		// the same check as every other turn, and a turn counts as one: a
		// typed line, or a push-to-talk clip; a live voice's flow is checked
		// and not counted. A refusal ends the socket, and the session stays.
		if err := core.OpenSession(ctx, sessionID, core.PlaySession); err != nil {
			return err
		}
		// who pays for it may have changed: a share revoked, a budget
		// reached, a workshop's limits
		if err := beforeTurn(ctx, sessionID); err != nil {
			return err
		}
		if turn {
			core.CountMessage(ctx, sessionID)
		}
		return nil
	}}.HandleRaw(w, r.WithContext(ctx))
}

// EnginePlaybackIndexEndpoint serves the playback-engine's page.
//
// Opened with ?session=<id> to play a session, or ?new&game=<id> or
// ?new&share=<token> to start one.
type EnginePlaybackIndexEndpoint struct{}

func (EnginePlaybackIndexEndpoint) Method() string             { return "GET" }
func (EnginePlaybackIndexEndpoint) Path() string               { return "/api/engine/playback-engine/" }
func (EnginePlaybackIndexEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (EnginePlaybackIndexEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Security-Policy", playbackPolicy(r))
	return engineapi.PlaybackIndexEndpoint{}.HandleRaw(w, r)
}

// playbackPolicy is the playback-engine page's Content-Security-Policy:
// who may frame it, by the embed link or session it opens
// (core.EmbedFraming), and, framed on another website or styled by a
// stylesheet in its address, where CSS may load from: stylesheets from the
// platform, that stylesheet's origin and a verified page's; fonts and
// pictures from the platform, data: and blob: URLs and a verified page's
// own origin. So handed-over CSS cannot send anything to a third site.
func playbackPolicy(r *http.Request) string {
	q := r.URL.Query()
	token, session := q.Get("share"), (*uuid.UUID)(nil)
	if id, err := uuid.Parse(q.Get("session")); err == nil {
		// a session's own address: its link decides, whatever else is named
		token, session = "", &id
	}
	framing := core.EmbedFraming(r.Context(), token, session)
	policy := "frame-ancestors " + framing.Ancestors
	sheet := stylesheetOrigin(q.Get("css"))
	if !framing.Framed() && sheet == "" {
		return policy
	}
	assets, styles := "'self' data: blob:", "'self' 'unsafe-inline'"
	if framing.AssetOrigin != "" {
		assets += " " + framing.AssetOrigin
		styles += " " + framing.AssetOrigin
	}
	if sheet != "" {
		styles += " " + sheet
	}
	return policy + "; img-src " + assets + "; font-src " + assets + "; style-src " + styles
}

// stylesheetOrigin is the origin of an https stylesheet address, or "" for
// any other value; the playback-engine loads no other.
func stylesheetOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return "https://" + u.Host
}

// EnginePlaybackFileEndpoint serves a playback-engine file beside its page.
//
// Its scripts, stylesheet and worklet.
type EnginePlaybackFileEndpoint struct{}

func (EnginePlaybackFileEndpoint) Method() string { return "GET" }
func (EnginePlaybackFileEndpoint) Path() string   { return "/api/engine/playback-engine/{file}" }
func (EnginePlaybackFileEndpoint) Auth() schemafapi.AuthLevel {
	return schemafapi.AuthOptional
}
func (EnginePlaybackFileEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	return engineapi.PlaybackFileEndpoint{}.HandleRaw(w, r)
}

// EnginePlaybackNestedFileEndpoint serves a playback-engine file in a folder.
//
// Its chunks, fonts, art and language files.
type EnginePlaybackNestedFileEndpoint struct{}

func (EnginePlaybackNestedFileEndpoint) Method() string { return "GET" }
func (EnginePlaybackNestedFileEndpoint) Path() string {
	return "/api/engine/playback-engine/{dir}/{file}"
}
func (EnginePlaybackNestedFileEndpoint) Auth() schemafapi.AuthLevel {
	return schemafapi.AuthOptional
}
func (EnginePlaybackNestedFileEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	return engineapi.PlaybackNestedFileEndpoint{}.HandleRaw(w, r)
}

// PlatformsResp is the engine's AI platforms.
type PlatformsResp = []engine.PlatformInfo

// GenresResp is the engine's genres.
type GenresResp = []engine.GenreInfo

// ThemesResp is the playback-engine's looks.
type ThemesResp = []engine.ThemeInfo

// EngineListReq takes no parameters.
type EngineListReq struct{}

// ListPlatformsEndpoint lists the engine's AI platforms.
//
// With their toggles, playable genres and tiers.
type ListPlatformsEndpoint struct{}

func (ListPlatformsEndpoint) Method() string             { return "GET" }
func (ListPlatformsEndpoint) Path() string               { return "/api/platforms" }
func (ListPlatformsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListPlatformsEndpoint) Handle(ctx context.Context, _ EngineListReq) (PlatformsResp, error) {
	if err := core.RequireSignedIn(ctx); err != nil {
		return nil, err
	}
	return Engine.PlatformList(), nil
}

// ListGenresEndpoint lists every genre the engine runs.
//
// With the toggles each needs and whether the site offers each half, for the
// game editor.
type ListGenresEndpoint struct{}

func (ListGenresEndpoint) Method() string             { return "GET" }
func (ListGenresEndpoint) Path() string               { return "/api/genres" }
func (ListGenresEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListGenresEndpoint) Handle(ctx context.Context, _ EngineListReq) (GenresResp, error) {
	if err := core.RequireSignedIn(ctx); err != nil {
		return nil, err
	}
	switches, err := core.GenreSwitches(ctx)
	if err != nil {
		return nil, err
	}
	return engine.GenreList(switches), nil
}

// ListThemesEndpoint lists every look the playback-engine can wear.
//
// The default first, for the game editor.
type ListThemesEndpoint struct{}

func (ListThemesEndpoint) Method() string             { return "GET" }
func (ListThemesEndpoint) Path() string               { return "/api/themes" }
func (ListThemesEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListThemesEndpoint) Handle(ctx context.Context, _ EngineListReq) (ThemesResp, error) {
	if err := core.RequireSignedIn(ctx); err != nil {
		return nil, err
	}
	return engine.Themes(), nil
}

// createSession is the platform's work behind the engine's POST /sessions:
// a game for a signed-in player, or a share link for a guest or a signed-in
// player. The session outlives the request.
func createSession(ctx context.Context, req EngineCreateReq) (*engine.Session, error) {
	lifetime := context.WithoutCancel(ctx)

	start := session.Start{Language: req.Language, Mode: req.Mode, Offer: req.Offer, Wish: req.Wish, Prompts: req.PromptOverride,
		Text: req.Text, PageText: req.TextDefault}
	var created *session.Created
	var err error
	if req.Share != "" {
		created, err = session.CreateShareSession(lifetime, req.Share, core.HostIDs{Player: req.Player, Request: req.Request}, start)
	} else {
		gameID, parseErr := uuid.Parse(req.Game)
		if parseErr != nil {
			return nil, engine.Refuse(engine.ProblemDenied, "no such game")
		}
		created, err = session.CreateGameSession(lifetime, gameID, start)
	}
	if err != nil {
		return nil, err
	}
	for _, id := range created.Replaced {
		Engine.Forget(id.String())
	}
	// The session tells as chosen; the next ones too, once it is kept.
	if req.Text != (engine.TextChange{}) {
		if err := keepText(lifetime, created.Session.ID(), req.Text); err != nil {
			log.Warn("a player's text length and style were not kept", "error", err)
		}
	}
	return created.Session, nil
}

// resumeSession restores a stored session that is not in memory; the access
// policy has already let the request through.
func resumeSession(ctx context.Context, id string) (*engine.Session, error) {
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return nil, engine.Refuse(engine.ProblemUnknown, "there is no session "+id)
	}
	return session.ResumeSession(context.WithoutCancel(ctx), sessionID)
}

// sessionTexts is a session as text, as it stands now: its transcript and
// log. One the engine holds no longer is restored first, which takes that it
// can still be played; where it cannot, the refusal is session_not_shareable.
// It checks no right: the caller has asked the core whether the player may
// hand the session in.
func sessionTexts(ctx context.Context, id uuid.UUID) (*core.SharedSession, error) {
	live, err := Engine.Session(ctx, id.String())
	var problem interface{ Code() string }
	if errors.As(err, &problem) && problem.Code() == string(engine.ProblemFailed) {
		return nil, err // a fault, not the session's state
	}
	if err != nil {
		log.Warn("a session cannot be loaded to share it", "error", err)
		return nil, coded(http.StatusConflict, obj.ErrCodeSessionNotShareable, "the session cannot be loaded now")
	}
	report, err := live.Report(ctx, RunningVersion())
	if err != nil {
		return nil, err
	}
	return &core.SharedSession{Transcript: report.Transcript, Log: report.Log}, nil
}

// engineCaller names who creates a session, so a one-time key answers only
// its maker: the signed-in account, or nobody for a guest, whose key the
// transport already binds to the share token.
func engineCaller(ctx context.Context) string {
	return core.SessionMaker(ctx)
}
