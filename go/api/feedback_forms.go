// package: api / schemaf endpoints
// type:    logic
// job:     lists, reads, creates, changes and deletes feedback forms
// limits:  decides nothing: the core does (core/feedback_form.go)
package api

import (
	"context"

	"cgl/api/wire"
	"cgl/core"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
)

// FeedbackFormResp is a feedback form as the caller sees it.
type FeedbackFormResp = wire.FeedbackFormView

// FeedbackFormPageResp is a page of feedback forms and the total.
type FeedbackFormPageResp = wire.Page[wire.FeedbackFormView]

// FeedbackFormFilter narrows the form list.
type FeedbackFormFilter string

const (
	FeedbackFormFilterSite FeedbackFormFilter = "site" // the site's own forms
)

// FeedbackFormSort orders the form list; the default is name.
type FeedbackFormSort string

const (
	FeedbackFormSortName          FeedbackFormSort = "name"
	FeedbackFormSortCreatedAt     FeedbackFormSort = "createdAt"
	FeedbackFormSortModifiedAt    FeedbackFormSort = "modifiedAt"
	FeedbackFormSortResponseCount FeedbackFormSort = "responseCount"
)

// ListFeedbackFormsEndpoint lists a page of the feedback forms the caller
// may list, and the total: a head or staff their organisation's, an admin
// every one.
type ListFeedbackFormsEndpoint struct{}

func (ListFeedbackFormsEndpoint) Method() string             { return "GET" }
func (ListFeedbackFormsEndpoint) Path() string               { return "/api/feedback/forms" }
func (ListFeedbackFormsEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (ListFeedbackFormsEndpoint) Handle(ctx context.Context, req ListFeedbackFormsReq) (FeedbackFormPageResp, error) {
	return wire.FeedbackFormViewPageOf(core.List(ctx, core.FeedbackForms, req.query()))
}

// ListFeedbackFormsReq filters, sorts and pages the forms.
type ListFeedbackFormsReq struct {
	ListParams[FeedbackFormFilter, FeedbackFormSort]
}

// FeedbackFormIDReq names a feedback form by its id.
type FeedbackFormIDReq struct {
	ID string `path:"id"`
}

// GetFeedbackFormEndpoint returns a feedback form the caller may read;
// others get 404.
type GetFeedbackFormEndpoint struct{}

func (GetFeedbackFormEndpoint) Method() string             { return "GET" }
func (GetFeedbackFormEndpoint) Path() string               { return "/api/feedback/forms/{id}" }
func (GetFeedbackFormEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetFeedbackFormEndpoint) Handle(ctx context.Context, req FeedbackFormIDReq) (FeedbackFormResp, error) {
	id, err := parseID(req.ID, "Invalid form ID")
	if err != nil {
		return FeedbackFormResp{}, err
	}
	return wire.FeedbackFormViewOf(core.ReadFeedbackForm(ctx, id))
}

// FeedbackQuestionReq is one question of a form as it is to be.
type FeedbackQuestionReq struct {
	// ID is a question the form has already; absent: a new one.
	ID   *uuid.UUID                `json:"id,omitempty"`
	Text string                    `json:"text"`
	Kind wire.FeedbackQuestionKind `json:"kind"`
	// Options are what a single or multiple question offers, two or more;
	// none for text.
	Options  []string `json:"options,omitempty"`
	Remember bool     `json:"remember,omitempty"`
}

// CreateFeedbackFormEndpoint creates a feedback form: a head's or staff's
// is their organisation's, an admin's the site's.
type CreateFeedbackFormEndpoint struct{}

func (CreateFeedbackFormEndpoint) Method() string             { return "POST" }
func (CreateFeedbackFormEndpoint) Path() string               { return "/api/feedback/forms" }
func (CreateFeedbackFormEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (CreateFeedbackFormEndpoint) Handle(ctx context.Context, req CreateFeedbackFormReq) (FeedbackFormResp, error) {
	return wire.FeedbackFormViewOf(core.CreateFeedbackForm(ctx, feedbackFormDraft(req.Name, req.Questions, req.TimerMinutes, req.LeaveTrigger)))
}

// CreateFeedbackFormReq is a new form.
type CreateFeedbackFormReq struct {
	Name      string                `json:"name"`
	Questions []FeedbackQuestionReq `json:"questions"`
	// TimerMinutes is 1 or more; absent: 3.
	TimerMinutes *int `json:"timerMinutes,omitempty"`
	LeaveTrigger bool `json:"leaveTrigger"`
}

// UpdateFeedbackFormEndpoint replaces what a feedback form holds: a
// question left out is gone. Responses keep the questions as they were.
type UpdateFeedbackFormEndpoint struct{}

func (UpdateFeedbackFormEndpoint) Method() string             { return "PUT" }
func (UpdateFeedbackFormEndpoint) Path() string               { return "/api/feedback/forms/{id}" }
func (UpdateFeedbackFormEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (UpdateFeedbackFormEndpoint) Handle(ctx context.Context, req UpdateFeedbackFormReq) (FeedbackFormResp, error) {
	id, err := parseID(req.ID, "Invalid form ID")
	if err != nil {
		return FeedbackFormResp{}, err
	}
	return wire.FeedbackFormViewOf(core.UpdateFeedbackForm(ctx, id, feedbackFormDraft(req.Name, req.Questions, req.TimerMinutes, req.LeaveTrigger)))
}

// UpdateFeedbackFormReq is the form from the path as it is to be.
type UpdateFeedbackFormReq struct {
	ID        string                `path:"id"`
	Name      string                `json:"name"`
	Questions []FeedbackQuestionReq `json:"questions"`
	// TimerMinutes is 1 or more; absent: 3.
	TimerMinutes *int `json:"timerMinutes,omitempty"`
	LeaveTrigger bool `json:"leaveTrigger"`
}

// DeleteFeedbackFormEndpoint deletes a feedback form with its responses; a
// workshop or site that used it uses none.
type DeleteFeedbackFormEndpoint struct{}

func (DeleteFeedbackFormEndpoint) Method() string             { return "DELETE" }
func (DeleteFeedbackFormEndpoint) Path() string               { return "/api/feedback/forms/{id}" }
func (DeleteFeedbackFormEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (DeleteFeedbackFormEndpoint) Handle(ctx context.Context, req FeedbackFormIDReq) (MessageResp, error) {
	id, err := parseID(req.ID, "Invalid form ID")
	if err != nil {
		return MessageResp{}, err
	}
	if err := core.DeleteFeedbackForm(ctx, id); err != nil {
		return MessageResp{}, err
	}
	return MessageResp{Message: "Feedback form deleted"}, nil
}

func feedbackFormDraft(name string, questions []FeedbackQuestionReq, timer *int, leave bool) core.FeedbackFormDraft {
	d := core.FeedbackFormDraft{Name: name, TimerMinutes: timer, LeaveTrigger: leave}
	for _, q := range questions {
		question := core.FeedbackQuestion{
			Text: q.Text, Kind: core.FeedbackQuestionKind(q.Kind), Options: q.Options, Remember: q.Remember,
		}
		if q.ID != nil {
			question.ID = *q.ID
		}
		d.Questions = append(d.Questions, question)
	}
	return d
}
