package genre

import (
	"context"
	"strings"
	"testing"
	"time"
)

// The next prompt speaks of a last text that clearly missed the length wanted
// now, and only of such a one.
func TestAClearlyMissedLengthIsReviewed(t *testing.T) {
	said := func(count int) string { return strings.TrimSpace(strings.Repeat("word ", count)) }
	for name, c := range map[string]struct {
		text  Text
		last  string
		first bool
		want  string
	}{
		"too long":              {Text{Length: LengthShort}, said(57), false, "[Length] WARNING: your last text had 57 words, 27 too many. Write 15-30 words this time."},
		"too short":             {Text{Length: LengthLong}, said(48), false, "[Length] WARNING: your last text had 48 words, 52 too few. Write 100-140 words this time."},
		"near enough":           {Text{Length: LengthShort}, said(34), false, ""},
		"an opening's own":      {Text{}, said(85), true, ""},
		"an opening, shortened": {Text{Length: LengthShort}, said(133), true, "[Length] WARNING: your last text had 133 words, 103 too many. Write 15-30 words this time."},
		"no words to count":     {Text{Length: LengthLong}, "霧が石畳の通りを流れていく。", false, ""},
	} {
		if got := narration(told(t, c.text)["adventure"].Prompts).Review(c.last, c.first); got != c.want {
			t.Errorf("%s: the review is %q, want %q", name, got, c.want)
		}
	}
	if narration(Prompts{PromptExpand: "Tell it in rhyme."}).Review != nil {
		t.Error("a prompt that asks for no length has a review")
	}
}

// The review ends the narration's message on the turn after the miss.
func TestTheReviewGoesWithTheNextNarration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	story := &threadLog{}
	w := adventure(t, AdventureConfig{Thread: story, Text: Text{Length: LengthLong}})
	text := utterances(streamOf(w, "text"))
	w.Graph.Start(ctx)
	receiveLine(t, text, "the opening's prose")
	w.Say("I walk on")
	receiveLine(t, text, "a turn's prose")

	turns := story.seen()
	last := turns[len(turns)-1]
	if !last.Directive || !strings.Contains(last.Input, "too few. Write 100-140 words this time.") {
		t.Errorf("after the mock's short opening the narration asks\n%s", last.Input)
	}
}
