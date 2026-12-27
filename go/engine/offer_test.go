package engine

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"engine/internal/ports"
)

// both allows pictures and narration.
var both = Toggles{Images: true, AudioOut: true}

// mockAdventureOffer allows low and medium with pictures and narration, and
// defaults to medium with pictures only.
func mockAdventureOffer() Offer {
	return Offer{
		Platform: PlatformMock,
		ID:       "share-a",
		Caveats: Caveats{
			Allow:   map[Tier]Toggles{TierLow: both, TierMedium: both},
			Default: Choice{Tier: TierMedium, Toggles: Toggles{Images: true}},
		},
	}
}

// game is a spec and the live offers it runs on, as a platform hands them over.
type game struct {
	spec   SessionSpec
	offers []Offer
}

func (g game) opening() settlement { return g.spec.opening(g.offers) }

func check(g game) []Issue { return Validate(g.spec, g.offers) }

func adventure(offers ...Offer) game {
	return game{spec: SessionSpec{Subgenre: SubgenreAdventureRounds}, offers: offers}
}

func launchOrFail(t *testing.T, spec game) *Session {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	s, err := Launch(ctx, spec.spec, spec.offers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// eventually polls, for what arrives on the graph's own goroutines.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func spent(s *Session, node string) UsageRecord {
	for _, record := range s.Usage().ByNode {
		if record.Node == node {
			return record
		}
	}
	return UsageRecord{}
}

// --- How a session starts ---

// A session never waits for a choice: it starts on its default.
func TestASessionStartsAtOnceOnTheDefault(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	settled := s.Snapshot().Settled
	if settled == nil {
		t.Fatal("the session did not settle")
	}
	if got := settled.Choice; got.Tier != TierMedium || got.Toggles != (Toggles{Images: true}) {
		t.Errorf("settled %+v, want the default", got)
	}
}

// With several offers and no wish, the first that can run the game pays.
func TestSeveralOffersStartOnTheFirstThatRunsTheGame(t *testing.T) {
	text := mockAdventureOffer()
	text.Caveats = Caveats{Allow: map[Tier]Toggles{TierLow: {}}, Default: Choice{Tier: TierLow}}
	s := launchOrFail(t, game{spec: SessionSpec{Subgenre: SubgenreNPCLive}, offers: []Offer{text, MockOffer()}})
	if settled := s.Snapshot().Settled; settled == nil || settled.Offer != "mock" {
		t.Fatalf("settled = %+v, want the offer that runs npc-live", settled)
	}
}

// A default the genre cannot run on gives way to the closest tier it can,
// with what it needs switched on.
func TestTheDefaultIsFittedToTheGenresNeeds(t *testing.T) {
	offer := MockOffer()
	offer.Caveats = Caveats{
		Allow:   map[Tier]Toggles{TierLow: {}, TierMedium: {AudioLive: true}},
		Default: Choice{Tier: TierLow},
	}
	s := launchOrFail(t, game{spec: SessionSpec{Subgenre: SubgenreNPCLive}, offers: []Offer{offer}})
	if got := s.Snapshot().Settled.Choice; got != (Choice{Tier: TierMedium, Toggles: Toggles{AudioLive: true}}) {
		t.Errorf("settled %+v, want medium with audio-live", got)
	}
}

// A wish starts from the offer's default and changes only what it names:
// a tier, images, sound.
func TestAWishChangesOnlyWhatItNames(t *testing.T) {
	offer := mockAdventureOffer()
	low, on, off := TierLow, true, false
	for name, tc := range map[string]struct {
		wish Wish
		want Choice
	}{
		"nothing":    {Wish{}, Choice{Tier: TierMedium, Toggles: Toggles{Images: true}}},
		"tier":       {Wish{Tier: &low}, Choice{Tier: TierLow, Toggles: both}},
		"images off": {Wish{Images: &off}, Choice{Tier: TierMedium}},
		"sound on":   {Wish{Sound: &on}, Choice{Tier: TierMedium, Toggles: Toggles{Images: true, AudioOut: true}}},
	} {
		t.Run(name, func(t *testing.T) {
			pref := tc.wish.Preference(offer)
			if pref.Platform != PlatformMock || pref.Offer != "share-a" || pref.Choice != tc.want {
				t.Errorf("preference %+v, want %+v on share-a", pref, tc.want)
			}
		})
	}
}

// A tier wished for brings what that tier allows, as the default does at
// its own; what the wish names still holds.
func TestAWishedTierBringsItsFeatures(t *testing.T) {
	offer := mockAdventureOffer()
	offer.Caveats.Default = Choice{Tier: TierLow}
	medium, off := TierMedium, false
	if got := (Wish{Tier: &medium}).Preference(offer).Choice; got != (Choice{Tier: TierMedium, Toggles: both}) {
		t.Errorf("medium wished: %+v, want medium with everything it allows", got)
	}
	if got := (Wish{Tier: &medium, Images: &off}).Preference(offer).Choice; got != (Choice{Tier: TierMedium, Toggles: Toggles{AudioOut: true}}) {
		t.Errorf("medium without pictures: %+v", got)
	}
}

// A wish beyond what the offer allows is fitted to the closest allowed,
// without an error: a tier above it, sound it does not allow at that tier.
func TestAWishIsFittedToTheLimits(t *testing.T) {
	offer := mockAdventureOffer()
	high, on := TierHigh, true
	spec := adventure(offer)
	pref := Wish{Tier: &high, Sound: &on}.Preference(offer)
	spec.spec.Preference = &pref
	if issues := check(spec); hasError(issues) {
		t.Fatalf("issues = %v, want the wish fitted, not refused", issues)
	}
	s := launchOrFail(t, spec)
	if got := s.Snapshot().Settled.Choice; got != (Choice{Tier: TierMedium, Toggles: both}) {
		t.Errorf("settled %+v, want medium with pictures and narration", got)
	}
}

// A wish never stops the game: what the genre needs stays on.
func TestAWishKeepsWhatTheGenreNeeds(t *testing.T) {
	off := false
	offer := MockOffer()
	pref := Wish{Sound: &off}.Preference(offer)
	spec := game{spec: SessionSpec{Subgenre: SubgenreNPCLive, Preference: &pref}, offers: []Offer{offer}}
	s := launchOrFail(t, spec)
	if !s.Snapshot().Settled.Choice.Toggles.AudioLive {
		t.Error("audio-live went off, which npc-live needs")
	}
}

// An offer that cannot run the genre is not listed.
func TestOptionsLeaveOutOffersThatCannotRunTheGenre(t *testing.T) {
	text := mockAdventureOffer()
	text.Caveats = Caveats{
		Allow:   map[Tier]Toggles{TierLow: {}},
		Default: Choice{Tier: TierLow},
	}
	spec := game{spec: SessionSpec{Subgenre: SubgenreNPCLive}, offers: []Offer{text, MockOffer()}}
	s := launchOrFail(t, spec)
	options := s.Options()
	if len(options.Offers) != 1 || options.Offers[0].Offer != "mock" {
		t.Errorf("options = %+v, want only the offer that runs npc-live", options.Offers)
	}
}

// The options carry labels and allowances, models as a detail.
func TestOptionsDescribeEachOffer(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	offer := s.Options().Offers[0]
	if offer.Name != "Mock" || len(offer.Tiers) != 2 {
		t.Fatalf("offer = %+v", offer)
	}
	low := offer.Tiers[0]
	if low.Tier != TierLow || low.Toggles != both || low.Models[ModelImage] == "" {
		t.Errorf("low = %+v", low)
	}
}

// --- Toggles during play ---

// Pictures off stops new pictures and their billing; pictures already made stay.
func TestImagesOffStopsNewPicturesAndTheirBilling(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	// The opening makes the first picture, before the player acts.
	eventually(t, "the opening's picture", func() bool { return spent(s, "image").Images == 1 })
	eventually(t, "the opening's prose", func() bool { return spent(s, "expand").OutputTokens > 0 })
	firstTurn := spent(s, "expand").OutputTokens

	if err := s.SetToggle(ToggleImages, false); err != nil {
		t.Fatal(err)
	}
	if err := s.Say("I look around"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the second turn", func() bool { return spent(s, "expand").OutputTokens > firstTurn })
	time.Sleep(50 * time.Millisecond)
	if got := spent(s, "image").Images; got != 1 {
		t.Errorf("pictures billed = %d, want only the one made before images went off", got)
	}
	if n := countHistory(s, "image"); n != 1 {
		t.Errorf("history holds %d pictures, want the one already made", n)
	}
	if pref := s.Preference(); pref.Toggles.Images {
		t.Error("the preference still has images on")
	}
}

func TestToggleOnNeedsTheOffersAllowance(t *testing.T) {
	narrow := mockAdventureOffer()
	narrow.Caveats.Allow = map[Tier]Toggles{TierMedium: {Images: true}}
	s := launchOrFail(t, adventure(narrow))
	if err := s.SetToggle(ToggleAudioOut, true); err == nil {
		t.Error("narration went on though the offer does not allow it")
	}
	if err := s.SetToggle(ToggleImages, false); err != nil {
		t.Errorf("off must always be allowed: %v", err)
	}
	if err := s.SetToggle(ToggleImages, true); err != nil {
		t.Errorf("back on within the allowance: %v", err)
	}
}

// A toggle off at the start has a wired block that does nothing: narration
// off, Expand speaks nothing and bills no audio, and stays wired.
func TestToggleOffLeavesItsBlockUnbilled(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	if err := s.Say("I cross the bridge"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the turn", func() bool { return spent(s, "expand").OutputTokens > 0 })
	time.Sleep(50 * time.Millisecond)
	if got := spent(s, "expand"); got.AudioOutputTokens != 0 {
		t.Errorf("narration billed %v with its toggle off", got)
	}
	if !slices.ContainsFunc(s.Topology().Edges, func(e ports.TopologyEdge) bool { return e.From == "expand" && e.To == "out-audio" }) {
		t.Error("the narration must stay wired")
	}
}

// --- Stored preferences ---

func storedPreference(tier Tier, toggles Toggles) *Preference {
	return &Preference{Platform: PlatformMock, Offer: "share-a", Choice: Choice{Tier: tier, Toggles: toggles}}
}

func TestStoredPreferenceSkipsTheDialog(t *testing.T) {
	spec := adventure(mockAdventureOffer(), MockOffer())
	spec.spec.Preference = storedPreference(TierLow, both)
	s := launchOrFail(t, spec)
	settled := s.Snapshot().Settled
	if settled == nil || settled.Offer != "share-a" || settled.Choice != (Choice{Tier: TierLow, Toggles: both}) {
		t.Errorf("settled = %+v, want the stored preference on its offer", settled)
	}
}

// A share that no longer allows what the player chose gives way rather than refusing.
func TestStoredPreferenceIsFittedToTheOffers(t *testing.T) {
	narrow := mockAdventureOffer()
	narrow.Caveats.Allow = map[Tier]Toggles{TierLow: {AudioOut: true}}
	narrow.Caveats.Default = Choice{Tier: TierLow}
	spec := adventure(narrow)
	spec.spec.Preference = storedPreference(TierMedium, both)

	issues := check(spec)
	if hasError(issues) {
		t.Fatalf("a fitted preference must not be refused: %v", issues)
	}
	s := launchOrFail(t, spec)
	settled := s.Snapshot().Settled
	if settled.Choice != (Choice{Tier: TierLow, Toggles: Toggles{AudioOut: true}}) {
		t.Errorf("settled %+v, want low with narration only", settled.Choice)
	}
	warned := 0
	for _, issue := range issues {
		if issue.Field == "preference" && issue.Severity == SeverityWarning {
			warned++
		}
	}
	if warned != 2 {
		t.Errorf("issues = %v, want the tier and the pictures explained", issues)
	}
	// The wish stays, so a share that allows more again gets it back.
	if settled.Preference.Tier != TierMedium || !settled.Preference.Toggles.Images {
		t.Errorf("preference = %+v, want the wish kept", settled.Preference)
	}
}

func TestClosestTier(t *testing.T) {
	for _, tc := range []struct {
		allowed []Tier
		wanted  Tier
		want    Tier
	}{
		{[]Tier{TierLow, TierMedium, TierHigh}, TierMedium, TierMedium},
		{[]Tier{TierLow, TierMedium}, TierHigh, TierMedium},
		{[]Tier{TierLow, TierHigh}, TierMedium, TierLow},
		{[]Tier{TierHigh}, TierLow, TierHigh},
	} {
		if got := closestTier(tc.allowed, tc.wanted); got != tc.want {
			t.Errorf("closestTier(%v, %s) = %s, want %s", tc.allowed, tc.wanted, got, tc.want)
		}
	}
}

func TestStoredPreferenceKeepsItsSource(t *testing.T) {
	other := mockAdventureOffer()
	other.ID = "share-b"
	spec := adventure(other, mockAdventureOffer())
	spec.spec.Preference = storedPreference(TierMedium, Toggles{})
	if settled := spec.opening(); settled.offer.ID != "share-a" {
		t.Errorf("settled on offer %q, want the one the preference names", settled.offer.ID)
	}
}

func TestStoredPreferenceNeverChangesPlatform(t *testing.T) {
	openai := oneOffer(PlatformOpenAI, TierLow, both)
	spec := adventure(openai)
	spec.spec.Preference = storedPreference(TierLow, Toggles{})
	if !hasErrorAt(check(spec), "preference") {
		t.Errorf("issues = %v, want the platform change refused", check(spec))
	}
}

// --- Adapting a running session ---

func TestAdaptGivesWayToANarrowerShare(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	narrow := mockAdventureOffer()
	narrow.Caveats.Allow = map[Tier]Toggles{TierLow: {}}
	narrow.Caveats.Default = Choice{Tier: TierLow}
	if err := s.Adapt([]Offer{narrow}); err != nil {
		t.Fatal(err)
	}
	settled := s.Snapshot().Settled
	if settled.Choice != (Choice{Tier: TierLow}) {
		t.Errorf("settled = %+v, want low and pictures off", settled)
	}

	// The share is restored: the wish comes back.
	if err := s.Adapt([]Offer{mockAdventureOffer()}); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Settled.Choice; got != (Choice{Tier: TierMedium, Toggles: Toggles{Images: true}}) {
		t.Errorf("settled %+v, want the preference back", got)
	}
}

// errorCodes are the codes of the error events in the session's history.
func errorCodes(s *Session) []ErrorCode {
	var codes []ErrorCode
	for _, report := range errorReports(s) {
		codes = append(codes, report.Code)
	}
	return codes
}

// errorReports is every error report the session posted, oldest first.
func errorReports(s *Session) []ErrorReport {
	var reports []ErrorReport
	for _, ev := range s.History() {
		if ev.Stream != "error" {
			continue
		}
		var report ErrorReport
		if json.Unmarshal([]byte(ev.Value), &report) == nil {
			reports = append(reports, report)
		}
	}
	return reports
}

// reduced is the text of the session's features_reduced reports.
func reduced(s *Session) []string {
	var texts []string
	for _, report := range errorReports(s) {
		if report.Code == ErrorFeaturesReduced {
			texts = append(texts, report.Text)
		}
	}
	return texts
}

// The report names the toggles lost, so the player is told only what went:
// pictures taken away with the sound kept says pictures.
func TestAFeatureTakenAwayIsNamed(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	soundOnly := mockAdventureOffer()
	soundOnly.Caveats.Allow = map[Tier]Toggles{TierMedium: {AudioOut: true}}
	soundOnly.Caveats.Default = Choice{Tier: TierMedium, Toggles: Toggles{AudioOut: true}}
	if err := s.Adapt([]Offer{soundOnly}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "features_reduced", func() bool { return slices.Equal(reduced(s), []string{"images"}) })
}

// A session resumed on narrower offers than it last ran on says what it lost,
// as a turn on them would.
func TestResumeOnNarrowerOffersSaysWhatWasLost(t *testing.T) {
	store := &MemoryPersist{}
	spec := adventure(mockAdventureOffer()).spec
	spec.ID = "narrowed"
	spec.Persist = store
	first, err := Launch(context.Background(), spec, []Offer{mockAdventureOffer()})
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	textOnly := mockAdventureOffer()
	textOnly.Caveats.Allow = map[Tier]Toggles{TierLow: {}}
	textOnly.Caveats.Default = Choice{Tier: TierLow}
	resumed, err := Resume(context.Background(), "narrowed", store, []Offer{textOnly}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(resumed.Close)
	eventually(t, "features_reduced", func() bool { return slices.Equal(reduced(resumed), []string{"images"}) })
}

// A narrower share that takes away a feature the player had says so by a
// code, so the player hears it in their own language and nothing of why.
func TestAdaptThatTakesAFeatureAwaySaysSo(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	narrow := mockAdventureOffer()
	narrow.Caveats.Allow = map[Tier]Toggles{TierLow: {}}
	narrow.Caveats.Default = Choice{Tier: TierLow}
	if err := s.Adapt([]Offer{narrow}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "features_reduced", func() bool { return slices.Equal(reduced(s), []string{"images"}) })
	// Narrowed once more to the same, nothing new is lost.
	if err := s.Adapt([]Offer{narrow}); err != nil {
		t.Fatal(err)
	}
	if got := reduced(s); len(got) != 1 {
		t.Errorf("features_reduced %v, want still one", got)
	}
}

// Offers that leave the session as it is change nothing: no new settling,
// no adapters replaced, so a platform may pass them before every turn.
func TestAdaptToTheSameOfferChangesNothing(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	settledEvents := func() int {
		n := 0
		for _, ev := range s.History() {
			if ev.Stream == "settled" {
				n++
			}
		}
		return n
	}
	before := settledEvents()
	if err := s.Adapt([]Offer{mockAdventureOffer()}); err != nil {
		t.Fatal(err)
	}
	if got := settledEvents(); got != before {
		t.Errorf("%d settled events, want still %d", got, before)
	}
	if got := errorCodes(s); len(got) != 0 {
		t.Errorf("error codes %v, want none", got)
	}
}

func TestAdaptToAnotherPlatformEndsTheSession(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	if err := s.Adapt([]Offer{oneOffer(PlatformOpenAI, TierLow, both)}); err == nil {
		t.Fatal("a session switched platform")
	}
	select {
	case <-s.ctx.Done():
	case <-time.After(time.Second):
		t.Error("the session kept running after a hard failure")
	}
}

// A game that cannot go on on the offers at hand says so by the problem it
// starts with, so the player reads it in their language; the reason stays in
// the journal.
func TestAdaptThatCannotGoOnSaysGenre(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	events := s.Events()
	if err := s.Adapt([]Offer{oneOffer(PlatformOpenAI, TierLow, both)}); err == nil {
		t.Fatal("a session switched platform")
	}
	var problems []Problem
	for ev := range events {
		var r Refusal
		switch ev.Stream {
		case "problem":
			if json.Unmarshal([]byte(ev.Value), &r) == nil {
				problems = append(problems, r.Problem)
			}
		case "error":
			t.Errorf("error event %q, want none", ev.Value)
		}
	}
	if !slices.Equal(problems, []Problem{ProblemGenre}) {
		t.Errorf("problems %v, want genre", problems)
	}
}

// The settled event shows the player's choice, and the stored spec keeps it as
// the preference.
func TestSettlingIsAnnouncedAndStored(t *testing.T) {
	store := &MemoryPersist{}
	spec := adventure(mockAdventureOffer())
	spec.spec.Persist = store
	spec.spec.ID = "announced"
	low, on := TierLow, true
	pref := Wish{Tier: &low, Sound: &on}.Preference(mockAdventureOffer())
	spec.spec.Preference = &pref
	launchOrFail(t, spec)

	eventually(t, "the preference to be stored", func() bool {
		stored, err := store.LoadState(context.Background(), "announced")
		return err == nil && stored.Spec.Preference != nil
	})
	stored, _ := store.LoadState(context.Background(), "announced")
	if pref := stored.Spec.Preference; pref.Tier != TierLow || !pref.Toggles.Images || !pref.Toggles.AudioOut || pref.Offer != "share-a" {
		t.Errorf("stored %+v, want the player's wish", pref)
	}
}

// --- Validate ---

func TestValidateErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		spec  game
		field string
	}{
		"no offer":           {adventure(), "offers"},
		"unknown genre":      {game{spec: SessionSpec{Genre: "quiz"}, offers: []Offer{MockOffer()}}, "genre"},
		"unknown prompt":     {game{spec: SessionSpec{Subgenre: SubgenreNPCLive, PromptOverride: map[string]string{"portrait-x": ""}}, offers: []Offer{MockOffer()}}, "promptOverride.portrait-x"},
		"adventure override": {game{spec: SessionSpec{Genre: GenreAdventure, PromptOverride: map[string]string{"observer": ""}}, offers: []Offer{MockOffer()}}, "promptOverride.observer"},
		"no offer runs it":   {game{spec: SessionSpec{Subgenre: SubgenreNPCLive}, offers: []Offer{oneOffer(PlatformMistral, TierLow, Toggles{})}}, "offers"},
	} {
		t.Run(name, func(t *testing.T) {
			if issues := check(tc.spec); !hasErrorAt(issues, tc.field) {
				t.Errorf("issues = %v, want an error at %s", issues, tc.field)
			}
		})
	}
}

// A game's voice choices never refuse a launch: a voice the genre does not
// speak in, as after the game changed its genre, or a choice the voice does
// not offer, warns, and the voice speaks in any.
func TestVoiceChoicesOnlyWarn(t *testing.T) {
	for name, tc := range map[string]struct {
		spec  SessionSpec
		field string
	}{
		"voice of another genre": {SessionSpec{Genre: GenreAdventure, Voices: map[string]VoiceChoice{"character": VoiceCustom}}, "voices.character"},
		"choice the voice lacks": {SessionSpec{Genre: GenreAdventure, Voices: map[string]VoiceChoice{"narrator": VoiceCustom}}, "voices.narrator"},
		"no such choice":         {SessionSpec{Subgenre: SubgenreNPCLive, Voices: map[string]VoiceChoice{"character": "robot"}}, "voices.character"},
	} {
		t.Run(name, func(t *testing.T) {
			issues := check(game{spec: tc.spec, offers: []Offer{MockOffer()}})
			if hasErrorAt(issues, tc.field) || !slices.ContainsFunc(issues, func(i Issue) bool { return i.Field == tc.field }) {
				t.Errorf("issues = %v, want a warning at %s and no error", issues, tc.field)
			}
		})
	}
	ok := check(game{spec: SessionSpec{Subgenre: SubgenreNPCLive, Voices: map[string]VoiceChoice{"character": VoiceCustom}}, offers: []Offer{MockOffer()}})
	if slices.ContainsFunc(ok, func(i Issue) bool { return strings.HasPrefix(i.Field, "voices") }) {
		t.Errorf("issues = %v, want a custom character accepted", ok)
	}
}

// A broken offer is left out: its errors become warnings, and only a spec
// with no usable offer is refused.
func TestBrokenOffersAreLeftOut(t *testing.T) {
	outside := mockAdventureOffer()
	outside.Caveats.Default = Choice{Tier: TierHigh}
	lacking := oneOffer(PlatformMistral, TierLow, Toggles{AudioLive: true})
	keyless := oneOffer(PlatformOpenAI, TierLow, Toggles{})
	keyless.Keys = nil
	twice := oneOffer(PlatformMock, TierHigh, Toggles{})
	twice.Caveats.Allow["max"] = Toggles{}
	nameless := MockOffer()
	nameless.ID = ""

	for name, tc := range map[string]struct {
		offer Offer
		field string
	}{
		"unknown platform": {oneOffer("ionos", TierLow, Toggles{}), "offers[0].platform"},
		"default outside":  {outside, "offers[0].caveats.default"},
		"toggle it lacks":  {lacking, "offers[0].caveats.allow.low.audio-live"},
		"no key":           {keyless, "offers[0].keys"},
		"tier named twice": {twice, "offers[0].caveats.allow.max"},
		"no id":            {nameless, "offers[0].id"},
	} {
		t.Run(name, func(t *testing.T) {
			alone := check(adventure(tc.offer))
			if !hasErrorAt(alone, "offers") || !hasWarningAt(alone, tc.field) {
				t.Errorf("alone: issues = %v, want no usable offer and a warning at %s", alone, tc.field)
			}

			bag := adventure(tc.offer, secondMock())
			issues := check(bag)
			if hasError(issues) {
				t.Fatalf("a broken offer next to a sound one must not refuse the spec: %v", issues)
			}
			if !hasWarningAt(issues, "offers[0]") || !hasWarningAt(issues, tc.field) {
				t.Errorf("issues = %v, want it left out with its problem as a warning", issues)
			}
			s := launchOrFail(t, bag)
			if settled := s.Snapshot().Settled; settled == nil || settled.Offer != "mock-2" {
				t.Errorf("settled = %+v, want the sound offer", settled)
			}
		})
	}
}

// An ID an earlier offer uses leaves the later one out.
func TestDuplicateIDIsLeftOut(t *testing.T) {
	other := MockOffer()
	other.Caveats.Default.Tier = TierLow
	spec := adventure(MockOffer(), other)
	if issues := check(spec); hasError(issues) || !hasWarningAt(issues, "offers[1].id") {
		t.Errorf("issues = %v, want the second offer left out", issues)
	}
	s := launchOrFail(t, spec)
	if got := s.Snapshot().Settled.Choice.Tier; got != TierMedium {
		t.Errorf("settled at %s, want the first offer's default", got)
	}
}

func TestAdaptLeavesOutBrokenOffers(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	broken := mockAdventureOffer()
	broken.Caveats.Default = Choice{Tier: TierHigh}
	sound := mockAdventureOffer()
	sound.ID = "share-b"
	if err := s.Adapt([]Offer{broken, sound}); err != nil {
		t.Fatalf("a broken offer next to a sound one ended the session: %v", err)
	}
	if got := s.Snapshot().Settled.Offer; got != "share-b" {
		t.Errorf("settled on %q, want the sound offer", got)
	}
	if got := len(s.Options().Offers); got != 1 {
		t.Errorf("options list %d offers, want only the sound one", got)
	}
}

// Nobody reads the stream: events pile up to the buffer's end, and the
// session must still answer.
func TestNoReaderNeverHangsTheSession(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	for i := range 2 * subscriberBuffer {
		if err := s.SetToggle(ToggleImages, i%2 == 0); err != nil {
			t.Fatal(err)
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = s.SetToggle(ToggleImages, false)
		_ = s.Snapshot()
		_ = s.Options()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the session hung on a full stream")
	}
}

func hasWarningAt(issues []Issue, field string) bool {
	for _, i := range issues {
		if i.Severity == SeverityWarning && i.Field == field {
			return true
		}
	}
	return false
}

func TestValidateWarnings(t *testing.T) {
	spec := adventure(oneOffer(PlatformMock, TierLow, Toggles{}))
	spec.spec.ImageStyle = "watercolour"
	issues := check(spec)
	if hasError(issues) {
		t.Fatalf("a warning must not stop a launch: %v", issues)
	}
	if !slices.ContainsFunc(issues, func(i Issue) bool {
		return i.Severity == SeverityWarning && i.Field == "imageStyle"
	}) {
		t.Errorf("issues = %v, want a warning that the style is unused", issues)
	}
}

func countHistory(s *Session, stream string) int {
	n := 0
	for _, ev := range s.History() {
		if ev.Stream == stream {
			n++
		}
	}
	return n
}

// secondMock is the mock under another ID, so two mock offers make a bag.
func secondMock() Offer {
	o := MockOffer()
	o.ID = "mock-2"
	return o
}

// An offer as the platform's start panel shows it: the halves of the genre it
// runs, with what each needs, and its tiers.
func TestDescribeOfferListsTheHalvesItRuns(t *testing.T) {
	text := Offer{Platform: PlatformMock, ID: "text", Caveats: Caveats{
		Allow:   map[Tier]Toggles{TierMedium: {Images: true}},
		Default: Choice{Tier: TierMedium, Toggles: Toggles{Images: true}},
	}}
	if got := DescribeOffer(GenreNPC, text).Halves; len(got) != 1 || got[0].Mode != ModeRounds {
		t.Errorf("halves %+v, want rounds only", got)
	}
	both := DescribeOffer(GenreNPC, MockOffer())
	if len(both.Halves) != 2 || both.Halves[0].Mode != ModeLive || !slices.Contains(both.Halves[0].Needs, ToggleAudioLive) {
		t.Errorf("halves %+v, want live (needing audio-live), then rounds", both.Halves)
	}
	if off := DescribeOffer(GenreNPC, MockOffer(), SubgenreNPCLive).Halves; len(off) != 1 || off[0].Mode != ModeRounds {
		t.Errorf("halves %+v with live switched off, want rounds only", off)
	}
	if both.Offer != "mock" || both.Name != "Mock" || len(both.Tiers) != 3 || both.Default.Tier != TierMedium {
		t.Errorf("offer %+v", both)
	}
}

// Equipping that fails is unexpected: the player is told by a code, and the
// error goes along as the detail for whoever debugs.
func TestEquipThatFailsSaysSoByCode(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	s.mu.Lock()
	broken := *s.settled
	broken.offer.Platform = "nowhere"
	s.settled = &broken
	s.equip()
	s.mu.Unlock()
	s.flush()
	eventually(t, "equip_failed", func() bool {
		for _, report := range errorReports(s) {
			if report.Code == ErrorEquipFailed && strings.Contains(report.Text, "unknown tier") {
				return true
			}
		}
		return false
	})
}

// lowered is the from and to of the session's tier_lowered reports.
func lowered(s *Session) []string {
	var tiers []string
	for _, report := range errorReports(s) {
		if report.Code == ErrorTierLowered {
			tiers = append(tiers, report.Params["from"]+">"+report.Params["to"])
		}
	}
	return tiers
}

// A share that no longer allows the tier the session ran at says so by a
// code naming both tiers; the tier coming back is no news.
func TestAdaptThatLowersTheTierSaysSo(t *testing.T) {
	s := launchOrFail(t, adventure(mockAdventureOffer()))
	narrow := mockAdventureOffer()
	narrow.Caveats.Allow = map[Tier]Toggles{TierLow: both}
	narrow.Caveats.Default = Choice{Tier: TierLow}
	if err := s.Adapt([]Offer{narrow}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "tier_lowered", func() bool { return slices.Equal(lowered(s), []string{"medium>low"}) })

	if err := s.Adapt([]Offer{mockAdventureOffer()}); err != nil {
		t.Fatal(err)
	}
	if err := s.Adapt([]Offer{mockAdventureOffer()}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the tier back", func() bool { return s.Snapshot().Settled.Choice.Tier == TierMedium })
	if got := lowered(s); len(got) != 1 {
		t.Errorf("tier_lowered %v, want still one", got)
	}
}

// A session resumed on offers that no longer allow its tier says so, as a
// turn on them would.
func TestResumeAtALowerTierSaysSo(t *testing.T) {
	store := &MemoryPersist{}
	spec := adventure(mockAdventureOffer()).spec
	spec.ID = "lowered"
	spec.Persist = store
	first, err := Launch(context.Background(), spec, []Offer{mockAdventureOffer()})
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	low := mockAdventureOffer()
	low.Caveats.Allow = map[Tier]Toggles{TierLow: both}
	low.Caveats.Default = Choice{Tier: TierLow}
	resumed, err := Resume(context.Background(), "lowered", store, []Offer{low}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(resumed.Close)
	eventually(t, "tier_lowered", func() bool { return slices.Equal(lowered(resumed), []string{"medium>low"}) })
}
