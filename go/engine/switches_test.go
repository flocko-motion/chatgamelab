package engine

import (
	"reflect"
	"testing"
)

// Untouched, every half is on and an experimental extra is off.
func TestSwitchesHaveTheGenresDefaults(t *testing.T) {
	want := Switches{
		"adventure-rounds": true, "npc-live": true, "npc-rounds": true, "discussion-live": true,
		"npc-live.avatar": false,
	}
	if got := Switches(nil).All(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if off := Switches(nil).HalvesOff(); len(off) != 0 {
		t.Errorf("switched off by default: %v", off)
	}
}

// What a platform set holds over the default, for a half and an extra alike.
func TestSwitchesSetHoldOverTheDefaults(t *testing.T) {
	set := Switches{"npc-rounds": false, "npc-live.avatar": true}
	if got, want := set.HalvesOff(), []Subgenre{SubgenreNPCRounds}; !reflect.DeepEqual(got, want) {
		t.Errorf("halves off %v, want %v", got, want)
	}
	if got, want := set.ExtrasOn(SubgenreNPCLive), []string{ExtraAvatar}; !reflect.DeepEqual(got, want) {
		t.Errorf("extras on %v, want %v", got, want)
	}
	if got := set.ExtrasOn(SubgenreDiscussionLive); got != nil {
		t.Errorf("a half without extras has %v", got)
	}
}

func TestSwitchesKnowTheirNames(t *testing.T) {
	if !(Switches{"npc-live": false, "npc-live.avatar": true}).Known() {
		t.Error("a half's and an extra's switch are not known")
	}
	if (Switches{"npc-rounds.avatar": true}).Known() {
		t.Error("a switch no genre has is known")
	}
}
