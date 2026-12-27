// package: core / feedback forms
// type:    logic
// job:     the forms players give feedback with: an organisation's, or the site's
// limits:  which form applies to a session, and the responses (-> feedback.go)
package core

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"time"

	"cgl/core/internal/store"
	"cgl/db"
	"cgl/log"

	"github.com/google/uuid"
)

// A feedback form (#703) belongs to an organisation, shared by its head and
// staff, or to the site, shared by its admins. A workshop names one of its
// organisation's (UpdateWorkshop), the site one of its own
// (EditSiteSettings).

const (
	maxFeedbackFormName     = 150
	maxFeedbackQuestion     = 1000
	maxFeedbackOption       = 300
	defaultFeedbackTimerMin = 3
)

// FeedbackQuestionKind is how a question is answered.
type FeedbackQuestionKind string

const (
	FeedbackText     FeedbackQuestionKind = "text"     // in the player's own words
	FeedbackSingle   FeedbackQuestionKind = "single"   // one of its options
	FeedbackMultiple FeedbackQuestionKind = "multiple" // any of its options
)

// FeedbackQuestion is one question of a form, as it is stored.
type FeedbackQuestion struct {
	// ID stays when the form is edited, so a remembered answer finds its
	// question again.
	ID       uuid.UUID            `json:"id"`
	Text     string               `json:"text"`
	Kind     FeedbackQuestionKind `json:"kind"`
	Options  []string             `json:"options"`  // none for a text question
	Remember bool                 `json:"remember"` // the player's browser keeps the answer for the form's next session
}

// FeedbackForm is one form.
type FeedbackForm struct {
	ID               uuid.UUID
	OrganisationID   *uuid.UUID // nil: the site's
	OrganisationName *string
	Name             string
	Questions        []FeedbackQuestion
	TimerMinutes     int  // it opens by itself after this long in a session
	LeaveTrigger     bool // it opens when the player leaves the game
	ResponseCount    int  // the responses that go when it is deleted
	CreatedAt        time.Time
	ModifiedAt       time.Time

	mayEdit, mayDelete bool
}

// MayEdit says whether the caller may change it: {Edit, FeedbackForm}.
func (f *FeedbackForm) MayEdit() bool { return f.mayEdit }

// MayDelete says whether the caller may delete it: {Delete, FeedbackForm}.
func (f *FeedbackForm) MayDelete() bool { return f.mayDelete }

// ReadFeedbackForm opens one form: {Read, FeedbackForm}. Otherwise it does
// not exist for the caller (ErrNotFound).
func ReadFeedbackForm(ctx context.Context, id uuid.UUID) (*FeedbackForm, error) {
	forms, err := loadFeedbackForms(ctx, readFeedbackFormGates(ctx, id))
	if err != nil {
		return nil, err
	}
	if len(forms) == 0 {
		return nil, ErrNotFound
	}
	return forms[0], nil
}

func loadFeedbackForms(ctx context.Context, p db.V2FeedbackFormsParams) ([]*FeedbackForm, error) {
	rows, err := store.Queries().V2FeedbackForms(ctx, p)
	if err != nil {
		return nil, err
	}
	forms := make([]*FeedbackForm, len(rows))
	for i, r := range rows {
		questions, err := feedbackQuestionsOf(r.Questions)
		if err != nil {
			return nil, err
		}
		forms[i] = &FeedbackForm{
			ID: r.ID, OrganisationID: ptrUUID(r.InstitutionID), OrganisationName: nullString(r.OrganisationName),
			Name: r.Name, Questions: questions, TimerMinutes: int(r.TimerMinutes), LeaveTrigger: r.LeaveTrigger,
			ResponseCount: int(r.ResponseCount), CreatedAt: r.CreatedAt, ModifiedAt: r.ModifiedAt,
			mayEdit: r.MayEdit, mayDelete: r.MayDelete,
		}
	}
	return forms, nil
}

// FeedbackForms is the list of the forms the caller may list: {List,
// FeedbackForm}. The filter "site" keeps the site's own.
var FeedbackForms Lister[*FeedbackForm] = feedbackForms{}

type feedbackForms struct{}

func (feedbackForms) Spec() ListSpec {
	return ListSpec{
		Filters:     []string{"site"},
		Sorts:       []string{"name", "createdAt", "modifiedAt", "responseCount"},
		DefaultSort: "name",
		DefaultDir:  "asc",
	}
}

func (feedbackForms) Query(ctx context.Context, q ListQuery) (Page[*FeedbackForm], error) {
	all, err := loadFeedbackForms(ctx, listFeedbackFormsGates(ctx))
	if err != nil {
		return Page[*FeedbackForm]{}, err
	}
	return pageItems(all, q, itemRules[*FeedbackForm]{
		search: func(f *FeedbackForm) []string { return []string{f.Name, deref(f.OrganisationName)} },
		filter: func(string) func(*FeedbackForm) bool {
			return func(f *FeedbackForm) bool { return f.OrganisationID == nil }
		},
		sorts: map[string]func(a, b *FeedbackForm) int{
			"name":          byText(func(f *FeedbackForm) string { return f.Name }),
			"createdAt":     byValue(func(f *FeedbackForm) int64 { return f.CreatedAt.UnixNano() }),
			"modifiedAt":    byValue(func(f *FeedbackForm) int64 { return f.ModifiedAt.UnixNano() }),
			"responseCount": byValue(func(f *FeedbackForm) int { return f.ResponseCount }),
		},
	}), nil
}

// FeedbackFormDraft is a form as it is to be. A question with an ID is the
// one the form has already; one without is new.
type FeedbackFormDraft struct {
	Name         string
	Questions    []FeedbackQuestion
	TimerMinutes *int // nil: the default, 3
	LeaveTrigger bool
}

// CreateFeedbackForm creates a form: {Create, FeedbackForm}. A head's or
// staff's is their organisation's, an admin's the site's.
func CreateFeedbackForm(ctx context.Context, d FeedbackFormDraft) (*FeedbackForm, error) {
	org, may := newFeedbackFormOwner(ctx)
	if !may {
		return nil, forbidden("you may not create feedback forms")
	}
	timer, questions, err := d.check(nil)
	if err != nil {
		return nil, err
	}
	id, err := store.Queries().V2CreateFeedbackForm(ctx, db.V2CreateFeedbackFormParams{
		InstitutionID: nullUUID(org), Name: d.Name, Questions: questions, TimerMinutes: timer, LeaveTrigger: d.LeaveTrigger,
	})
	if err != nil {
		return nil, err
	}
	log.Info("feedback form created", "feedback_form_id", id, "institution_id", org, "by", account(ctx).UUID)
	return ReadFeedbackForm(ctx, id)
}

// UpdateFeedbackForm replaces what a form holds: {Edit, FeedbackForm}. The
// responses given keep the questions as they were worded.
func UpdateFeedbackForm(ctx context.Context, id uuid.UUID, d FeedbackFormDraft) (*FeedbackForm, error) {
	form, err := ReadFeedbackForm(ctx, id)
	if err != nil {
		return nil, err
	}
	if !form.MayEdit() {
		return nil, forbidden("you may not change this feedback form")
	}
	timer, questions, err := d.check(form.Questions)
	if err != nil {
		return nil, err
	}
	if err := store.Queries().V2UpdateFeedbackForm(ctx, db.V2UpdateFeedbackFormParams{
		ID: id, Name: d.Name, Questions: questions, TimerMinutes: timer, LeaveTrigger: d.LeaveTrigger,
	}); err != nil {
		return nil, err
	}
	return ReadFeedbackForm(ctx, id)
}

// DeleteFeedbackForm deletes a form with its responses: {Delete,
// FeedbackForm}. Whatever named it names none.
func DeleteFeedbackForm(ctx context.Context, id uuid.UUID) error {
	form, err := ReadFeedbackForm(ctx, id)
	if err != nil {
		return err
	}
	if !form.MayDelete() {
		return forbidden("you may not delete this feedback form")
	}
	if err := store.Queries().V2DeleteFeedbackForm(ctx, id); err != nil {
		return err
	}
	log.Info("feedback form deleted", "feedback_form_id", id, "responses", form.ResponseCount, "by", account(ctx).UUID)
	return nil
}

// check validates the draft, trimmed, over the questions the form has, and
// answers its timer and questions as stored.
func (d *FeedbackFormDraft) check(had []FeedbackQuestion) (int32, json.RawMessage, error) {
	if err := requireField("name", &d.Name, maxFeedbackFormName); err != nil {
		return 0, nil, err
	}
	timer := defaultFeedbackTimerMin
	if d.TimerMinutes != nil {
		timer = *d.TimerMinutes
	}
	if timer < 1 || timer > math.MaxInt32 {
		return 0, nil, refuse("the timer is whole minutes, 1 or more")
	}
	questions := make([]FeedbackQuestion, len(d.Questions))
	seen := map[uuid.UUID]bool{}
	for i, q := range d.Questions {
		if err := q.check(); err != nil {
			return 0, nil, err
		}
		switch {
		case q.ID == uuid.Nil:
			q.ID = uuid.New()
		case seen[q.ID] || !slices.ContainsFunc(had, func(h FeedbackQuestion) bool { return h.ID == q.ID }):
			return 0, nil, refuse("the form has no question %s to keep, or it is named twice", q.ID)
		}
		seen[q.ID] = true
		questions[i] = q
	}
	raw, err := json.Marshal(questions)
	return int32(timer), raw, err
}

// check validates one question and trims it: a choice has two options or
// more, each once.
func (q *FeedbackQuestion) check() error {
	if err := requireField("question", &q.Text, maxFeedbackQuestion); err != nil {
		return err
	}
	options := make([]string, 0, len(q.Options))
	for _, o := range q.Options {
		if err := requireField("option", &o, maxFeedbackOption); err != nil {
			return err
		}
		if slices.Contains(options, o) {
			return refuse("the option %q is there twice", o)
		}
		options = append(options, o)
	}
	q.Options = options
	switch q.Kind {
	case FeedbackText:
		if len(options) > 0 {
			return refuse("a text question has no options")
		}
	case FeedbackSingle, FeedbackMultiple:
		if len(options) < 2 {
			return refuse("a multiple choice question has at least two options")
		}
	default:
		return refuse("unknown question kind %q; known: text, single, multiple", q.Kind)
	}
	return nil
}

func feedbackQuestionsOf(raw json.RawMessage) ([]FeedbackQuestion, error) {
	questions := []FeedbackQuestion{}
	if len(raw) == 0 {
		return questions, nil
	}
	return questions, json.Unmarshal(raw, &questions)
}

// checkFeedbackFormOf refuses a form the caller may not read, or that is
// not organisation org's (nil: the site's).
func checkFeedbackFormOf(ctx context.Context, id uuid.UUID, org *uuid.UUID) error {
	form, err := ReadFeedbackForm(ctx, id)
	if err != nil {
		return err
	}
	if nullUUID(form.OrganisationID) != nullUUID(org) {
		if org == nil {
			return refuse("the site uses only forms of its own")
		}
		return refuse("a workshop uses only forms of its organisation")
	}
	return nil
}
