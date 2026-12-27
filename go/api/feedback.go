// package: api / schemaf endpoints
// type:    logic
// job:     a session's feedback and debug snapshot for its player, and the responses for those who read and delete them
// limits:  decides nothing: the core does (core/feedback.go); a shared session's texts are the engine's (Session.Report); forms are feedback_forms.go's
package api

import (
	"context"

	"cgl/api/wire"
	"cgl/core"
	engineapi "engine/api"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// SessionFeedbackResp is a session's feedback for its player.
type SessionFeedbackResp = wire.SessionFeedbackView

// GetSessionFeedbackEndpoint returns what the player of a session needs to
// give feedback: the form that applies, if any, the texts beside it, and
// the response they gave already.
//
// For the account that plays the session, or, for a share link's guest,
// whoever has the session's id; for others the session does not exist (404).
type GetSessionFeedbackEndpoint struct{}

func (GetSessionFeedbackEndpoint) Method() string             { return "GET" }
func (GetSessionFeedbackEndpoint) Path() string               { return "/api/sessions/{id}/feedback" }
func (GetSessionFeedbackEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (GetSessionFeedbackEndpoint) Handle(ctx context.Context, req SessionIDReq) (SessionFeedbackResp, error) {
	id, err := parseID(req.ID, "Invalid session ID")
	if err != nil {
		return SessionFeedbackResp{}, err
	}
	return wire.SessionFeedbackViewOf(core.ReadSessionFeedback(ctx, id))
}

// SaveSessionFeedbackEndpoint saves the player's response to the form that
// applies to their session, replacing the one they gave before.
//
// Every answer is optional. Answers to a form edited meanwhile are refused
// (409, feedback_form_changed): read the session's feedback again. With
// shareSession the session as it is now, its transcript and log, is stored
// with the response, and without it neither; where the session cannot be
// loaded now, nothing is saved (409, session_not_shareable).
type SaveSessionFeedbackEndpoint struct{}

func (SaveSessionFeedbackEndpoint) Method() string             { return "PUT" }
func (SaveSessionFeedbackEndpoint) Path() string               { return "/api/sessions/{id}/feedback" }
func (SaveSessionFeedbackEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (SaveSessionFeedbackEndpoint) Handle(ctx context.Context, req SaveSessionFeedbackReq) (SessionFeedbackResp, error) {
	id, err := parseID(req.ID, "Invalid session ID")
	if err != nil {
		return SessionFeedbackResp{}, err
	}
	d := core.FeedbackDraft{Trigger: core.FeedbackTrigger(req.Trigger)}
	for _, a := range req.Answers {
		d.Answers = append(d.Answers, core.FeedbackAnswerDraft{QuestionID: a.QuestionID, Values: a.Values})
	}
	if req.ShareSession {
		if d.Shared, err = sharedSession(ctx, id); err != nil {
			return SessionFeedbackResp{}, err
		}
	}
	return wire.SessionFeedbackViewOf(core.SaveFeedback(ctx, id, d))
}

// sharedSession is the session as text, for a player who may give feedback
// in it.
func sharedSession(ctx context.Context, id uuid.UUID) (*core.SharedSession, error) {
	feedback, err := core.ReadSessionFeedback(ctx, id)
	if err != nil {
		return nil, err
	}
	if feedback.Form == nil {
		return nil, core.ErrNotFound
	}
	return sessionTexts(ctx, id)
}

// SaveDebugSnapshotEndpoint stores the session as it is now, its transcript
// and log, as a debug snapshot for the site's admin, and returns the
// snapshot's id. The player's page asks for their consent first.
//
// A session has one snapshot: storing it again refreshes it under the same
// id. It takes no feedback form and leaves the session's feedback as it is.
// Open to whom GetSessionFeedback is; where the session cannot be loaded now,
// nothing is stored (409, session_not_shareable).
type SaveDebugSnapshotEndpoint struct{}

func (SaveDebugSnapshotEndpoint) Method() string             { return "PUT" }
func (SaveDebugSnapshotEndpoint) Path() string               { return "/api/sessions/{id}/snapshot" }
func (SaveDebugSnapshotEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (SaveDebugSnapshotEndpoint) Handle(ctx context.Context, req SessionIDReq) (DebugSnapshotResp, error) {
	id, err := parseID(req.ID, "Invalid session ID")
	if err != nil {
		return DebugSnapshotResp{}, err
	}
	// Reading its feedback asks the core whether the caller plays the session.
	if _, err := core.ReadSessionFeedback(ctx, id); err != nil {
		return DebugSnapshotResp{}, err
	}
	texts, err := sessionTexts(ctx, id)
	if err != nil {
		return DebugSnapshotResp{}, err
	}
	snapshot, err := core.SaveDebugSnapshot(ctx, id, *texts)
	return DebugSnapshotResp{ID: snapshot}, err
}

// GetSessionLogEndpoint answers a session as two texts, for a developer
// looking into it: its transcript, and its log with every wire and model
// call, each prompt as it was sent. On a dev server only; elsewhere there is
// no such route, as the log is not for the player.
type GetSessionLogEndpoint struct{}

func (GetSessionLogEndpoint) Method() string             { return "GET" }
func (GetSessionLogEndpoint) Path() string               { return "/api/sessions/{id}/log" }
func (GetSessionLogEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthOptional }
func (GetSessionLogEndpoint) Handle(ctx context.Context, req SessionIDReq) (SessionLogResp, error) {
	if !schemafapi.DevMode() {
		return SessionLogResp{}, errNotFound("Not found")
	}
	id, err := parseID(req.ID, "Invalid session ID")
	if err != nil {
		return SessionLogResp{}, err
	}
	if err := core.OpenSession(ctx, id, core.InspectSession); err != nil {
		return SessionLogResp{}, engineapi.Refusal(err)
	}
	texts, err := sessionTexts(ctx, id)
	if err != nil {
		return SessionLogResp{}, err
	}
	return SessionLogResp{Transcript: texts.Transcript, Log: texts.Log}, nil
}

// SessionLogResp is a session as text, as it stands now.
type SessionLogResp struct {
	Transcript string `json:"transcript"`
	Log        string `json:"log"`
}

// DebugSnapshotResp names a debug snapshot. Its id is no session's: it opens
// none, and tells which it is of to nobody but the admin.
type DebugSnapshotResp struct {
	ID uuid.UUID `json:"id"`
}

// SaveSessionFeedbackReq is the session from the path and its response.
type SaveSessionFeedbackReq struct {
	ID      string               `path:"id"`
	Trigger wire.FeedbackTrigger `json:"trigger"`
	Answers []FeedbackAnswerReq  `json:"answers"`
	// ShareSession: the player agreed to share the session with the response.
	ShareSession bool `json:"shareSession"`
}

// FeedbackAnswerReq answers one question: with a text, or the options
// chosen, as the form words them.
type FeedbackAnswerReq struct {
	QuestionID uuid.UUID `json:"questionId"`
	Values     []string  `json:"values"`
}

// FeedbackResponseFilter narrows the responses to one form ("form:<id>"), one
// workshop ("workshop:<id>"), the debug snapshots ("snapshots") or a time they
// were first given in ("from:<time>", that time included, and "before:<time>",
// both RFC 3339); a response matches every filter given.
type FeedbackResponseFilter string

// FeedbackResponseSort orders the responses; the default is createdAt,
// newest first.
type FeedbackResponseSort string

const (
	FeedbackResponseSortCreatedAt FeedbackResponseSort = "createdAt"
	FeedbackResponseSortForm      FeedbackResponseSort = "form"
	FeedbackResponseSortWorkshop  FeedbackResponseSort = "workshop"
	FeedbackResponseSortGame      FeedbackResponseSort = "game"
)

// FeedbackResponsePageResp is a page of feedback responses and the total.
type FeedbackResponsePageResp = wire.Page[wire.FeedbackResponseView]

// ListFeedbackResponsesEndpoint lists a page of the feedback responses the
// caller may list, and the total: a head or staff those to their
// organisation's forms, an admin every one, debug snapshots included.
type ListFeedbackResponsesEndpoint struct{}

func (ListFeedbackResponsesEndpoint) Method() string             { return "GET" }
func (ListFeedbackResponsesEndpoint) Path() string               { return "/api/feedback/responses" }
func (ListFeedbackResponsesEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListFeedbackResponsesEndpoint) Handle(ctx context.Context, req ListFeedbackResponsesReq) (FeedbackResponsePageResp, error) {
	return wire.FeedbackResponseViewPageOf(core.List(ctx, core.FeedbackResponses, req.query()))
}

// ListFeedbackResponsesReq filters, sorts and pages the responses.
type ListFeedbackResponsesReq struct {
	ListParams[FeedbackResponseFilter, FeedbackResponseSort]
}

// FeedbackResponseChoicesReq asks for nothing in particular.
type FeedbackResponseChoicesReq struct{}

// FeedbackResponseChoicesResp is what the responses can be narrowed to.
type FeedbackResponseChoicesResp = wire.FeedbackResponseChoicesView

// GetFeedbackResponseChoicesEndpoint returns the forms and workshops of the
// feedback responses the caller may list, by name: what the list's filters
// can name. A workshop deleted since is among them.
type GetFeedbackResponseChoicesEndpoint struct{}

func (GetFeedbackResponseChoicesEndpoint) Method() string { return "GET" }
func (GetFeedbackResponseChoicesEndpoint) Path() string   { return "/api/feedback/responses/choices" }
func (GetFeedbackResponseChoicesEndpoint) Auth() schemafapi.AuthLevel {
	return schemafapi.AuthRequired
}
func (GetFeedbackResponseChoicesEndpoint) Handle(ctx context.Context, _ FeedbackResponseChoicesReq) (FeedbackResponseChoicesResp, error) {
	return wire.FeedbackResponseChoicesViewOf(core.List(ctx, core.FeedbackResponses, core.ListQuery{}))
}

// FeedbackResponseIDReq names a feedback response by its id.
type FeedbackResponseIDReq struct {
	ID string `path:"id"`
}

// FeedbackResponseResp is one feedback response with what it says.
type FeedbackResponseResp = wire.FeedbackResponseDetailView

// GetFeedbackResponseEndpoint returns one feedback response the caller may
// read, with its answers and the session as text where it was shared; others
// get 404.
type GetFeedbackResponseEndpoint struct{}

func (GetFeedbackResponseEndpoint) Method() string             { return "GET" }
func (GetFeedbackResponseEndpoint) Path() string               { return "/api/feedback/responses/{id}" }
func (GetFeedbackResponseEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetFeedbackResponseEndpoint) Handle(ctx context.Context, req FeedbackResponseIDReq) (FeedbackResponseResp, error) {
	id, err := parseID(req.ID, "Invalid response ID")
	if err != nil {
		return FeedbackResponseResp{}, err
	}
	return wire.FeedbackResponseDetailViewOf(core.ReadFeedbackResponse(ctx, id))
}

// FeedbackResponsesDeletedResp is how many responses were deleted.
type FeedbackResponsesDeletedResp struct {
	Deleted int `json:"deleted"`
}

// DeleteFeedbackResponseEndpoint deletes one feedback response.
type DeleteFeedbackResponseEndpoint struct{}

func (DeleteFeedbackResponseEndpoint) Method() string             { return "DELETE" }
func (DeleteFeedbackResponseEndpoint) Path() string               { return "/api/feedback/responses/{id}" }
func (DeleteFeedbackResponseEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (DeleteFeedbackResponseEndpoint) Handle(ctx context.Context, req FeedbackResponseIDReq) (FeedbackResponsesDeletedResp, error) {
	id, err := parseID(req.ID, "Invalid response ID")
	if err != nil {
		return FeedbackResponsesDeletedResp{}, err
	}
	if err := core.DeleteFeedbackResponse(ctx, id); err != nil {
		return FeedbackResponsesDeletedResp{}, err
	}
	return FeedbackResponsesDeletedResp{Deleted: 1}, nil
}

// DeleteFeedbackResponsesEndpoint deletes every feedback response the list
// shows for the same filter and search, of those the caller may delete.
// Without either it is refused (400). With the count the caller agreed to,
// it is refused (409, conflict) once the list shows another number: a
// response that came in meanwhile is not deleted unseen.
type DeleteFeedbackResponsesEndpoint struct{}

func (DeleteFeedbackResponsesEndpoint) Method() string             { return "DELETE" }
func (DeleteFeedbackResponsesEndpoint) Path() string               { return "/api/feedback/responses" }
func (DeleteFeedbackResponsesEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (DeleteFeedbackResponsesEndpoint) Handle(ctx context.Context, req DeleteFeedbackResponsesReq) (FeedbackResponsesDeletedResp, error) {
	filter := make([]string, len(req.Filter))
	for i, f := range req.Filter {
		filter[i] = string(f)
	}
	if req.Count != nil {
		page, err := core.List(ctx, core.FeedbackResponses, core.ListQuery{Filter: filter, Search: opt(req.Search), Limit: 1})
		if err != nil {
			return FeedbackResponsesDeletedResp{}, err
		}
		if page.Total != *req.Count {
			return FeedbackResponsesDeletedResp{}, errConflict("the number of responses has changed")
		}
	}
	n, err := core.DeleteFeedbackResponses(ctx, filter, opt(req.Search))
	return FeedbackResponsesDeletedResp{Deleted: n}, err
}

// DeleteFeedbackResponsesReq is the list's filter and search, and how many
// responses the caller expects them to show.
type DeleteFeedbackResponsesReq struct {
	Filter []FeedbackResponseFilter `query:"filter"`
	Search *string                  `query:"search"`
	Count  *int                     `query:"count"`
}
