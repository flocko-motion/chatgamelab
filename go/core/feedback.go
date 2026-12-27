// package: core / feedback
// type:    logic
// job:     giving feedback in a session, and reading and deleting the responses
// limits:  the forms themselves (-> feedback_form.go); a session's transcript and log are the engine's
package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"cgl/core/internal/store"
	"cgl/db"
	"cgl/log"

	"engine"

	"github.com/google/uuid"
)

// A response is what a player answered in one session (#703). It holds no
// account, and outlives the session, the game, the workshop and the account;
// it goes with its form, or when whoever reads it deletes it. It is known by
// engine.PublicSessionID, as the session's transcript and log are: the
// session's own id never leaves the core with a response, since a share-link
// guest's session is open to whoever holds it.
//
// A debug snapshot (#714) is a response without a form: the session as text,
// for the admin to look into a problem. A session has one beside its
// response, known by an id of its own. Without a form it is no
// organisation's, so only who may read every response sees it.

// maxFeedbackAnswer is the longest a text answer may be, in characters.
const maxFeedbackAnswer = 10000

// ErrCodeFeedbackFormChanged: the answers do not fit the form that applies
// now; the player's page reads it again.
const ErrCodeFeedbackFormChanged = "feedback_form_changed"

// FeedbackTrigger is what opened the form.
type FeedbackTrigger string

const (
	FeedbackByButton  FeedbackTrigger = "button"
	FeedbackByTimer   FeedbackTrigger = "timer"
	FeedbackByLeaving FeedbackTrigger = "leaving"
	// FeedbackSnapshot marks a debug snapshot, which no form opened.
	FeedbackSnapshot FeedbackTrigger = "snapshot"
)

// FeedbackTexts are the site's texts beside every form; empty: the web
// app's translated default.
type FeedbackTexts struct {
	PrivacyNote string // above the questions
	ConsentText string // beside sharing the session
}

// FeedbackAnswer is the answer to one question, as it is stored: with the
// question's wording at the time.
type FeedbackAnswer struct {
	QuestionID uuid.UUID            `json:"questionId"`
	Question   string               `json:"question"`
	Kind       FeedbackQuestionKind `json:"kind"`
	// Values are the text written, or the options chosen.
	Values []string `json:"values"`
}

// SessionFeedback is a session's feedback as its player sees it.
type SessionFeedback struct {
	Form  *PlayerFeedbackForm // nil: no form applies, so there is no feedback
	Texts FeedbackTexts
	Given *GivenFeedback // nil: none yet
}

// PlayerFeedbackForm is a form as the player gets it.
type PlayerFeedbackForm struct {
	ID           uuid.UUID
	Name         string
	Questions    []FeedbackQuestion
	TimerMinutes int
	LeaveTrigger bool
}

// GivenFeedback is the response a player gave in their session.
type GivenFeedback struct {
	FormID        uuid.UUID
	Answers       []FeedbackAnswer
	SessionShared bool
	CreatedAt     time.Time
	ModifiedAt    time.Time
}

// feedbackSession is a session its player may give feedback in, and the
// form that applies to it.
type feedbackSession struct {
	row  db.V2FeedbackSessionRow
	form *PlayerFeedbackForm
}

// openFeedbackSession opens a session to give feedback in: {Create,
// FeedbackResponse}, its player. Anyone else's does not exist for the
// caller (ErrNotFound). A paused workshop takes feedback, as it is often
// paused at its end; a suspended organisation takes none.
func openFeedbackSession(ctx context.Context, session uuid.UUID) (*feedbackSession, error) {
	row, err := store.Queries().V2FeedbackSession(ctx, session)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !mayGiveFeedback(ctx, row.UserID, row.LinkGuest)) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.OrganisationSuspended {
		return nil, forbidden("the organisation of this session is suspended")
	}
	s := &feedbackSession{row: row}
	if row.FormID.Valid {
		questions, err := feedbackQuestionsOf(row.Questions.RawMessage)
		if err != nil {
			return nil, err
		}
		s.form = &PlayerFeedbackForm{
			ID: row.FormID.UUID, Name: row.FormName.String, Questions: questions,
			TimerMinutes: int(row.TimerMinutes.Int32), LeaveTrigger: row.LeaveTrigger.Bool,
		}
	}
	return s, nil
}

// ReadSessionFeedback is what the player of a session needs to give
// feedback: the form that applies (the one they answered already, else its
// workshop's, or the shared game's workshop's, else the site's), the texts
// beside it, and what they gave already.
func ReadSessionFeedback(ctx context.Context, session uuid.UUID) (*SessionFeedback, error) {
	s, err := openFeedbackSession(ctx, session)
	if err != nil {
		return nil, err
	}
	feedback := &SessionFeedback{
		Form:  s.form,
		Texts: FeedbackTexts{PrivacyNote: s.row.FeedbackPrivacyNote, ConsentText: s.row.FeedbackConsentText},
	}
	given, err := store.Queries().V2SessionFeedback(ctx, session)
	if errors.Is(err, sql.ErrNoRows) {
		return feedback, nil
	}
	if err != nil {
		return nil, err
	}
	answers, err := feedbackAnswersOf(given.Answers)
	if err != nil {
		return nil, err
	}
	feedback.Given = &GivenFeedback{
		FormID: given.FormID, Answers: answers, SessionShared: given.SessionShared,
		CreatedAt: given.CreatedAt, ModifiedAt: given.ModifiedAt,
	}
	return feedback, nil
}

// FeedbackDraft is the feedback a player gives.
type FeedbackDraft struct {
	Trigger FeedbackTrigger
	Answers []FeedbackAnswerDraft // every answer is optional
	// Shared is the session as text, from the engine, when the player
	// consented to share it; nil: not shared. It never comes from a client.
	Shared *SharedSession
}

// FeedbackAnswerDraft answers one question of the form.
type FeedbackAnswerDraft struct {
	QuestionID uuid.UUID
	Values     []string
}

// SharedSession is a session as text.
type SharedSession struct {
	Transcript string // what the player saw
	Log        string // what the engine did
}

// SaveFeedback saves the one response of a session, replacing the one given
// before, a session shared then included: {Create, FeedbackResponse}.
// Without a form that applies there is no feedback (ErrNotFound).
func SaveFeedback(ctx context.Context, session uuid.UUID, d FeedbackDraft) (*SessionFeedback, error) {
	s, err := openFeedbackSession(ctx, session)
	if err != nil {
		return nil, err
	}
	if s.form == nil {
		return nil, ErrNotFound
	}
	if !slices.Contains([]FeedbackTrigger{FeedbackByButton, FeedbackByTimer, FeedbackByLeaving}, d.Trigger) {
		return nil, refuse("unknown trigger %q; known: button, timer, leaving", d.Trigger)
	}
	answers, err := answersTo(s.form.Questions, d.Answers)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(answers)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(engine.PublicSessionID(session.String()))
	if err != nil {
		return nil, err
	}
	p := db.V2SaveFeedbackParams{
		SessionID: session, ID: id, FormID: s.form.ID, GameID: s.row.GameID, GameName: s.row.GameName,
		WorkshopID: s.row.WorkshopID, WorkshopName: s.row.WorkshopName, Trigger: string(d.Trigger), Answers: raw,
	}
	if d.Shared != nil {
		p.Transcript, p.Log = sqlString(&d.Shared.Transcript), sqlString(&d.Shared.Log)
	}
	if err := store.Queries().V2SaveFeedback(ctx, p); err != nil {
		return nil, err
	}
	// neither who nor which session: a response leads to no player
	log.Info("feedback saved", "feedback_form_id", s.form.ID)
	return ReadSessionFeedback(ctx, session)
}

// SaveDebugSnapshot stores a session as text, from the engine, for the admin,
// and answers the snapshot's id: {Create, FeedbackResponse}. Saving it again
// refreshes it under the same id. It takes no form and leaves the session's
// response as it is.
func SaveDebugSnapshot(ctx context.Context, session uuid.UUID, texts SharedSession) (uuid.UUID, error) {
	s, err := openFeedbackSession(ctx, session)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := store.Queries().V2SaveDebugSnapshot(ctx, db.V2SaveDebugSnapshotParams{
		SessionID: session, GameID: s.row.GameID, GameName: s.row.GameName,
		WorkshopID: s.row.WorkshopID, WorkshopName: s.row.WorkshopName,
		Transcript: texts.Transcript, Log: texts.Log,
	})
	if err != nil {
		return uuid.Nil, err
	}
	// neither who nor which session, as with a response
	log.Info("debug snapshot saved", "snapshot_id", id)
	return id, nil
}

// answersTo are the answers as stored: in the form's order, each with its
// question's wording, the unanswered left out. Answers that do not fit the
// questions are to a form edited meanwhile, and refused as such.
func answersTo(questions []FeedbackQuestion, drafts []FeedbackAnswerDraft) ([]FeedbackAnswer, error) {
	changed := conflict(ErrCodeFeedbackFormChanged, "the feedback form has changed")
	given := map[uuid.UUID][]string{}
	for _, a := range drafts {
		if _, twice := given[a.QuestionID]; twice {
			return nil, refuse("a question is answered twice")
		}
		if !slices.ContainsFunc(questions, func(q FeedbackQuestion) bool { return q.ID == a.QuestionID }) {
			return nil, changed
		}
		given[a.QuestionID] = a.Values
	}
	answers := []FeedbackAnswer{}
	for _, q := range questions {
		values := []string{}
		for _, v := range given[q.ID] {
			v = strings.TrimSpace(v)
			switch {
			case v == "":
				continue
			case q.Kind == FeedbackText && utf8.RuneCountInString(v) > maxFeedbackAnswer:
				return nil, refuse("an answer has at most %d characters", maxFeedbackAnswer)
			case q.Kind != FeedbackText && !slices.Contains(q.Options, v):
				return nil, changed
			case slices.Contains(values, v):
				return nil, refuse("an option is chosen twice")
			}
			values = append(values, v)
		}
		if len(values) > 1 && q.Kind != FeedbackMultiple {
			return nil, refuse("this question takes one answer")
		}
		if len(values) > 0 {
			answers = append(answers, FeedbackAnswer{QuestionID: q.ID, Question: q.Text, Kind: q.Kind, Values: values})
		}
	}
	return answers, nil
}

func feedbackAnswersOf(raw json.RawMessage) ([]FeedbackAnswer, error) {
	answers := []FeedbackAnswer{}
	return answers, json.Unmarshal(raw, &answers)
}

// FeedbackResponse is one response as whoever reads its form's responses
// lists it: where, when and how it was given.
type FeedbackResponse struct {
	ID               uuid.UUID
	FormID           *uuid.UUID // nil: a debug snapshot
	FormName         *string
	OrganisationID   *uuid.UUID // the form's; nil: the site's
	OrganisationName *string
	GameID           uuid.UUID
	GameName         string
	WorkshopID       *uuid.UUID
	WorkshopName     *string
	Trigger          FeedbackTrigger
	SessionShared    bool
	CreatedAt        time.Time
	ModifiedAt       time.Time

	mayDelete bool
}

// MayDelete says whether the caller may delete it: {Delete,
// FeedbackResponse}.
func (r *FeedbackResponse) MayDelete() bool { return r.mayDelete }

// IsSnapshot says whether it is a debug snapshot, which answers no form.
func (r *FeedbackResponse) IsSnapshot() bool { return r.FormID == nil }

// FeedbackResponseTexts is one response with what it says.
type FeedbackResponseTexts struct {
	FeedbackResponse
	Answers []FeedbackAnswer
	Shared  *SharedSession // nil: the player did not share the session
}

// ReadFeedbackResponse opens one response: {Read, FeedbackResponse}.
// Otherwise it does not exist for the caller (ErrNotFound).
func ReadFeedbackResponse(ctx context.Context, id uuid.UUID) (*FeedbackResponseTexts, error) {
	responses, err := loadFeedbackResponses(ctx, readFeedbackResponseGates(ctx, id))
	if err != nil {
		return nil, err
	}
	if len(responses) == 0 {
		return nil, ErrNotFound
	}
	t, err := store.Queries().V2FeedbackResponseTexts(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	answers, err := feedbackAnswersOf(t.Answers)
	if err != nil {
		return nil, err
	}
	r := &FeedbackResponseTexts{FeedbackResponse: *responses[0], Answers: answers}
	if t.Transcript.Valid {
		r.Shared = &SharedSession{Transcript: t.Transcript.String, Log: t.Log.String}
	}
	return r, nil
}

func loadFeedbackResponses(ctx context.Context, p db.V2FeedbackResponsesParams) ([]*FeedbackResponse, error) {
	rows, err := store.Queries().V2FeedbackResponses(ctx, p)
	if err != nil {
		return nil, err
	}
	responses := make([]*FeedbackResponse, len(rows))
	for i, r := range rows {
		responses[i] = &FeedbackResponse{
			ID: r.ID, FormID: ptrUUID(r.FormID), FormName: nullString(r.FormName),
			OrganisationID: ptrUUID(r.InstitutionID), OrganisationName: nullString(r.OrganisationName),
			GameID: r.GameID, GameName: r.GameName, WorkshopID: ptrUUID(r.WorkshopID), WorkshopName: nullString(r.WorkshopName),
			Trigger: FeedbackTrigger(r.Trigger), SessionShared: r.SessionShared,
			CreatedAt: r.CreatedAt, ModifiedAt: r.ModifiedAt, mayDelete: r.MayDelete,
		}
	}
	return responses, nil
}

const (
	feedbackByForm     = "form:"
	feedbackByWorkshop = "workshop:"
	feedbackFrom       = "from:"
	feedbackBefore     = "before:"
	feedbackSnapshots  = "snapshots"
)

// FeedbackResponses is the list of the responses the caller may list:
// {List, FeedbackResponse}. "form:<id>", "workshop:<id>", "snapshots", the
// debug snapshots, and the time they were given, "from:<time>" (that time
// included) and "before:<time>" in RFC 3339, narrow it.
var FeedbackResponses Lister[*FeedbackResponse] = feedbackResponses{}

type feedbackResponses struct{}

func (feedbackResponses) Spec() ListSpec {
	return ListSpec{
		Filters:        []string{feedbackSnapshots},
		FilterFamilies: []string{feedbackByForm, feedbackByWorkshop, feedbackFrom, feedbackBefore},
		Sorts:          []string{"createdAt", "form", "workshop", "game"},
		DefaultSort:    "createdAt",
		DefaultDir:     "desc",
	}
}

func (feedbackResponses) Query(ctx context.Context, q ListQuery) (Page[*FeedbackResponse], error) {
	p := listFeedbackResponsesGates(ctx)
	for _, f := range q.Filter {
		if f == feedbackSnapshots {
			p.OnlySnapshots = true
			continue
		}
		family, raw, _ := strings.Cut(f, ":")
		family += ":"
		if family == feedbackFrom || family == feedbackBefore {
			t, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return Page[*FeedbackResponse]{}, refuse("the filter %q names no time in RFC 3339", f)
			}
			// Filters combine: of several, the narrowest holds.
			if family == feedbackFrom && (!p.GivenFrom.Valid || t.After(p.GivenFrom.Time)) {
				p.GivenFrom = sql.NullTime{Time: t, Valid: true}
			}
			if family == feedbackBefore && (!p.GivenBefore.Valid || t.Before(p.GivenBefore.Time)) {
				p.GivenBefore = sql.NullTime{Time: t, Valid: true}
			}
			continue
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			return Page[*FeedbackResponse]{}, refuse("the filter %q names no id", f)
		}
		if family == feedbackByForm {
			p.Forms = append(p.Forms, id)
		} else {
			p.Workshops = append(p.Workshops, id)
		}
	}
	all, err := loadFeedbackResponses(ctx, p)
	if err != nil {
		return Page[*FeedbackResponse]{}, err
	}
	// Only a whole id finds a response by it: a short word is in many ids by
	// chance, and what a search shows is deleted together.
	_, notID := uuid.Parse(strings.TrimSpace(q.Search))
	return pageItems(all, q, itemRules[*FeedbackResponse]{
		search: func(r *FeedbackResponse) []string {
			texts := []string{deref(r.FormName), r.GameName, deref(r.WorkshopName), deref(r.OrganisationName)}
			if notID == nil {
				texts = append(texts, r.ID.String())
			}
			return texts
		},
		filter: keepAll[*FeedbackResponse],
		sorts: map[string]func(a, b *FeedbackResponse) int{
			"createdAt": byValue(func(r *FeedbackResponse) int64 { return r.CreatedAt.UnixNano() }),
			"form":      byText(func(r *FeedbackResponse) string { return deref(r.FormName) }),
			"workshop":  byText(func(r *FeedbackResponse) string { return deref(r.WorkshopName) }),
			"game":      byText(func(r *FeedbackResponse) string { return r.GameName }),
		},
	}), nil
}

// DeleteFeedbackResponse deletes one response: {Delete, FeedbackResponse}.
func DeleteFeedbackResponse(ctx context.Context, id uuid.UUID) error {
	responses, err := loadFeedbackResponses(ctx, readFeedbackResponseGates(ctx, id))
	if err != nil {
		return err
	}
	if len(responses) == 0 {
		return ErrNotFound
	}
	if !responses[0].MayDelete() {
		return forbidden("you may not delete this response")
	}
	_, err = deleteFeedbackResponses(ctx, responses)
	return err
}

// DeleteFeedbackResponses deletes every response the list shows for a
// filter or search, of those the caller may delete, and says how many. With
// neither it is refused: that would be every response.
func DeleteFeedbackResponses(ctx context.Context, filter []string, search string) (int, error) {
	if len(filter) == 0 && strings.TrimSpace(search) == "" {
		return 0, refuse("name a filter or a search for the responses to delete")
	}
	page, err := List(ctx, FeedbackResponses, ListQuery{Filter: filter, Search: search})
	if err != nil {
		return 0, err
	}
	return deleteFeedbackResponses(ctx, page.Items)
}

// deleteFeedbackResponses deletes those of the responses the caller may.
func deleteFeedbackResponses(ctx context.Context, responses []*FeedbackResponse) (int, error) {
	ids := []uuid.UUID{}
	for _, r := range responses {
		if r.MayDelete() {
			ids = append(ids, r.ID)
		}
	}
	n, err := store.Queries().V2DeleteFeedbackResponses(ctx, ids)
	if err != nil {
		return 0, err
	}
	log.Info("feedback responses deleted", "count", n, "by", account(ctx).UUID)
	return int(n), nil
}
