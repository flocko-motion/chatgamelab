// package: api/wire / feedback views
// type:    logic
// job:     feedback forms and responses on the wire: for those who make and read them, and for the player
// limits:  converts the core's types; decides nothing (-> core/feedback_form.go, core/feedback.go)
package wire

import (
	"slices"
	"strings"
	"time"

	"cgl/core"

	"github.com/google/uuid"
)

// FeedbackQuestionKind is how a question is answered: in one's own words,
// with one option, or with any number of them.
type FeedbackQuestionKind string

const (
	FeedbackQuestionText     FeedbackQuestionKind = "text"
	FeedbackQuestionSingle   FeedbackQuestionKind = "single"
	FeedbackQuestionMultiple FeedbackQuestionKind = "multiple"
)

// FeedbackTrigger is what opened the form: the feedback button, the form's
// timer, or the player leaving the game; or snapshot, for a debug snapshot,
// which no form is given with.
type FeedbackTrigger string

const (
	FeedbackTriggerButton   FeedbackTrigger = "button"
	FeedbackTriggerTimer    FeedbackTrigger = "timer"
	FeedbackTriggerLeaving  FeedbackTrigger = "leaving"
	FeedbackTriggerSnapshot FeedbackTrigger = "snapshot"
)

// FeedbackQuestionView is one question of a form.
type FeedbackQuestionView struct {
	// ID stays when the form is edited.
	ID   uuid.UUID            `json:"id"`
	Text string               `json:"text"`
	Kind FeedbackQuestionKind `json:"kind"`
	// Options are what a single or multiple question offers; empty for text.
	Options []string `json:"options"`
	// Remember: the player's browser keeps the answer and fills it in for
	// this form's next session.
	Remember bool `json:"remember"`
}

// FeedbackFormView is a form as whoever may read it sees it.
type FeedbackFormView struct {
	ID uuid.UUID `json:"id"`
	// Institution is whose form it is; absent: the site's.
	Institution *NamedRef              `json:"institution,omitempty"`
	Name        string                 `json:"name"`
	Questions   []FeedbackQuestionView `json:"questions"`
	// TimerMinutes: the form opens by itself after this long in a session.
	TimerMinutes int `json:"timerMinutes"`
	// LeaveTrigger: the form opens when the player leaves the game.
	LeaveTrigger bool `json:"leaveTrigger"`
	// ResponseCount is how many responses go when the form is deleted.
	ResponseCount int       `json:"responseCount"`
	CreatedAt     time.Time `json:"createdAt"`
	ModifiedAt    time.Time `json:"modifiedAt"`
	MayEdit       bool      `json:"mayEdit"`
	MayDelete     bool      `json:"mayDelete"`
}

// FeedbackAnswerView is the answer to one question, worded as it was.
type FeedbackAnswerView struct {
	QuestionID uuid.UUID            `json:"questionId"`
	Question   string               `json:"question"`
	Kind       FeedbackQuestionKind `json:"kind"`
	// Values are the text written, or the options chosen.
	Values []string `json:"values"`
}

// FeedbackResponseView is a response in a list.
type FeedbackResponseView struct {
	// ID names the response and does not open its session: a hash of the
	// session's id, or a debug snapshot's own.
	ID uuid.UUID `json:"id"`
	// Form is what it answers; absent: it is a debug snapshot.
	Form *NamedRef `json:"form,omitempty"`
	// Institution is whose form it answers; absent: the site's.
	Institution *NamedRef `json:"institution,omitempty"`
	// Game and Workshop are named as they were; either may be gone.
	Game     NamedRef        `json:"game"`
	Workshop *NamedRef       `json:"workshop,omitempty"`
	Trigger  FeedbackTrigger `json:"trigger"`
	// SessionShared: the player shared the session, as transcript and log.
	SessionShared bool      `json:"sessionShared"`
	CreatedAt     time.Time `json:"createdAt"`
	ModifiedAt    time.Time `json:"modifiedAt"`
	MayDelete     bool      `json:"mayDelete"`
}

// FeedbackResponseDetailView is one response with what it says.
type FeedbackResponseDetailView struct {
	FeedbackResponseView
	Answers []FeedbackAnswerView `json:"answers"`
	// Transcript and Log are the session as text, where it was shared.
	Transcript *string `json:"transcript,omitempty"`
	Log        *string `json:"log,omitempty"`
}

// FeedbackResponseChoicesView is what a list of responses can be narrowed to.
type FeedbackResponseChoicesView struct {
	Forms     []FeedbackFormChoice `json:"forms"`
	Workshops []NamedRef           `json:"workshops"`
	// Snapshots: there are debug snapshots among them.
	Snapshots bool `json:"snapshots"`
}

// FeedbackFormChoice is a form with responses.
type FeedbackFormChoice struct {
	NamedRef
	// Institution is whose form it is; absent: the site's.
	Institution *NamedRef `json:"institution,omitempty"`
}

// SessionFeedbackView is a session's feedback for its player.
type SessionFeedbackView struct {
	// Form is the form that applies; absent: the session has no feedback.
	Form *PlayerFeedbackFormView `json:"form,omitempty"`
	// PrivacyNote and ConsentText are the site's texts beside the form;
	// empty: the web app's translated default.
	PrivacyNote string `json:"privacyNote"`
	ConsentText string `json:"consentText"`
	// Response is what the player gave already; absent: nothing yet.
	Response *GivenFeedbackView `json:"response,omitempty"`
}

// PlayerFeedbackFormView is a form as the player gets it.
type PlayerFeedbackFormView struct {
	ID           uuid.UUID              `json:"id"`
	Name         string                 `json:"name"`
	Questions    []FeedbackQuestionView `json:"questions"`
	TimerMinutes int                    `json:"timerMinutes"`
	LeaveTrigger bool                   `json:"leaveTrigger"`
}

// GivenFeedbackView is the response a player gave in their session. FormID
// is the form it answers, which may no longer be the one that applies.
type GivenFeedbackView struct {
	FormID        uuid.UUID            `json:"formId"`
	Answers       []FeedbackAnswerView `json:"answers"`
	SessionShared bool                 `json:"sessionShared"`
	CreatedAt     time.Time            `json:"createdAt"`
	ModifiedAt    time.Time            `json:"modifiedAt"`
}

// FeedbackFormViewOf converts one form, passing a loading error through.
func FeedbackFormViewOf(f *core.FeedbackForm, err error) (FeedbackFormView, error) {
	if err != nil {
		return FeedbackFormView{}, err
	}
	return feedbackFormView(f), nil
}

// FeedbackFormViewPageOf converts a page of forms.
func FeedbackFormViewPageOf(p core.Page[*core.FeedbackForm], err error) (Page[FeedbackFormView], error) {
	return pageOf(p, err, feedbackFormView)
}

// FeedbackResponseViewPageOf converts a page of responses.
func FeedbackResponseViewPageOf(p core.Page[*core.FeedbackResponse], err error) (Page[FeedbackResponseView], error) {
	return pageOf(p, err, feedbackResponseView)
}

// FeedbackResponseChoicesViewOf gathers the forms and workshops of responses
// listed newest first; one named differently over time goes by its last name.
func FeedbackResponseChoicesViewOf(p core.Page[*core.FeedbackResponse], err error) (FeedbackResponseChoicesView, error) {
	if err != nil {
		return FeedbackResponseChoicesView{}, err
	}
	v := FeedbackResponseChoicesView{Forms: []FeedbackFormChoice{}, Workshops: []NamedRef{}}
	seen := map[uuid.UUID]bool{}
	for _, r := range p.Items {
		if r.IsSnapshot() {
			v.Snapshots = true
		} else if f := namedRef(r.FormID, r.FormName); !seen[f.ID] {
			seen[f.ID] = true
			v.Forms = append(v.Forms, FeedbackFormChoice{NamedRef: *f, Institution: namedRef(r.OrganisationID, r.OrganisationName)})
		}
		if w := namedRef(r.WorkshopID, r.WorkshopName); w != nil && !seen[w.ID] {
			seen[w.ID] = true
			v.Workshops = append(v.Workshops, *w)
		}
	}
	byName := func(a, b NamedRef) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) }
	slices.SortStableFunc(v.Forms, func(a, b FeedbackFormChoice) int { return byName(a.NamedRef, b.NamedRef) })
	slices.SortStableFunc(v.Workshops, byName)
	return v, nil
}

// FeedbackResponseDetailViewOf converts one response with what it says.
func FeedbackResponseDetailViewOf(r *core.FeedbackResponseTexts, err error) (FeedbackResponseDetailView, error) {
	if err != nil {
		return FeedbackResponseDetailView{}, err
	}
	v := FeedbackResponseDetailView{
		FeedbackResponseView: feedbackResponseView(&r.FeedbackResponse),
		Answers:              feedbackAnswerViews(r.Answers),
	}
	if s := r.Shared; s != nil {
		v.Transcript, v.Log = &s.Transcript, &s.Log
	}
	return v, nil
}

// SessionFeedbackViewOf converts a session's feedback.
func SessionFeedbackViewOf(f *core.SessionFeedback, err error) (SessionFeedbackView, error) {
	if err != nil {
		return SessionFeedbackView{}, err
	}
	v := SessionFeedbackView{PrivacyNote: f.Texts.PrivacyNote, ConsentText: f.Texts.ConsentText}
	if form := f.Form; form != nil {
		v.Form = &PlayerFeedbackFormView{
			ID: form.ID, Name: form.Name, Questions: feedbackQuestionViews(form.Questions),
			TimerMinutes: form.TimerMinutes, LeaveTrigger: form.LeaveTrigger,
		}
	}
	if g := f.Given; g != nil {
		v.Response = &GivenFeedbackView{
			FormID: g.FormID, Answers: feedbackAnswerViews(g.Answers), SessionShared: g.SessionShared,
			CreatedAt: g.CreatedAt, ModifiedAt: g.ModifiedAt,
		}
	}
	return v, nil
}

func feedbackFormView(f *core.FeedbackForm) FeedbackFormView {
	return FeedbackFormView{
		ID: f.ID, Institution: namedRef(f.OrganisationID, f.OrganisationName), Name: f.Name,
		Questions: feedbackQuestionViews(f.Questions), TimerMinutes: f.TimerMinutes, LeaveTrigger: f.LeaveTrigger,
		ResponseCount: f.ResponseCount, CreatedAt: f.CreatedAt, ModifiedAt: f.ModifiedAt,
		MayEdit: f.MayEdit(), MayDelete: f.MayDelete(),
	}
}

func feedbackResponseView(r *core.FeedbackResponse) FeedbackResponseView {
	return FeedbackResponseView{
		ID: r.ID, Form: namedRef(r.FormID, r.FormName),
		Institution: namedRef(r.OrganisationID, r.OrganisationName),
		Game:        NamedRef{ID: r.GameID, Name: r.GameName}, Workshop: namedRef(r.WorkshopID, r.WorkshopName),
		Trigger: FeedbackTrigger(r.Trigger), SessionShared: r.SessionShared,
		CreatedAt: r.CreatedAt, ModifiedAt: r.ModifiedAt, MayDelete: r.MayDelete(),
	}
}

func feedbackQuestionViews(questions []core.FeedbackQuestion) []FeedbackQuestionView {
	views := make([]FeedbackQuestionView, len(questions))
	for i, q := range questions {
		views[i] = FeedbackQuestionView{ID: q.ID, Text: q.Text, Kind: FeedbackQuestionKind(q.Kind), Options: q.Options, Remember: q.Remember}
	}
	return views
}

func feedbackAnswerViews(answers []core.FeedbackAnswer) []FeedbackAnswerView {
	views := make([]FeedbackAnswerView, len(answers))
	for i, a := range answers {
		views[i] = FeedbackAnswerView{QuestionID: a.QuestionID, Question: a.Question, Kind: FeedbackQuestionKind(a.Kind), Values: a.Values}
	}
	return views
}
