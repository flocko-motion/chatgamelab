package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"engine/internal/adapters"
)

// Settled is what a session runs on, sent on the `settled` stream whenever it
// is decided or changes. Preference is the player's wish, for the platform to
// store with the spec; Choice is what runs, which differs from the wish when the
// offers no longer allow it.
type Settled struct {
	Offer      string     `json:"offer"`
	Platform   Platform   `json:"platform"`
	Choice     Choice     `json:"choice"`
	Preference Preference `json:"preference"`
}

// Options is what the session may run on: the offers that can run the game,
// what each allows, and what the session settled on.
type Options struct {
	Offers  []OfferOption `json:"offers"`
	Settled *Settled      `json:"settled,omitempty"`
}

// OfferOption is one offer as a player sees it.
type OfferOption struct {
	// Offer is the offer's ID, which a preference names.
	Offer    string       `json:"offer"`
	Platform Platform     `json:"platform"`
	Name     string       `json:"name"`
	Default  Choice       `json:"default"`
	Tiers    []TierOption `json:"tiers"`
	// Halves is the halves of the game's genre the offer runs, live first.
	Halves []HalfOption `json:"halves"`
}

// HalfOption is one half of a genre an offer runs, with the toggles it needs.
type HalfOption struct {
	Mode  Mode     `json:"mode"`
	Needs []Toggle `json:"needs"`
}

// TierOption is one tier an offer allows, with the toggles allowed at it and,
// as a detail, the models it runs on.
type TierOption struct {
	Tier    Tier                 `json:"tier"`
	Toggles Toggles              `json:"toggles"`
	Models  map[ModelType]string `json:"models"`
}

// Options lists what the session may run on.
func (s *Session) Options() Options {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := Options{Offers: []OfferOption{}, Settled: s.settledView()}
	offers := s.offers
	for _, i := range runnableOffers(s.spec.Subgenre, offers, soundOffers(offers)) {
		out.Offers = append(out.Offers, DescribeOffer(s.spec.Genre, offers[i]))
	}
	return out
}

// DescribeOffer is an offer as a player sees it, for a game of the genre:
// the halves it runs, its tiers with the toggles allowed at each and, as a
// detail, the models behind them, and its default. The halves a platform
// switched off are left out.
func DescribeOffer(g Genre, offer Offer, off ...Subgenre) OfferOption {
	entry, _ := catalogueEntry(offer.Platform)
	option := OfferOption{
		Offer:    offer.ID,
		Platform: offer.Platform,
		Name:     entry.Name,
		Default:  normal(offer.Caveats.Default),
		Halves:   []HalfOption{},
	}
	for _, half := range g.Offered(off...) {
		if runnable(half, offer) {
			option.Halves = append(option.Halves, HalfOption{Mode: half.Mode(), Needs: orNone(half.Needs())})
		}
	}
	for _, tier := range offer.Caveats.tiers() {
		allowed, _ := offer.Caveats.allowed(tier)
		models := map[ModelType]string{}
		if set, err := entry.Models(tier); err == nil {
			for _, kind := range slices.Concat([]ModelType{ModelTooling, ModelStory}, modelTypes(allowed)) {
				if model, ok := set[kind]; ok {
					models[kind] = model.Name
				}
			}
		}
		option.Tiers = append(option.Tiers, TierOption{Tier: tier, Toggles: allowed, Models: models})
	}
	return option
}

// SetToggle switches a feature on or off during play. Off is always allowed,
// and stops new work while what was made stays; on is allowed when the session's
// offer allows it at the session's tier. The change becomes the preference.
func (s *Session) SetToggle(toggle Toggle, on bool) error {
	defer s.flush()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.Contains(adapters.AllToggles(), toggle) {
		return fmt.Errorf("unknown toggle %q", toggle)
	}
	if on {
		allowed, _ := s.settled.offer.Caveats.allowed(s.settled.Tier)
		if !allowed.Has(toggle) {
			return fmt.Errorf("the offer does not allow %s at %s", toggle, s.settled.Tier)
		}
	}
	s.settled.Toggles = s.settled.Toggles.With(toggle, on)
	pref := *s.spec.Preference
	pref.Toggles = pref.Toggles.With(toggle, on)
	s.spec.Preference = &pref
	s.applySwitches()
	s.announce()
	return nil
}

// SetConstraintFrequency sets how often a block's calls carry the
// youth-protection rule: 1 is every call, up to 10. The change is stored with
// the spec, so a resumed session keeps it.
func (s *Session) SetConstraintFrequency(block string, n int) error {
	if err := s.wiring.SetConstraintFrequency(block, n); err != nil {
		return err
	}
	s.mu.Lock()
	frequencies := maps.Clone(s.spec.ConstraintFrequency)
	if frequencies == nil {
		frequencies = map[string]int{}
	}
	frequencies[block] = n
	s.spec.ConstraintFrequency = frequencies
	s.mu.Unlock()
	s.checkpoint()
	return nil
}

// SetGuardrail changes the session's guardrail during play, as a lab
// experiment: every block that keeps to it takes the new one from its next
// call, and what was done stays. It is stored with the spec, so a resumed
// session keeps it; the resolved guardrail clears the edit.
func (s *Session) SetGuardrail(text string) error {
	s.wiring.SetGuardrail(text)
	s.mu.Lock()
	if text == s.spec.Guardrail {
		s.spec.GuardrailEdit = nil
	} else {
		s.spec.GuardrailEdit = &text
	}
	s.mu.Unlock()
	s.checkpoint()
	return nil
}

// SetPrompt changes one of the genre's prompts during play: the blocks that
// run on it take the new text from their next call. The text is stored with
// the spec as an override, so a resumed session runs on it; the genre's own
// text ends the override.
func (s *Session) SetPrompt(name, text string) error {
	if err := s.wiring.SetPrompt(name, text); err != nil {
		return err
	}
	s.mu.Lock()
	overrides := maps.Clone(s.spec.PromptOverride)
	if overrides == nil {
		overrides = map[string]string{}
	}
	if s.wiring.Edited(name) {
		overrides[name] = text
	} else {
		delete(overrides, name)
	}
	s.spec.PromptOverride = overrides
	s.mu.Unlock()
	s.checkpoint()
	return nil
}

// Adapt takes the platform's current offers, as a share changed while the game
// runs; a platform may pass them before every turn. Offers with errors are
// left out. The stored preference is fitted to the rest: a tier or toggle no
// longer allowed gives way, and a feature the player loses is reported by
// code (ErrorFeaturesReduced). Offers that leave the session as it is change
// nothing. A session never changes platform: if none of the offers runs on it, or
// what remains no longer meets the genre's needs, the session ends with an
// error.
func (s *Session) Adapt(offers []Offer) error {
	err := s.adapt(offers)
	s.flush()
	if err != nil {
		s.endAfterDelivery()
	}
	return err
}

// adapt does Adapt's work under the lock; a hard failure is returned for Adapt
// to end the session once the error has been delivered.
func (s *Session) adapt(offers []Offer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offers = offers

	settled, fail := fit(*s.spec.Preference, offers, soundOffers(offers), s.spec.Subgenre)
	if fail != "" {
		// Told as at start-up: the offers at hand cannot run this game. Why is
		// for whoever debugs.
		s.journal.Fail(JournalSession, "adapt", fail)
		if blob, err := json.Marshal(Refusal{Problem: ProblemGenre, Message: fail}); err == nil {
			s.post(SessionEvent{Stream: "problem", Value: string(blob)})
		}
		return errors.New(fail)
	}
	if settled.offer.ID == s.settled.offer.ID && settled.Choice == s.settled.Choice {
		// Nothing changes for the session: the adapters stay, and so does
		// the story thread's continuation.
		s.settled.offer = settled.offer
		return nil
	}
	s.reportLost(s.settled.Toggles, settled.Toggles)
	s.reportLowered(s.settled.Tier, settled.Tier)
	s.settled = &settled
	s.equip()
	s.applySwitches()
	s.announce()
	return nil
}

// reportLost tells the player of the toggles had that the settled ones leave
// out, by code with the toggles' names as its text, so the playback-engine
// says what went: pictures, sound or both. Called with mu held.
func (s *Session) reportLost(had, settled Toggles) {
	lost := had.Beyond(settled)
	if len(lost) == 0 {
		return
	}
	names := make([]string, len(lost))
	for i, toggle := range lost {
		names[i] = string(toggle)
	}
	s.post(errorEvent(ErrorReport{Code: ErrorFeaturesReduced, Text: strings.Join(names, ",")}))
}

// reportLowered tells the player of a tier below the one had, by code with
// both tiers as its params, so the playback-engine names them. A tier that
// rises again is no news. Called with mu held.
func (s *Session) reportLowered(had, settled Tier) {
	if tierRank(settled) >= tierRank(had) {
		return
	}
	s.post(errorEvent(ErrorReport{
		Code:   ErrorTierLowered,
		Params: map[string]string{"from": string(had.Normal()), "to": string(settled.Normal())},
	}))
}

// errorEvent is an error report on the `error` stream.
func errorEvent(report ErrorReport) SessionEvent {
	blob, _ := json.Marshal(report) // a struct of strings always marshals
	return SessionEvent{Stream: "error", Value: string(blob)}
}

// start settles the session and runs the game. The preference is what it
// settled on unless the spec already carried one, which stays the wish.
// Called with mu held, once.
func (s *Session) start(settled settlement) {
	s.settled = &settled
	if s.spec.Preference == nil {
		s.spec.Preference = &Preference{Platform: settled.offer.Platform, Offer: settled.offer.ID, Choice: settled.Choice}
	}
	s.usage.price(settled.offer.Platform)
	s.equip()
	s.applySwitches()
	s.announce()
	s.journal.Note(JournalSession, "settled", fmt.Sprintf("%s, tier %s", settled.offer.Platform, settled.Choice.Tier))
	s.wiring.Graph.Start(s.ctx)
}

// equip puts the settled offer's adapters in the slots the blocks call, and
// closes those they replace.
func (s *Session) equip() {
	settled := *s.settled
	settled.offer.Keys = s.keys.watch(settled.offer.Keys)
	kit, err := s.spec.adapters(settled)
	if err != nil {
		s.post(errorEvent(ErrorReport{Code: ErrorEquipFailed, Text: err.Error()}))
		return
	}
	s.kit.close()
	s.kit = kit
	s.slots.voices.Set(kit.voices, s.settled.offer.Voices)
	s.slots.live.Set(kit.live)
	s.slots.tool.Set(kit.tool)
	s.slots.image.Set(kit.image)
	s.slots.hearing.Set(kit.hearing)
}

// applySwitches sets every switchable block from the settled toggles, and
// the story thread's model: the speaking one while narration is on. A change
// of model applies from the next call, which opens a fresh provider thread
// seeded with the transcript, as a continuation holds only on the model, and
// the offer, that made it.
func (s *Session) applySwitches() {
	for toggle, blocks := range s.wiring.Switches {
		for _, block := range blocks {
			block.SetActive(s.settled.Toggles.Has(toggle))
		}
	}
	if story := s.kit.story(s.settled.Toggles.Has(ToggleAudioOut)); story != nil {
		s.slots.thread.Set(story, s.settled.offer.ID)
	}
}

// announce sends what the session settled on, so the player can show it and
// the platform can store the preference.
func (s *Session) announce() {
	view := s.settledView()
	blob, err := json.Marshal(view)
	if err != nil {
		return
	}
	s.post(SessionEvent{Stream: "settled", Value: string(blob)})
	// The preference may have changed, and the platform keeps it with the spec.
	s.checkpoint()
}

// settledView is the settlement on the wire, nil before the session settles. Called with mu held.
func (s *Session) settledView() *Settled {
	if s.settled == nil {
		return nil
	}
	return &Settled{
		Offer:      s.settled.offer.ID,
		Platform:   s.settled.offer.Platform,
		Choice:     s.settled.Choice,
		Preference: *s.spec.Preference,
	}
}

// post queues an event while mu is held; flush hands it to the sender once mu
// is released.
func (s *Session) post(ev SessionEvent) { s.pending = append(s.pending, ev) }

// flush hands the queued events to the sender, in order. It never waits on
// the stream: a send can wait on a full stream nobody reads, and neither the
// session nor the caller that changed it may wait with it. Called without mu.
func (s *Session) flush() {
	s.mu.Lock()
	pending := s.pending
	s.pending = nil
	s.mu.Unlock()
	if len(pending) == 0 {
		return
	}
	s.out.mu.Lock()
	s.out.queue = append(s.out.queue, pending...)
	s.out.mu.Unlock()
	s.out.wake()
}

// endAfterDelivery ends the session once everything queued has been delivered,
// so a hard failure's error reaches the player before the session goes.
func (s *Session) endAfterDelivery() {
	s.out.mu.Lock()
	s.out.ending = true
	s.out.mu.Unlock()
	s.out.wake()
}

// outbox holds events for the sender, which delivers them in order.
type outbox struct {
	mu     sync.Mutex
	queue  []SessionEvent
	ending bool
	ready  chan struct{}
}

func (o *outbox) wake() {
	select {
	case o.ready <- struct{}{}:
	default:
	}
}

// deliver is the sender: it emits queued events in order until the session ends.
func (s *Session) deliver() {
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.out.ready:
		}
		for {
			s.out.mu.Lock()
			queue, ending := s.out.queue, s.out.ending
			s.out.queue = nil
			s.out.mu.Unlock()
			if len(queue) == 0 {
				if ending {
					s.once.Do(s.cancel)
					return
				}
				break
			}
			for _, ev := range queue {
				s.emit(ev)
			}
		}
	}
}

// emit puts one event on the stream and in the history. Only the sender calls it.
func (s *Session) emit(ev SessionEvent) {
	s.log(ev)
	s.hub.publish(ev)
}

// playing refuses play once the game is over.
func (s *Session) playing() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.over != nil {
		return &Refusal{Problem: ProblemOver, Message: "the game is over: " + string(s.over.Reason)}
	}
	return nil
}

// Preference is the player's current wish, for whoever stores the session.
func (s *Session) Preference() *Preference {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.spec.Preference == nil {
		return nil
	}
	pref := *s.spec.Preference
	return &pref
}

// modelTypes is the model types the toggles that are on add.
func modelTypes(t Toggles) []ModelType {
	var out []ModelType
	for _, toggle := range t.On() {
		out = append(out, toggle.ModelType())
	}
	return out
}
