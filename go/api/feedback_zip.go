// package: api / schemaf endpoints
// type:    logic
// job:     serves feedback responses as a zip: a file per response, the shared sessions, and all of them as one table
// limits:  which responses is the core's (core/feedback.go); a transcript's and a log's text is the engine's
package api

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"cgl/core"

	schemafapi "github.com/flocko-motion/schemaf/api"
	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

// GetFeedbackResponsesZipEndpoint downloads feedback responses as a zip, debug
// snapshots among them.
//
// It takes the list's filter and search as query parameters and holds every
// response the list shows for them: <id>.yaml each, <id>.transcript.txt and
// <id>.log.txt where the session was shared, responses.csv with all of them
// as one table, and README.txt, which explains the files. <id> is the
// response's id.
type GetFeedbackResponsesZipEndpoint struct{}

func (GetFeedbackResponsesZipEndpoint) Method() string             { return "GET" }
func (GetFeedbackResponsesZipEndpoint) Path() string               { return "/api/feedback/responses/zip" }
func (GetFeedbackResponsesZipEndpoint) Auth() schemafapi.AuthLevel { return schemafapi.AuthRequired }
func (GetFeedbackResponsesZipEndpoint) HandleRaw(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	body, err := feedbackZipOf(r.Context(), core.ListQuery{Filter: query["filter"], Search: query.Get("search")})
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="feedback.zip"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, err = w.Write(body)
	return err
}

// feedbackZipOf packs the responses a query lists. It is built whole before
// the first byte, so a failure is still an error answer; one response's texts
// are read at a time, as a log can be long.
func feedbackZipOf(ctx context.Context, q core.ListQuery) ([]byte, error) {
	page, err := core.List(ctx, core.FeedbackResponses, q)
	if err != nil {
		return nil, err
	}
	forms, err := core.List(ctx, core.FeedbackForms, core.ListQuery{})
	if err != nil {
		return nil, err
	}
	z := newFeedbackZip(forms.Items)
	for _, listed := range page.Items {
		response, err := core.ReadFeedbackResponse(ctx, listed.ID)
		if errors.Is(err, core.ErrNotFound) {
			continue // deleted meanwhile
		}
		if err != nil {
			return nil, err
		}
		if err := z.add(response); err != nil {
			return nil, err
		}
	}
	return z.finish()
}

// The files of the zip that are no single response's.
const (
	feedbackReadme = "README.txt"
	feedbackTable  = "responses.csv"
)

// seeReadme is how every file but the table points to the explanation.
const seeReadme = "See " + feedbackReadme + " for what this file is and which others belong to it."

const feedbackReadmeText = `ChatGameLab feedback

This archive holds the feedback players gave in their game sessions, one
response per session, and the debug snapshots they created of a session to
report a problem, one per session as well.

FILES

<id>.yaml            One response: the answers, each with its question as it
                     was worded when it was answered, and what it is about:
                     form, game, workshop, trigger and time.
<id>.transcript.txt  What the player saw in the session, in order.
<id>.log.txt         Everything that happened in the session, step by step,
                     for debugging.
responses.csv        All the YAML files as one table.

The transcript and the log exist only where the player agreed to share the
session. A debug snapshot always has both; it answers no form, so it has no
form and no answers.

FILE NAMES

<id> is the response's id. Files with the same id belong to the same session.
The id is a hash of the session's id: it tells sessions apart, but it is not
the session's id and does not open the session.

A debug snapshot's id is its own, the one the player sent with their report.
Its transcript and log name the hash of the session's id, which is the id of
the session's feedback, if there is any.

FIELDS

The YAML files and the table name the same things:

  session         the id in the file names
  form            the feedback form (id and name); none for a debug snapshot
  game            the game played (id and title)
  workshop        the workshop it was played in (id and name), if any
  trigger         what opened the form: button (the player), timer, or
                  leaving (the player left the game); or snapshot, for a
                  debug snapshot
  given           when the response was first saved (UTC)
  changed         when it was last saved (UTC)
  session shared  whether the player shared the session

RESPONSES.CSV

UTF-8 (with a byte order mark, for spreadsheets), separated by commas, one
row per response. The columns are the fields
above, then one for every question answered in any of the responses, headed by
the question. A form can change while a survey runs: a question that was
reworded has a column for each wording. Where different questions are worded
alike, the later columns are numbered: "Why?", "Why? (2)".

An empty cell means the question was not answered, or was not asked. Several
chosen options stand in one cell, separated by "; ". A text that a spreadsheet
would take for a formula, because it begins with = + - or @, has a ' in front;
the YAML file has it as it was written.
`

// feedbackZip is a zip of responses being packed.
type feedbackZip struct {
	buf bytes.Buffer
	zw  *zip.Writer
	// place is where a question stands in its form now, for the table's order.
	place map[uuid.UUID]int
	rows  []*core.FeedbackResponseTexts // without the shared sessions
}

// newFeedbackZip starts a zip; the forms order the table's questions.
func newFeedbackZip(forms []*core.FeedbackForm) *feedbackZip {
	z := &feedbackZip{place: map[uuid.UUID]int{}}
	z.zw = zip.NewWriter(&z.buf)
	for _, form := range forms {
		for i, q := range form.Questions {
			z.place[q.ID] = i
		}
	}
	return z
}

// add packs one response's files.
func (z *feedbackZip) add(r *core.FeedbackResponseTexts) error {
	text, err := feedbackYAML(r)
	if err != nil {
		return err
	}
	if err := z.write(r.ID.String()+".yaml", r.ModifiedAt, text); err != nil {
		return err
	}
	if s := r.Shared; s != nil {
		// Their own header, the engine's, names what they are and the id.
		if err := z.write(r.ID.String()+".transcript.txt", r.ModifiedAt, seeReadme+"\n\n"+s.Transcript); err != nil {
			return err
		}
		if err := z.write(r.ID.String()+".log.txt", r.ModifiedAt, seeReadme+"\n\n"+s.Log); err != nil {
			return err
		}
	}
	z.rows = append(z.rows, &core.FeedbackResponseTexts{FeedbackResponse: r.FeedbackResponse, Answers: r.Answers})
	return nil
}

// finish adds what is about all of them, and answers the zip.
func (z *feedbackZip) finish() ([]byte, error) {
	table, err := feedbackCSV(z.rows, z.place)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if err := z.write(feedbackTable, now, table); err != nil {
		return nil, err
	}
	if err := z.write(feedbackReadme, now, feedbackReadmeText); err != nil {
		return nil, err
	}
	if err := z.zw.Close(); err != nil {
		return nil, err
	}
	return z.buf.Bytes(), nil
}

func (z *feedbackZip) write(name string, at time.Time, text string) error {
	f, err := z.zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: at.UTC()})
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(text))
	return err
}

// feedbackFile is a response's YAML file.
type feedbackFile struct {
	Session       string               `yaml:"session"`
	Form          *feedbackFileRef     `yaml:"form,omitempty"`
	Game          feedbackFileGame     `yaml:"game"`
	Workshop      *feedbackFileRef     `yaml:"workshop,omitempty"`
	Trigger       string               `yaml:"trigger"`
	Given         string               `yaml:"given"`
	Changed       string               `yaml:"changed"`
	SessionShared bool                 `yaml:"session shared"`
	Answers       []feedbackFileAnswer `yaml:"answers"`
}

type feedbackFileRef struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

type feedbackFileGame struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
}

// feedbackFileAnswer is a question and its answer: a list where the question
// takes several.
type feedbackFileAnswer struct {
	Question string `yaml:"question"`
	Answer   any    `yaml:"answer"`
}

func feedbackYAML(r *core.FeedbackResponseTexts) (string, error) {
	file := feedbackFile{
		Session: r.ID.String(),
		Form:    feedbackFileRefOf(r.FormID, r.FormName), Workshop: feedbackFileRefOf(r.WorkshopID, r.WorkshopName),
		Game:    feedbackFileGame{ID: r.GameID.String(), Title: r.GameName},
		Trigger: string(r.Trigger), Given: feedbackTime(r.CreatedAt), Changed: feedbackTime(r.ModifiedAt),
		SessionShared: r.SessionShared, Answers: []feedbackFileAnswer{},
	}
	for _, a := range r.Answers {
		answer := feedbackFileAnswer{Question: a.Question, Answer: a.Values}
		if a.Kind != core.FeedbackMultiple {
			answer.Answer = strings.Join(a.Values, "\n")
		}
		file.Answers = append(file.Answers, answer)
	}
	text, err := yaml.Marshal(file)
	if err != nil {
		return "", err
	}
	head := "feedback response\n# Session"
	if r.IsSnapshot() {
		head = "debug snapshot\n# Snapshot"
	}
	return fmt.Sprintf("# ChatGameLab %s: %s\n# %s\n\n%s", head, r.ID, seeReadme, text), nil
}

// feedbackFileRefOf names a form or workshop; nil: there is none.
func feedbackFileRefOf(id *uuid.UUID, name *string) *feedbackFileRef {
	if id == nil {
		return nil
	}
	return &feedbackFileRef{ID: id.String(), Name: opt(name)}
}

func feedbackTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// feedbackColumns are the table's columns before the questions.
var feedbackColumns = []string{
	"session", "form id", "form", "game id", "game", "workshop id", "workshop", "trigger", "given", "changed", "session shared",
}

// askedQuestion is a question as it was worded: a reworded one is another.
type askedQuestion struct {
	id   uuid.UUID
	text string
}

// feedbackCSV is the responses as one table. It starts with the mark that has
// a spreadsheet read it as UTF-8.
func feedbackCSV(responses []*core.FeedbackResponseTexts, place map[uuid.UUID]int) (string, error) {
	questions := askedQuestions(responses, place)
	var b strings.Builder
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	if err := w.Write(append(slices.Clone(feedbackColumns), questionHeads(questions)...)); err != nil {
		return "", err
	}
	for _, r := range responses {
		row := []string{
			r.ID.String(), idCell(r.FormID), plainCell(opt(r.FormName)), r.GameID.String(), plainCell(r.GameName),
			idCell(r.WorkshopID), plainCell(opt(r.WorkshopName)), string(r.Trigger),
			feedbackTime(r.CreatedAt), feedbackTime(r.ModifiedAt), strconv.FormatBool(r.SessionShared),
		}
		answers := map[askedQuestion]string{}
		for _, a := range r.Answers {
			answers[askedQuestion{a.QuestionID, a.Question}] = strings.Join(a.Values, "; ")
		}
		for _, q := range questions {
			row = append(row, plainCell(answers[q]))
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	return b.String(), w.Error()
}

// askedQuestions are the questions answered in any response: form by form, in
// the form's order now, what it no longer asks last, and the wordings of one
// question side by side.
func askedQuestions(responses []*core.FeedbackResponseTexts, place map[uuid.UUID]int) []askedQuestion {
	type found struct {
		askedQuestion
		form, place, first int
	}
	forms := map[uuid.UUID]int{}
	firsts := map[uuid.UUID]int{} // when a question was first met, in any wording
	seen := map[askedQuestion]bool{}
	var all []found
	for _, r := range responses {
		if r.IsSnapshot() {
			continue // a debug snapshot answers nothing
		}
		form := *r.FormID
		if _, known := forms[form]; !known {
			forms[form] = len(forms)
		}
		for _, a := range r.Answers {
			q := askedQuestion{a.QuestionID, a.Question}
			if seen[q] {
				continue
			}
			seen[q] = true
			if _, known := firsts[q.id]; !known {
				firsts[q.id] = len(firsts)
			}
			at, asked := place[q.id]
			if !asked {
				at = len(place)
			}
			all = append(all, found{q, forms[form], at, firsts[q.id]})
		}
	}
	slices.SortStableFunc(all, func(a, b found) int {
		return cmp.Or(cmp.Compare(a.form, b.form), cmp.Compare(a.place, b.place), cmp.Compare(a.first, b.first))
	})
	questions := make([]askedQuestion, len(all))
	for i, f := range all {
		questions[i] = f.askedQuestion
	}
	return questions
}

// questionHeads are the questions' column heads, each one of its own.
func questionHeads(questions []askedQuestion) []string {
	taken := map[string]bool{}
	for _, c := range feedbackColumns {
		taken[c] = true
	}
	heads := make([]string, len(questions))
	for i, q := range questions {
		text := plainCell(q.text)
		head := text
		for n := 2; taken[head]; n++ {
			head = fmt.Sprintf("%s (%d)", text, n)
		}
		taken[head] = true
		heads[i] = head
	}
	return heads
}

// idCell is an id in the table; empty: there is none.
func idCell(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

// plainCell keeps a spreadsheet from running a text as a formula: anyone who
// plays can write one into an answer.
func plainCell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}
