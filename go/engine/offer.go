package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"engine/internal/adapters"
	"engine/internal/genre"
)

// Offer is one way a session may run: a platform, a key and the caveats on
// using that key. A platform hands a session one or more offers, rebuilt from
// its key cascade each time, so they may change while a game runs.
type Offer struct {
	Platform Platform `json:"platform"`

	// ID names the offer uniquely, such as the shared key's id. A choice and a
	// stored preference name an offer by it, as the offers are rebuilt each time.
	ID string `json:"id"`

	// Keys is a function so the persisted spec holds no secret and a rotated key applies on the next call.
	Keys KeyFunc `json:"-"`

	// KeyName is what the key's owner calls it, for a reader of the session's log.
	KeyName string `json:"-"`

	// Voices keeps the game's custom voices on this offer's key, so each is
	// made once and reused; nil keeps none, and no voice is made.
	Voices VoiceStore `json:"-"`

	Caveats Caveats `json:"caveats"`
}

// Caveats select what an offer allows. They never change a model or a
// parameter: those are the tier table's.
type Caveats struct {
	// Allow maps each tier the offer may be used at to the toggles allowed there;
	// a tier with no entry is not offered.
	Allow map[Tier]Toggles `json:"allow"`

	// Default is what a session gets when the player wishes for nothing, inside Allow.
	Default Choice `json:"default"`
}

// Choice is a tier and the toggles on at it.
type Choice struct {
	Tier    Tier    `json:"tier"`
	Toggles Toggles `json:"toggles"`
}

// Preference is the player's wish, persisted with the session: a platform, the
// chosen offer's ID and a choice. Every settle fits it to the offers at hand.
type Preference struct {
	Platform Platform `json:"platform"`
	Offer    string   `json:"offer,omitempty"`
	Choice
}

// Wish is what a player asks for before a game starts, from the platform's
// start panel or an embed's address: each part optional, a missing one
// keeping the offer's default. Sound is whether replies are read aloud
// (audio-out); voice input and talking live keep what the offer gives.
type Wish struct {
	Tier   *Tier `json:"tier,omitempty"`
	Images *bool `json:"images,omitempty"`
	Sound  *bool `json:"sound,omitempty"`
}

// Preference is the wish on an offer: the offer's default with what the wish
// names changed. Another tier brings every toggle it allows, as the default
// brings its own. It is not checked against the caveats: every settle fits it.
func (w Wish) Preference(offer Offer) Preference {
	choice := normal(offer.Caveats.Default)
	if w.Tier != nil && w.Tier.Normal() != choice.Tier {
		choice.Tier = w.Tier.Normal()
		// A tier the offer does not allow brings what the closest one does.
		choice.Toggles, _ = offer.Caveats.allowed(closestTier(offer.Caveats.tiers(), choice.Tier))
	}
	if w.Images != nil {
		choice.Toggles = choice.Toggles.With(ToggleImages, *w.Images)
	}
	if w.Sound != nil {
		choice.Toggles = choice.Toggles.With(ToggleAudioOut, *w.Sound)
	}
	return Preference{Platform: offer.Platform, Offer: offer.ID, Choice: choice}
}

// MockOffer is the mock platform with every tier and toggle allowed and no
// choice to make: what a dev launcher or a test runs a spec on when it makes no
// offer. An embedded engine never falls back to it.
func MockOffer() Offer {
	all := Toggles{Images: true, AudioOut: true, AudioIn: true, AudioLive: true}
	return Offer{
		Platform: PlatformMock,
		ID:       "mock",
		Caveats: Caveats{
			Allow:   map[Tier]Toggles{TierLow: all, TierMedium: all, TierHigh: all},
			Default: Choice{Tier: TierMedium, Toggles: all},
		},
	}
}

// Severity says whether an issue stops a launch.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Issue is one finding about a spec. Field is a path into the spec's JSON,
// such as "offers[0].caveats.default".
type Issue struct {
	Severity Severity `json:"severity"`
	Field    string   `json:"field"`
	Message  string   `json:"message"`
	// Problem is set on an error a player is told about by name, such as a
	// genre no offer can run.
	Problem Problem `json:"problem,omitempty"`
}

func (i Issue) String() string { return i.Field + ": " + i.Message }

// settlement is what a session runs on: one offer and one choice within it.
type settlement struct {
	offer Offer
	Choice
}

// Validate reports everything wrong with a spec and the offers it would run on,
// before anything is built. Launch and Resume refuse any error; a platform may
// call it ahead of a launch. An issue's field "offers[i]" names an offer by its
// position in the offers given.
func Validate(spec SessionSpec, offers []Offer) []Issue {
	var issues []Issue
	report := func(severity Severity, field, format string, args ...any) {
		issues = append(issues, Issue{Severity: severity, Field: field, Message: fmt.Sprintf(format, args...)})
	}

	spec, pickErr := spec.resolved(offers)
	if pickErr != nil {
		issues = append(issues, Issue{Severity: SeverityError, Field: "genre", Message: pickErr.Error(), Problem: RefusalOf(pickErr).Problem})
		return issues
	}
	knownGenre := slices.Contains(Subgenres(), spec.Subgenre)
	if !knownGenre {
		report(SeverityError, "genre", "unknown genre %q", spec.Subgenre)
	} else if spec.Subgenre.Genre() != spec.Genre {
		report(SeverityError, "subgenre", "%s is no half of %s", spec.Subgenre, spec.Genre)
	}

	for _, name := range slices.Sorted(maps.Keys(spec.PromptOverride)) {
		if !slices.Contains(genrePrompts(spec.Subgenre), name) {
			report(SeverityError, "promptOverride."+name, "no such prompt %q (%s has %s)",
				name, spec.Subgenre, strings.Join(genrePrompts(spec.Subgenre), ", "))
		}
	}

	for _, name := range slices.Sorted(maps.Keys(spec.ConstraintFrequency)) {
		if err := genre.CheckConstraintFrequency(genreConstrained(spec.Subgenre), name, spec.ConstraintFrequency[name]); err != nil {
			report(SeverityError, "constraintFrequency."+name, "%v", err)
		}
	}

	for field, text := range map[string]Text{"text": spec.Text, "textDefault": spec.TextDefault} {
		if err := text.Check(); err != nil {
			report(SeverityError, field, "%v", err)
		}
	}

	for i, value := range spec.Dice {
		if value < 1 || value > 100 {
			report(SeverityError, fmt.Sprintf("dice[%d]", i), "value %d: want 1 to 100", value)
		}
	}

	if spec.Theme != "" && !knownTheme(spec.Theme) {
		report(SeverityWarning, "theme", "unknown theme %q, so the default look applies", spec.Theme)
	}

	if len(offers) == 0 {
		report(SeverityError, "offers", "the spec makes no offer")
		return issues
	}
	// An offer with errors is left out, and its errors are warnings; only no
	// usable offer at all refuses the spec.
	sound := make([]bool, len(offers))
	for i, found := range offersIssues(offers) {
		sound[i] = !hasError(found)
		if sound[i] {
			issues = append(issues, found...)
			continue
		}
		for _, issue := range found {
			issue.Severity = SeverityWarning
			issues = append(issues, issue)
		}
		report(SeverityWarning, fmt.Sprintf("offers[%d]", i), "left out: the offer has errors")
	}
	if !slices.Contains(sound, true) {
		report(SeverityError, "offers", "no usable offer")
		return issues
	}
	if knownGenre {
		checkVoices(spec, report)
	}
	if !knownGenre {
		return issues
	}

	runnable := runnableOffers(spec.Subgenre, offers, sound)
	switch {
	case spec.Preference != nil:
		settled, fail := fit(*spec.Preference, offers, sound, spec.Subgenre)
		if fail != "" {
			report(SeverityError, "preference", "%s", fail)
			issues[len(issues)-1].Problem = ProblemGenre
			break
		}
		if wanted := spec.Preference.Tier.Normal(); settled.Tier != wanted {
			report(SeverityWarning, "preference", "tier %s instead of %s: %s is not allowed", settled.Tier, wanted, wanted)
		}
		for _, toggle := range spec.Preference.Toggles.Beyond(settled.Toggles) {
			report(SeverityWarning, "preference", "%s off: not allowed at %s", toggle, settled.Tier)
		}
		for _, toggle := range settled.Toggles.Beyond(spec.Preference.Toggles) {
			report(SeverityWarning, "preference", "%s on: %s needs it", toggle, spec.Subgenre)
		}
	case len(runnable) == 0:
		report(SeverityError, "offers", "no offer can run %s, which needs %v", spec.Subgenre, spec.Subgenre.Needs())
		issues[len(issues)-1].Problem = ProblemGenre
	}

	if spec.ImageStyle != "" && !slices.ContainsFunc(runnable, func(i int) bool { return allowsImages(offers[i]) }) {
		report(SeverityWarning, "imageStyle", "no offer allows images, so the style is unused")
	}
	return issues
}

// offerIssues checks one offer's caveats against its platform.
func offerIssues(field string, offer Offer) []Issue {
	var issues []Issue
	report := func(severity Severity, field, format string, args ...any) {
		issues = append(issues, Issue{Severity: severity, Field: field, Message: fmt.Sprintf(format, args...)})
	}

	entry, known := catalogueEntry(offer.Platform)
	if !known {
		report(SeverityError, field+".platform", "unknown platform %q", offer.Platform)
		return issues
	}
	if offer.Keys == nil && offer.Platform != PlatformMock {
		report(SeverityError, field+".keys", "platform %q needs a Keys function", offer.Platform)
	}

	caveats := field + ".caveats"
	if len(offer.Caveats.Allow) == 0 {
		report(SeverityError, caveats+".allow", "the offer allows no tier")
	}
	seen := map[Tier]Tier{}
	for _, tier := range slices.Sorted(maps.Keys(offer.Caveats.Allow)) {
		at := caveats + ".allow." + string(tier)
		if !tier.Known() {
			report(SeverityError, at, "unknown tier %q", tier)
			continue
		}
		if tier.Retired() {
			report(SeverityWarning, at, "%q is read as %q", tier, tier.Normal())
		}
		if other, twice := seen[tier.Normal()]; twice {
			report(SeverityError, at, "%q and %q are the same tier", other, tier)
		}
		seen[tier.Normal()] = tier
		for _, toggle := range offer.Caveats.Allow[tier].Beyond(entry.Toggles) {
			report(SeverityError, at+"."+string(toggle), "platform %q has no %s", offer.Platform, toggle)
		}
	}

	def := offer.Caveats.Default
	issues = append(issues, tierIssues(caveats+".default.tier", def.Tier)...)
	if def.Tier.Known() {
		allowed, ok := offer.Caveats.allowed(def.Tier)
		switch {
		case !ok:
			report(SeverityError, caveats+".default", "tier %q is not in the offer's allowance", def.Tier.Normal())
		case len(def.Toggles.Beyond(allowed)) > 0:
			report(SeverityError, caveats+".default", "%v not allowed at %s", def.Toggles.Beyond(allowed), def.Tier.Normal())
		}
	}
	return issues
}

// tierIssues refuses an unknown tier and warns on a retired one.
func tierIssues(field string, tier Tier) []Issue {
	switch {
	case !tier.Known():
		return []Issue{{Severity: SeverityError, Field: field, Message: fmt.Sprintf("unknown tier %q", tier)}}
	case tier.Retired():
		return []Issue{{Severity: SeverityWarning, Field: field, Message: fmt.Sprintf("%q is read as %q", tier, tier.Normal())}}
	}
	return nil
}

// allowed is the toggles allowed at a tier, reading retired names.
func (c Caveats) allowed(tier Tier) (Toggles, bool) {
	for name, toggles := range c.Allow {
		if name.Normal() == tier.Normal() {
			return toggles, true
		}
	}
	return Toggles{}, false
}

// tiers is the offer's allowed tiers, cheapest first.
func (c Caveats) tiers() []Tier {
	var out []Tier
	for _, tier := range adapters.Tiers() {
		if _, ok := c.allowed(tier); ok {
			out = append(out, tier)
		}
	}
	return out
}

// runnable reports whether an offer can run a genre at some allowed tier.
func runnable(g Subgenre, offer Offer) bool {
	return len(runningTiers(g, offer)) > 0
}

// runningTiers is the offer's allowed tiers that allow what the genre needs,
// cheapest first.
func runningTiers(g Subgenre, offer Offer) []Tier {
	var out []Tier
	for _, tier := range offer.Caveats.tiers() {
		allowed, _ := offer.Caveats.allowed(tier)
		if missing(g, allowed) == nil {
			out = append(out, tier)
		}
	}
	return out
}

// runnableOffers indexes the sound offers that can run the genre: the ones a
// player is shown.
func runnableOffers(g Subgenre, offers []Offer, sound []bool) []int {
	var out []int
	for i, offer := range offers {
		if sound[i] && runnable(g, offer) {
			out = append(out, i)
		}
	}
	return out
}

func allowsImages(offer Offer) bool {
	for _, toggles := range offer.Caveats.Allow {
		if toggles.Images {
			return true
		}
	}
	return false
}

// opening decides how a session begins: on the stored preference, fitted to
// the offers at hand, or else on the default of the first offer that can run
// the genre. A session never waits for a choice. Validate has passed.
func (spec SessionSpec) opening(offers []Offer) settlement {
	sound := soundOffers(offers)
	pref := spec.Preference
	if pref == nil {
		offer := offers[runnableOffers(spec.Subgenre, offers, sound)[0]]
		pref = &Preference{Platform: offer.Platform, Offer: offer.ID, Choice: normal(offer.Caveats.Default)}
	}
	settled, _ := fit(*pref, offers, sound, spec.Subgenre)
	return settled
}

// fit settles a preference against the offers at hand: the offer with the
// preference's ID, otherwise another on the same platform. It never refuses a
// preference for being outside the caveats: it takes the closest that is
// allowed, and keeps on what the genre needs. It fails only when no offer
// runs on the preference's platform, as a session never changes platform, or
// when no allowed tier meets the genre's needs; the reason is for whoever
// debugs.
func fit(pref Preference, offers []Offer, sound []bool, g Subgenre) (settlement, string) {
	index := -1
	for i, offer := range offers {
		if !sound[i] || offer.Platform != pref.Platform {
			continue
		}
		if index < 0 || (pref.Offer != "" && offer.ID == pref.Offer && offers[index].ID != pref.Offer) {
			index = i
		}
	}
	if index < 0 {
		return settlement{}, fmt.Sprintf("no offer runs on %s, and a session never changes platform", pref.Platform)
	}
	offer := offers[index]

	tiers := runningTiers(g, offer)
	if len(tiers) == 0 {
		return settlement{}, fmt.Sprintf("%s needs %v, which the offer does not allow", g, g.Needs())
	}
	tier := closestTier(tiers, pref.Tier.Normal())
	allowed, _ := offer.Caveats.allowed(tier)
	toggles := pref.Toggles
	for _, toggle := range pref.Toggles.Beyond(allowed) {
		toggles = toggles.With(toggle, false)
	}
	for _, toggle := range missing(g, toggles) {
		toggles = toggles.With(toggle, true)
	}
	return settlement{offer: offer, Choice: Choice{Tier: tier, Toggles: toggles}}, ""
}

// tierRank is a tier's place from the lowest up.
func tierRank(t Tier) int { return slices.Index(adapters.Tiers(), t.Normal()) }

// closestTier is the wanted tier if allowed, else the highest allowed below
// it, else the lowest allowed above it.
func closestTier(allowed []Tier, wanted Tier) Tier {
	best := Tier("")
	for _, tier := range allowed {
		if tier == wanted {
			return tier
		}
		if tierRank(tier) < tierRank(wanted) {
			best = tier
		}
	}
	if best != "" {
		return best
	}
	for _, tier := range allowed {
		if tierRank(tier) > tierRank(wanted) {
			return tier
		}
	}
	return wanted
}

// normal reads a retired tier name in a choice.
func normal(c Choice) Choice {
	c.Tier = c.Tier.Normal()
	return c
}

// offersIssues checks every offer: its caveats against its platform, and an ID
// no earlier offer uses.
func offersIssues(offers []Offer) [][]Issue {
	out := make([][]Issue, len(offers))
	seen := map[string]bool{}
	for i, offer := range offers {
		field := fmt.Sprintf("offers[%d]", i)
		found := offerIssues(field, offer)
		switch {
		case offer.ID == "":
			found = append(found, Issue{Severity: SeverityError, Field: field + ".id", Message: "the offer has no id"})
		case seen[offer.ID]:
			found = append(found, Issue{Severity: SeverityError, Field: field + ".id",
				Message: fmt.Sprintf("id %q is used by an earlier offer", offer.ID)})
		}
		seen[offer.ID] = true
		out[i] = found
	}
	return out
}

// soundOffers marks the offers without errors: the ones a session may use.
func soundOffers(offers []Offer) []bool {
	sound := make([]bool, len(offers))
	for i, found := range offersIssues(offers) {
		sound[i] = !hasError(found)
	}
	return sound
}

// genrePrompts is every prompt a genre lets a spec replace.
func genrePrompts(g Subgenre) []string {
	switch g {
	case SubgenreAdventureRounds:
		return slices.Sorted(maps.Keys(genre.AdventurePrompts))
	case SubgenreNPCLive:
		return slices.Sorted(maps.Keys(genre.NPCLivePrompts))
	case SubgenreNPCRounds:
		return slices.Sorted(maps.Keys(genre.NPCRoundsPrompts))
	case SubgenreDiscussionLive:
		return slices.Sorted(maps.Keys(genre.NPCDuoPrompts))
	}
	return nil
}

// genreConstrained is every block whose constraint frequency a spec may set.
func genreConstrained(g Subgenre) []string {
	switch g {
	case SubgenreAdventureRounds:
		return genre.AdventureConstrained()
	case SubgenreNPCRounds:
		return genre.NPCRoundsConstrained()
	}
	return nil
}

func hasError(issues []Issue) bool {
	return slices.ContainsFunc(issues, func(i Issue) bool { return i.Severity == SeverityError })
}

// refusal joins a spec's errors into the one error Launch returns, a
// refusal with the problem of the first error that names one.
func refusal(issues []Issue) error {
	var errs []string
	problem := ProblemFailed
	for _, i := range issues {
		if i.Severity == SeverityError {
			errs = append(errs, i.String())
			if problem == ProblemFailed && i.Problem != "" {
				problem = i.Problem
			}
		}
	}
	if errs == nil {
		return nil
	}
	return &Refusal{Problem: problem, Message: "invalid session spec: " + strings.Join(errs, "; ")}
}

// catalogueEntry is a platform's own entry, tier tables and all.
func catalogueEntry(id Platform) (adapters.Platform, bool) {
	for _, p := range catalogueEntries() {
		if Platform(p.ID) == id {
			return p, true
		}
	}
	return adapters.Platform{}, false
}

// checkVoices warns of a voice choice the genre does not offer: a voice it
// does not speak in, as after the game changed its genre, or a choice the
// voice lacks. Neither refuses a launch; such a voice speaks in any.
func checkVoices(spec SessionSpec, report func(Severity, string, string, ...any)) {
	slots := map[string][]VoiceChoice{}
	for _, slot := range spec.Genre.VoiceSlots() {
		slots[slot.Name] = slot.Choices
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Voices)) {
		choices, ok := slots[name]
		field := "voices." + name
		switch {
		case !ok:
			report(SeverityWarning, field, "the genre speaks in no voice %q; the choice is left aside", name)
		case !slices.Contains(choices, spec.Voices[name]):
			report(SeverityWarning, field, "%q is not offered for this voice; it speaks in any", spec.Voices[name])
		}
	}
}
