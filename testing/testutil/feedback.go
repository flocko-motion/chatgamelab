// package: testutil / the words for feedback
// type:    logic
// job:     feedback forms, a player's response in their session, and the responses for those who read them
// limits:  feedback words only; playing goes through sessions.go
package testutil

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"cgl/apiclient"

	"github.com/google/uuid"
)

// What the API answers about feedback.
type (
	FeedbackForm           = apiclient.FeedbackFormView
	FeedbackResponse       = apiclient.FeedbackResponseView
	FeedbackResponseDetail = apiclient.FeedbackResponseDetailView
	SessionFeedback        = apiclient.SessionFeedbackView
	FeedbackSettings       = apiclient.FeedbackSettingsReq
	FeedbackResponsePage   = page[FeedbackResponse]
)

const (
	// CodeFeedbackFormChanged: the answers fit an earlier state of the form.
	CodeFeedbackFormChanged = "feedback_form_changed"
	// CodeSessionNotShareable: the session cannot go with its feedback now.
	CodeSessionNotShareable = "session_not_shareable"
)

// FeedbackFormDraft is a feedback form as a test writes it.
type FeedbackFormDraft struct {
	Name         string
	Questions    []FeedbackQuestion
	TimerMinutes *int
	LeaveTrigger bool
}

// FeedbackQuestion is one question of a draft.
type FeedbackQuestion = apiclient.FeedbackQuestionReq

// AskText asks for a text.
func AskText(question string) FeedbackQuestion {
	return FeedbackQuestion{Kind: "text", Text: question}
}

// AskOneOf asks for one of the options.
func AskOneOf(question string, options ...string) FeedbackQuestion {
	return FeedbackQuestion{Kind: "single", Text: question, Options: &options}
}

// AskAnyOf asks for any of the options.
func AskAnyOf(question string, options ...string) FeedbackQuestion {
	return FeedbackQuestion{Kind: "multiple", Text: question, Options: &options}
}

// Remembered has the player's browser remember the answer.
func Remembered(q FeedbackQuestion) FeedbackQuestion {
	yes := true
	q.Remember = &yes
	return q
}

// Kept is a question the form has already, as a change keeps it.
func Kept(form FeedbackForm, question int) FeedbackQuestion {
	q := form.Questions[question]
	return FeedbackQuestion{Id: &q.Id, Kind: q.Kind, Text: q.Text, Options: &q.Options, Remember: &q.Remember}
}

func (d FeedbackFormDraft) questions() []FeedbackQuestion {
	if d.Questions == nil {
		return []FeedbackQuestion{}
	}
	return d.Questions
}

// CreateFeedbackForm creates a feedback form.
func (c caller) CreateFeedbackForm(d FeedbackFormDraft) (FeedbackForm, error) {
	return decode[FeedbackForm](c.api.PostApiFeedbackFormsWithResponse(ctx(), apiclient.CreateFeedbackFormReq{
		Name: d.Name, Questions: d.questions(), TimerMinutes: d.TimerMinutes, LeaveTrigger: d.LeaveTrigger,
	}))
}

// UpdateFeedbackForm replaces what a feedback form holds.
func (c caller) UpdateFeedbackForm(formID string, d FeedbackFormDraft) (FeedbackForm, error) {
	return decode[FeedbackForm](c.api.PutApiFeedbackFormsIdWithResponse(ctx(), formID, apiclient.UpdateFeedbackFormReq{
		Name: d.Name, Questions: d.questions(), TimerMinutes: d.TimerMinutes, LeaveTrigger: d.LeaveTrigger,
	}))
}

// GetFeedbackForm is one feedback form.
func (c caller) GetFeedbackForm(formID string) (FeedbackForm, error) {
	return decode[FeedbackForm](c.api.GetApiFeedbackFormsIdWithResponse(ctx(), formID))
}

// ListFeedbackForms is the feedback forms the caller may see.
func (c caller) ListFeedbackForms(filters ...string) ([]FeedbackForm, error) {
	params := &apiclient.GetApiFeedbackFormsParams{}
	if len(filters) > 0 {
		list := make([]apiclient.FeedbackFormFilter, len(filters))
		for i, f := range filters {
			list[i] = apiclient.FeedbackFormFilter(f)
		}
		params.Filter = &list
	}
	return decodeItems[FeedbackForm](c.api.GetApiFeedbackFormsWithResponse(ctx(), params))
}

// DeleteFeedbackForm deletes a feedback form with its responses.
func (c caller) DeleteFeedbackForm(formID string) error {
	return done(c.api.DeleteApiFeedbackFormsIdWithResponse(ctx(), formID))
}

// UseFeedbackFormInWorkshop sets a workshop's feedback form; "" for none.
func (c caller) UseFeedbackFormInWorkshop(workshopID, formID string) (Workshop, error) {
	return decode[Workshop](c.api.PatchApiWorkshopsIdWithResponse(ctx(), workshopID, apiclient.UpdateWorkshopReq{FeedbackFormId: &formID}))
}

// UseFeedbackFormOnSite sets the active site form; "" for none.
func (c caller) UseFeedbackFormOnSite(formID string) (SystemSettings, error) {
	return c.UpdateSystemSettings(SettingsUpdate{Feedback: &FeedbackSettings{FormId: &formID}})
}

// SessionFeedback is a session's feedback, as its player gets it.
func (c caller) SessionFeedback(sessionID string) (SessionFeedback, error) {
	return decode[SessionFeedback](c.api.GetApiSessionsIdFeedbackWithResponse(ctx(), sessionID))
}

// FeedbackAnswer is an answer to one of a form's questions.
type FeedbackAnswer = apiclient.FeedbackAnswerReq

// Answer answers a form's question, counted from 0.
func Answer(form FeedbackForm, question int, values ...string) FeedbackAnswer {
	return FeedbackAnswer{QuestionId: form.Questions[question].Id, Values: values}
}

// GiveFeedback saves a session's response, opened by the feedback button.
func (c caller) GiveFeedback(sessionID string, answers ...FeedbackAnswer) (SessionFeedback, error) {
	return c.GiveFeedbackBy("button", sessionID, answers...)
}

// GiveFeedbackBy saves a session's response, opened by a trigger.
func (c caller) GiveFeedbackBy(trigger, sessionID string, answers ...FeedbackAnswer) (SessionFeedback, error) {
	return c.saveFeedback(trigger, sessionID, false, answers)
}

// GiveFeedbackSharingSession saves a session's response with consent to
// share the session: its transcript and log go along.
func (c caller) GiveFeedbackSharingSession(sessionID string, answers ...FeedbackAnswer) (SessionFeedback, error) {
	return c.saveFeedback("button", sessionID, true, answers)
}

// CreateDebugSnapshot stores a session as a debug snapshot, with consent, and
// answers the snapshot's id.
func (c caller) CreateDebugSnapshot(sessionID string) (string, error) {
	snapshot, err := decode[apiclient.DebugSnapshotResp](c.api.PutApiSessionsIdSnapshotWithResponse(ctx(), sessionID))
	return snapshot.Id.String(), err
}

func (c caller) saveFeedback(trigger, sessionID string, share bool, answers []FeedbackAnswer) (SessionFeedback, error) {
	if answers == nil {
		answers = []FeedbackAnswer{}
	}
	return decode[SessionFeedback](c.api.PutApiSessionsIdFeedbackWithResponse(ctx(), sessionID, apiclient.SaveSessionFeedbackReq{
		Trigger: apiclient.FeedbackTrigger(trigger), Answers: answers, ShareSession: share,
	}))
}

// OfForm and OfWorkshop are the filters of the responses.
func OfForm(form FeedbackForm) string     { return "form:" + form.Id.String() }
func OfWorkshop(workshopID string) string { return "workshop:" + workshopID }

// From and Before are the filters of the responses by time.
func From(t time.Time) string   { return "from:" + t.Format(time.RFC3339Nano) }
func Before(t time.Time) string { return "before:" + t.Format(time.RFC3339Nano) }

// DebugSnapshots is the filter that keeps only the debug snapshots.
const DebugSnapshots = "snapshots"

// ListFeedbackResponses is the responses the caller may see, narrowed by
// filters.
func (c caller) ListFeedbackResponses(filters ...string) ([]FeedbackResponse, error) {
	p, err := c.ListFeedbackResponsesPage(ListQuery{Filter: filters})
	return p.Items, err
}

// ListFeedbackResponsesPage is a page of the responses.
func (c caller) ListFeedbackResponsesPage(q ListQuery) (FeedbackResponsePage, error) {
	return decode[FeedbackResponsePage](c.api.GetApiFeedbackResponsesWithResponse(ctx(), &apiclient.GetApiFeedbackResponsesParams{
		Filter:  nonEmpty(q.Filter),
		Search:  someText(q.Search),
		SortBy:  (*apiclient.FeedbackResponseSort)(someText(q.SortBy)),
		SortDir: (*apiclient.SortDir)(someText(q.SortDir)),
		Limit:   someCount(q.Limit),
		Offset:  someCount(q.Offset),
	}))
}

// FeedbackResponseChoices is the forms and workshops the responses can be
// narrowed to, by name.
func (c caller) FeedbackResponseChoices() (forms, workshops []string, err error) {
	v, err := decode[apiclient.FeedbackResponseChoicesView](c.api.GetApiFeedbackResponsesChoicesWithResponse(ctx()))
	for _, f := range v.Forms {
		forms = append(forms, f.Name)
	}
	for _, w := range v.Workshops {
		workshops = append(workshops, w.Name)
	}
	return forms, workshops, err
}

// OffersDebugSnapshots says whether the responses can be narrowed to debug
// snapshots.
func (c caller) OffersDebugSnapshots() (bool, error) {
	v, err := decode[apiclient.FeedbackResponseChoicesView](c.api.GetApiFeedbackResponsesChoicesWithResponse(ctx()))
	return v.Snapshots, err
}

// DownloadFeedback is the zip of the responses the filters keep: its files'
// texts by name.
func (c caller) DownloadFeedback(filters ...string) (map[string]string, error) {
	r, err := c.api.GetApiFeedbackResponsesZipWithResponse(ctx(), func(_ context.Context, req *http.Request) error {
		req.URL.RawQuery = url.Values{"filter": filters}.Encode()
		return nil
	})
	if err := done(r, err); err != nil {
		return nil, err
	}
	_, files, err := CglFiles(r.Body)
	texts := map[string]string{}
	for name, data := range files {
		texts[name] = string(data)
	}
	return texts, err
}

// GetFeedbackResponse is one response with what it says.
func (c caller) GetFeedbackResponse(responseID string) (FeedbackResponseDetail, error) {
	return decode[FeedbackResponseDetail](c.api.GetApiFeedbackResponsesIdWithResponse(ctx(), responseID))
}

// DeleteFeedbackResponse deletes one response.
func (c caller) DeleteFeedbackResponse(responseID string) error {
	return done(c.api.DeleteApiFeedbackResponsesIdWithResponse(ctx(), responseID))
}

// DeleteFeedbackResponses deletes every response the filters keep, and
// answers how many.
func (c caller) DeleteFeedbackResponses(filters ...string) (int, error) {
	resp, err := decode[apiclient.FeedbackResponsesDeletedResp](c.api.DeleteApiFeedbackResponsesWithResponse(ctx(),
		&apiclient.DeleteApiFeedbackResponsesParams{Filter: nonEmpty(filters)}))
	return resp.Deleted, err
}

// DeleteCountedFeedbackResponses deletes every response the filters keep, if
// they are as many as counted.
func (c caller) DeleteCountedFeedbackResponses(count int, filters ...string) error {
	return done(c.api.DeleteApiFeedbackResponsesWithResponse(ctx(),
		&apiclient.DeleteApiFeedbackResponsesParams{Filter: nonEmpty(filters), Count: &count}))
}

// PublicSessionID is the hash a session is known by to those who may not
// play it, computed here on its own rather than by the engine's function.
func PublicSessionID(sessionID string) string {
	id := uuid.MustParse(sessionID)
	return uuid.NewHash(sha256.New(), uuid.Nil, id[:], 8).String()
}

// SessionWasShared writes a transcript and a log into a session's response,
// past the core: the engine's texts, as saving with consent stores them.
func (s *BaseSuite) SessionWasShared(sessionID, transcript, log string) {
	s.T().Helper()
	id := uuid.MustParse(sessionID)
	s.DatabaseAccepts(fmt.Sprintf("UPDATE feedback_response SET transcript = '%s', log = '%s' WHERE session_id = '%s'", transcript, log, id))
}
