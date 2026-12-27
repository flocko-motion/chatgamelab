package engine

import "slices"

// Extra is something a half offers beyond itself that a platform may switch
// on or off, such as one still being tried out.
type Extra struct {
	// ID is its switch's, the half's ID and its own name.
	ID   string `json:"id"`
	Name string `json:"name"`
	// Available is whether new sessions have it.
	Available bool `json:"available"`
}

// ExtraAvatar is a head that speaks the character's lines, one more way to
// show the conversation. It is experimental, so off until switched on.
const ExtraAvatar = "avatar"

// extra declares one of a half's extras, and whether it is on by default.
type extra struct {
	name string
	on   bool
}

func (s Subgenre) extras() []extra {
	if s == SubgenreNPCLive {
		return []extra{{ExtraAvatar, false}}
	}
	return nil
}

func (s Subgenre) extraID(name string) string { return string(s) + "." + name }

// Switches are the genres' switches as a platform set them, by ID: a half's
// own, such as npc-live, on by default, and its extras', such as
// npc-live.avatar, each with the default its genre gives it. One not named
// has its default, so nil is every default.
type Switches map[string]bool

func (w Switches) on(id string, byDefault bool) bool {
	if set, ok := w[id]; ok {
		return set
	}
	return byDefault
}

// All is every switch the genres have and whether it is on.
func (w Switches) All() Switches {
	out := Switches{}
	for _, s := range Subgenres() {
		out[string(s)] = w.on(string(s), true)
		for _, e := range s.extras() {
			out[s.extraID(e.name)] = w.on(s.extraID(e.name), e.on)
		}
	}
	return out
}

// Known is whether the genres have every switch named.
func (w Switches) Known() bool {
	all := Switches(nil).All()
	for id := range w {
		if _, ok := all[id]; !ok {
			return false
		}
	}
	return true
}

// HalvesOff are the halves switched off.
func (w Switches) HalvesOff() []Subgenre {
	return slices.DeleteFunc(Subgenres(), func(s Subgenre) bool { return w.on(string(s), true) })
}

// ExtrasOn are the names of a half's extras that are on, for the spec of a
// new session.
func (w Switches) ExtrasOn(s Subgenre) []string {
	var out []string
	for _, e := range s.extras() {
		if w.on(s.extraID(e.name), e.on) {
			out = append(out, e.name)
		}
	}
	return out
}

// extrasOf lists a half's extras, never as null.
func (w Switches) extrasOf(s Subgenre) []Extra {
	out := []Extra{}
	for _, e := range s.extras() {
		id := s.extraID(e.name)
		out = append(out, Extra{ID: id, Name: e.name, Available: w.on(id, e.on)})
	}
	return out
}
