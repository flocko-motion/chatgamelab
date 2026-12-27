package api

import (
	"encoding/csv"
	"slices"
	"strings"
	"testing"
	"time"

	"cgl/core"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

func answered(form uuid.UUID, answers ...core.FeedbackAnswer) *core.FeedbackResponseTexts {
	name := "Umfrage"
	at := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	return &core.FeedbackResponseTexts{
		FeedbackResponse: core.FeedbackResponse{ID: uuid.New(), FormID: &form, FormName: &name, GameID: uuid.New(),
			GameName: "Lighthouse", Trigger: core.FeedbackByTimer, CreatedAt: at, ModifiedAt: at},
		Answers: answers,
	}
}

func answer(id uuid.UUID, question string, values ...string) core.FeedbackAnswer {
	kind := core.FeedbackText
	if len(values) > 1 {
		kind = core.FeedbackMultiple
	}
	return core.FeedbackAnswer{QuestionID: id, Question: question, Kind: kind, Values: values}
}

func zipped(t *testing.T, forms []*core.FeedbackForm, responses ...*core.FeedbackResponseTexts) map[string][]byte {
	t.Helper()
	z := newFeedbackZip(forms)
	for _, r := range responses {
		if err := z.add(r); err != nil {
			t.Fatal(err)
		}
	}
	body, err := z.finish()
	if err != nil {
		t.Fatal(err)
	}
	files, _ := unzip(t, body)
	return files
}

func table(t *testing.T, files map[string][]byte) [][]string {
	t.Helper()
	text, marked := strings.CutPrefix(string(files[feedbackTable]), "\uFEFF")
	if !marked {
		t.Error("the table has no mark for UTF-8")
	}
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// Transcript and log are there only for a shared session, and every file but
// the table points to the README.
func TestFeedbackZipFiles(t *testing.T) {
	alone, shared := answered(uuid.New()), answered(uuid.New())
	shared.SessionShared = true
	shared.Shared = &core.SharedSession{Transcript: "ChatGameLab transcript\n", Log: "ChatGameLab log\n"}
	files := zipped(t, nil, alone, shared)

	want := []string{alone.ID.String() + ".yaml", shared.ID.String() + ".yaml", shared.ID.String() + ".transcript.txt",
		shared.ID.String() + ".log.txt", feedbackTable, feedbackReadme}
	if len(files) != len(want) {
		t.Errorf("%d files, want %d", len(files), len(want))
	}
	for _, name := range want {
		text, there := files[name]
		if !there {
			t.Errorf("no %s", name)
			continue
		}
		head := strings.Join(strings.SplitN(string(text), "\n", 6)[:min(5, strings.Count(string(text), "\n"))], "\n")
		if name != feedbackTable && name != feedbackReadme && !strings.Contains(head, feedbackReadme) {
			t.Errorf("%s does not point to the README: %q", name, head)
		}
	}
}

// A debug snapshot has a response's files, without a form and answers.
func TestFeedbackZipHoldsADebugSnapshot(t *testing.T) {
	snapshot := answered(uuid.New())
	snapshot.FormID, snapshot.FormName, snapshot.Trigger = nil, nil, core.FeedbackSnapshot
	snapshot.Shared = &core.SharedSession{Transcript: "ChatGameLab transcript\n", Log: "ChatGameLab log\n"}
	form, why := uuid.New(), uuid.New()
	files := zipped(t, nil, snapshot, answered(form, answer(why, "Warum?", "so")))

	id := snapshot.ID.String()
	text := string(files[id+".yaml"])
	if !strings.HasPrefix(text, "# ChatGameLab debug snapshot\n# Snapshot: "+id+"\n") {
		t.Errorf("header: %s", text)
	}
	if strings.Contains(text, "form:") || !strings.Contains(text, "trigger: snapshot") {
		t.Errorf("a snapshot has no form: %s", text)
	}
	for _, name := range []string{id + ".transcript.txt", id + ".log.txt"} {
		if len(files[name]) == 0 {
			t.Errorf("no %s", name)
		}
	}
	rows := table(t, files)
	row := map[string]string{}
	for i, head := range rows[0] {
		row[head] = rows[1][i]
	}
	if row["session"] != id || row["trigger"] != "snapshot" || row["form id"] != "" || row["form"] != "" || row["Warum?"] != "" {
		t.Errorf("row %v", row)
	}
}

func TestFeedbackYAMLReadsBack(t *testing.T) {
	r := answered(uuid.New(), answer(uuid.New(), "Wie: war es?", "# Gut\nund \"lang\""), answer(uuid.New(), "Was?", "Bilder", "Ton"))
	text, err := feedbackYAML(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "# ChatGameLab feedback response\n# Session: "+r.ID.String()+"\n# ") {
		t.Errorf("header: %s", text)
	}
	var back feedbackFile
	if err := yaml.Unmarshal([]byte(text), &back); err != nil {
		t.Fatal(err)
	}
	if back.Answers[0].Question != "Wie: war es?" || back.Answers[0].Answer != "# Gut\nund \"lang\"" {
		t.Errorf("answer %+v", back.Answers[0])
	}
	if several, ok := back.Answers[1].Answer.([]any); !ok || len(several) != 2 {
		t.Errorf("several options %+v", back.Answers[1])
	}
}

// The table has a column for every question of any response, in the form's
// order; a reworded one has a column for each wording, beside each other.
func TestFeedbackTableHasEveryQuestion(t *testing.T) {
	form, how, why, gone := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	forms := []*core.FeedbackForm{{ID: form, Questions: []core.FeedbackQuestion{{ID: how}, {ID: why}}}}
	rows := table(t, zipped(t, forms,
		answered(form, answer(gone, "Früher?", "ja"), answer(why, "Warum?", "Spaß", "Neugier")),
		answered(form, answer(how, "Wie war es?", "=1+1")),
		answered(form, answer(how, "Wie fandest du es?", "gut"), answer(why, "Warum?", "so"))))

	n := len(feedbackColumns)
	if want := []string{"Wie war es?", "Wie fandest du es?", "Warum?", "Früher?"}; !slices.Equal(rows[0][n:], want) {
		t.Errorf("columns %q, want %q", rows[0][n:], want)
	}
	for i, want := range [][]string{{"", "", "Spaß; Neugier", "ja"}, {"'=1+1", "", "", ""}, {"", "gut", "so", ""}} {
		if !slices.Equal(rows[i+1][n:], want) {
			t.Errorf("row %d: %q, want %q", i, rows[i+1][n:], want)
		}
	}
}

func TestFeedbackTableTellsQuestionsWordedAlikeApart(t *testing.T) {
	form := uuid.New()
	rows := table(t, zipped(t, nil, answered(form, answer(uuid.New(), "Warum?", "a"), answer(uuid.New(), "Warum?", "b"), answer(uuid.New(), "game", "c"))))
	if want := []string{"Warum?", "Warum? (2)", "game (2)"}; !slices.Equal(rows[0][len(feedbackColumns):], want) {
		t.Errorf("columns %q, want %q", rows[0][len(feedbackColumns):], want)
	}
}
