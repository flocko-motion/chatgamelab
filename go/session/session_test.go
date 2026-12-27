package session

import (
	"slices"
	"testing"

	"cgl/core"
	"engine"

	"github.com/google/uuid"
)

func TestGameSpec(t *testing.T) {
	theme := "noir"
	rule := "Keep it gentle."
	game := &gameFacts{
		ID:           uuid.MustParse("7b1f3c52-0d0e-4b0e-9a53-2f6f0f1f9d11"),
		Genre:        "npc",
		Name:         "Bridge",
		Description:  "Talk your way past a troll.",
		Scenario:     "A troll guards a bridge.",
		GameStart:    "Greet the traveller.",
		ImageStyle:   "woodcut",
		Theme:        &theme,
		StatusFields: `[{"name":"Mood","value":"grumpy"}]`,
		Voices:       map[string]string{"character": "female"},
	}
	spec := gameSpec(game, "de", Rule{Text: &rule})
	if spec.GameID != "7b1f3c52-0d0e-4b0e-9a53-2f6f0f1f9d11" {
		t.Errorf("the spec names game %q", spec.GameID)
	}
	want := engine.SessionSpec{
		Genre: engine.GenreNPC, Title: "Bridge", Scenario: "A troll guards a bridge.",
		InitPrompt: "Greet the traveller.", ImageStyle: "woodcut", Theme: "noir", Language: "de",
		Guardrail: rule, Status: map[string]string{"Mood": "grumpy"},
	}
	if spec.Genre != want.Genre || spec.Title != want.Title || spec.Scenario != want.Scenario ||
		spec.InitPrompt != want.InitPrompt || spec.ImageStyle != want.ImageStyle || spec.Theme != want.Theme ||
		spec.Language != want.Language || spec.Guardrail != want.Guardrail || spec.Status["Mood"] != "grumpy" ||
		spec.Description != "Talk your way past a troll." || spec.Voices["character"] != engine.VoiceFemale {
		t.Errorf("spec %+v, want %+v", spec, want)
	}
}

func TestPlayerLanguage(t *testing.T) {
	cases := []struct{ profile, requested, want string }{
		{"fr", "de", "fr"},
		{"", "de", "de"},
		{"", "", "en"},
	}
	for _, c := range cases {
		if got := playerLanguage(c.profile, c.requested); got != c.want {
			t.Errorf("playerLanguage(%q, %q) = %q, want %q", c.profile, c.requested, got, c.want)
		}
	}
}

func payerOffer(id string) core.PayerOffer {
	offer := engine.MockOffer()
	offer.ID = id
	return core.PayerOffer{Payer: core.Payer{KeyName: id + " key", Source: "workshop"}, Offer: offer}
}

// The offer a session runs on names the key that pays, for the session's log.
func TestTheOfferNamesItsKey(t *testing.T) {
	if got := offerOf(payerOffer("a")).KeyName; got != "a key" {
		t.Errorf("the offer names the key %q", got)
	}
}

func offerIDs(offers []core.PayerOffer) []string {
	var out []string
	for _, o := range offers {
		out = append(out, o.Offer.ID)
	}
	return out
}

// The key the player wishes to pay is tried first; the others follow in the
// payer order, so a wished key that cannot pay gives way to the next.
func TestTheWishedKeyIsTriedFirst(t *testing.T) {
	offers := []core.PayerOffer{payerOffer("a"), payerOffer("b"), payerOffer("c")}
	for _, tc := range []struct {
		wish string
		want []string
	}{
		{"", []string{"a", "b", "c"}},
		{"c", []string{"c", "a", "b"}},
		{"gone", []string{"a", "b", "c"}},
	} {
		if got := offerIDs(wishedFirst(offers, tc.wish)); !slices.Equal(got, tc.want) {
			t.Errorf("wish %q: order %v, want %v", tc.wish, got, tc.want)
		}
	}
	if got := offerIDs(offers); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("the payer order changed to %v", got)
	}
}

// The start panel lists each key that can pay with what it allows, the
// first as the default.
func TestPlayOffersListTheKeysThatCanPay(t *testing.T) {
	got := playOffers(engine.GenreNPC, []core.PayerOffer{payerOffer("a"), payerOffer("b")}, nil)
	if len(got) != 2 || got[0].Option.Offer != "a" || got[0].KeyName != "a key" || got[0].Source != "workshop" {
		t.Fatalf("offers %+v", got)
	}
	if len(got[0].Option.Halves) != 2 || len(got[0].Option.Tiers) != 3 {
		t.Errorf("offer a described as %+v", got[0].Option)
	}
}
