package engine

import (
	"context"
	"testing"
)

func fullForm() ReviewSpec {
	return ReviewSpec{
		Genre: GenreAdventure, Title: "Lighthouse", Description: "Keep the light burning through the storm.",
		Scenario: "The player keeps a lighthouse; the goal is to guide three ships home.", GameStart: "A storm rises.",
		ImageStyle: "watercolour",
	}
}

// An empty required field is the point, found without asking a model.
func TestAReviewNamesAMissingFieldWithoutACall(t *testing.T) {
	spec := fullForm()
	spec.Scenario = "  "
	review, err := ReviewGame(context.Background(), spec, MockOffer())
	if err != nil {
		t.Fatalf("ReviewGame: %v", err)
	}
	if review.Field != "scenario" || !review.Missing {
		t.Errorf("got %+v, want the missing scenario", review)
	}
	if len(review.Usage.ByNode) != 0 {
		t.Errorf("a missing field was billed: %+v", review.Usage)
	}
}

func TestAReviewOfAFullFormAsksTheModelForOnePoint(t *testing.T) {
	review, err := ReviewGame(context.Background(), fullForm(), MockOffer())
	if err != nil {
		t.Fatalf("ReviewGame: %v", err)
	}
	// The mock answers the first choice, which is nothing to fix.
	if review.Field != "" || review.Missing || review.Text == "" {
		t.Errorf("got %+v, want nothing to fix, said in a sentence", review)
	}
	if len(review.Usage.ByNode) != 1 || review.Usage.ByNode[0].Node != reviewNode {
		t.Errorf("billed %+v, want the one review call", review.Usage.ByNode)
	}
}

func TestAThemePickAsksTheModelOnceForAKnownTheme(t *testing.T) {
	form := fullForm()
	pick, err := PickTheme(context.Background(), ThemeSpec{
		Genre: form.Genre, Title: form.Title, Description: form.Description, Scenario: form.Scenario, ImageStyle: form.ImageStyle,
	}, MockOffer())
	if err != nil {
		t.Fatalf("PickTheme: %v", err)
	}
	if !knownTheme(pick.Theme) {
		t.Errorf("picked %q, want one of the themes", pick.Theme)
	}
	if len(pick.Usage.ByNode) != 1 || pick.Usage.ByNode[0].Node != themePickNode {
		t.Errorf("billed %+v, want the one theme call", pick.Usage.ByNode)
	}
}

// A game with nothing written yet has nothing to fit: the default, without a call.
func TestAThemePickForAnEmptyGameIsTheDefaultWithoutACall(t *testing.T) {
	pick, err := PickTheme(context.Background(), ThemeSpec{Genre: GenreAdventure}, MockOffer())
	if err != nil {
		t.Fatalf("PickTheme: %v", err)
	}
	if pick.Theme != "default" || len(pick.Usage.ByNode) != 0 {
		t.Errorf("got %+v, want the default, unbilled", pick)
	}
}
