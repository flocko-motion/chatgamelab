package engine

import (
	"reflect"
	"slices"
	"testing"

	"engine/internal/adapters"
)

// A genre holds a live and a rounds half, which play the same game; a genre
// may offer one of them for now.
func TestGenresComeInPairs(t *testing.T) {
	if got, want := Genres(), []Genre{GenreAdventure, GenreNPC, GenreDiscussion}; !slices.Equal(got, want) {
		t.Errorf("Genres() = %v, want %v", got, want)
	}
	pairs := map[Genre][]Subgenre{
		GenreAdventure:  {SubgenreAdventureRounds},
		GenreNPC:        {SubgenreNPCLive, SubgenreNPCRounds},
		GenreDiscussion: {SubgenreDiscussionLive},
	}
	for g, want := range pairs {
		if got := g.Subgenres(); !slices.Equal(got, want) {
			t.Errorf("%s.Subgenres() = %v, want %v", g, got, want)
		}
		for _, sub := range want {
			if sub.Genre() != g {
				t.Errorf("%s.Genre() = %q, want %q", sub, sub.Genre(), g)
			}
		}
	}
	modes := map[Subgenre]Mode{
		SubgenreAdventureRounds: ModeRounds, SubgenreNPCLive: ModeLive,
		SubgenreNPCRounds: ModeRounds, SubgenreDiscussionLive: ModeLive,
	}
	for sub, want := range modes {
		if sub.Mode() != want {
			t.Errorf("%s.Mode() = %q, want %q", sub, sub.Mode(), want)
		}
	}
}

func TestGenresFollowFromToggles(t *testing.T) {
	everything := Toggles{Images: true, AudioOut: true, AudioIn: true, AudioLive: true}
	cases := []struct {
		name      string
		toggles   Toggles
		genres    []Genre
		subgenres []Subgenre
	}{
		{"nothing on", Toggles{}, []Genre{GenreAdventure, GenreNPC}, []Subgenre{SubgenreAdventureRounds, SubgenreNPCRounds}},
		{"images only", Toggles{Images: true}, []Genre{GenreAdventure, GenreNPC}, []Subgenre{SubgenreAdventureRounds, SubgenreNPCRounds}},
		// The live genre's picture comes from the gallery, so it needs no image model.
		{"live only", Toggles{AudioLive: true}, []Genre{GenreAdventure, GenreNPC, GenreDiscussion},
			[]Subgenre{SubgenreAdventureRounds, SubgenreNPCLive, SubgenreNPCRounds, SubgenreDiscussionLive}},
		{"everything", everything, []Genre{GenreAdventure, GenreNPC, GenreDiscussion},
			[]Subgenre{SubgenreAdventureRounds, SubgenreNPCLive, SubgenreNPCRounds, SubgenreDiscussionLive}},
	}
	for _, c := range cases {
		if got := PlayableGenres(c.toggles); !slices.Equal(got, c.genres) {
			t.Errorf("%s: genres %v, want %v", c.name, got, c.genres)
		}
		if got := PlayableSubgenres(c.toggles); !slices.Equal(got, c.subgenres) {
			t.Errorf("%s: subgenres %v, want %v", c.name, got, c.subgenres)
		}
	}
}

// The player picks live or rounds where both fit the offers; where one
// fits, it plays, whatever was asked, as a mode is a wish and never a lock.
func TestPickSubgenre(t *testing.T) {
	live := MockOffer()
	plain := Offer{Platform: PlatformMock, ID: "plain", Caveats: Caveats{
		Allow:   map[Tier]Toggles{TierMedium: {Images: true}},
		Default: Choice{Tier: TierMedium, Toggles: Toggles{Images: true}},
	}}
	cases := []struct {
		name    string
		genre   Genre
		mode    Mode
		offers  []Offer
		want    Subgenre
		problem Problem
	}{
		{"both fit, none asked", GenreNPC, "", []Offer{live}, SubgenreNPCLive, ""},
		{"both fit, live asked", GenreNPC, ModeLive, []Offer{live}, SubgenreNPCLive, ""},
		{"both fit, rounds asked", GenreNPC, ModeRounds, []Offer{live}, SubgenreNPCRounds, ""},
		{"only rounds fits", GenreNPC, "", []Offer{plain}, SubgenreNPCRounds, ""},
		{"live asked, only rounds fits", GenreNPC, ModeLive, []Offer{plain}, SubgenreNPCRounds, ""},
		{"one half", GenreAdventure, "", []Offer{live}, SubgenreAdventureRounds, ""},
		{"the missing half asked", GenreAdventure, ModeLive, []Offer{live}, SubgenreAdventureRounds, ""},
		{"no half fits", GenreDiscussion, "", []Offer{plain}, "", ProblemGenre},
		{"either offer", GenreNPC, "", []Offer{plain, live}, SubgenreNPCLive, ""},
	}
	for _, c := range cases {
		got, err := PickSubgenre(c.genre, c.mode, c.offers)
		if c.problem != "" {
			if err == nil || RefusalOf(err).Problem != c.problem {
				t.Errorf("%s: err %v, want problem %q", c.name, err, c.problem)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	if _, err := PickSubgenre("chess", "", []Offer{live}); err == nil {
		t.Error("an unknown genre was picked from")
	}
}

// A half switched off is never picked, whatever was asked; what is left
// decides whether the offers fit, and with nothing left the refusal says the
// genre is switched off, not that a key cannot run it.
func TestPickSubgenreLeavesOutHalvesSwitchedOff(t *testing.T) {
	live := MockOffer()
	plain := Offer{Platform: PlatformMock, ID: "plain", Caveats: Caveats{
		Allow:   map[Tier]Toggles{TierMedium: {Images: true}},
		Default: Choice{Tier: TierMedium, Toggles: Toggles{Images: true}},
	}}
	cases := []struct {
		name    string
		mode    Mode
		offers  []Offer
		off     []Subgenre
		want    Subgenre
		problem Problem
	}{
		{"live off", "", []Offer{live}, []Subgenre{SubgenreNPCLive}, SubgenreNPCRounds, ""},
		{"live off, live asked", ModeLive, []Offer{live}, []Subgenre{SubgenreNPCLive}, SubgenreNPCRounds, ""},
		{"rounds off, rounds asked", ModeRounds, []Offer{live}, []Subgenre{SubgenreNPCRounds}, SubgenreNPCLive, ""},
		{"rounds off, the key runs no live", "", []Offer{plain}, []Subgenre{SubgenreNPCRounds}, "", ProblemGenre},
		{"another genre off", "", []Offer{live}, []Subgenre{SubgenreAdventureRounds}, SubgenreNPCLive, ""},
		{"both off", "", []Offer{live}, []Subgenre{SubgenreNPCLive, SubgenreNPCRounds}, "", ProblemSwitchedOff},
		{"both off, no offer", "", nil, []Subgenre{SubgenreNPCLive, SubgenreNPCRounds}, "", ProblemSwitchedOff},
	}
	for _, c := range cases {
		got, err := PickSubgenre(GenreNPC, c.mode, c.offers, c.off...)
		if c.problem != "" {
			if err == nil || RefusalOf(err).Problem != c.problem {
				t.Errorf("%s: err %v, want problem %q", c.name, err, c.problem)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

// Every half stays listed, as existing games need its details; one switched
// off is marked, and the genre needs what its other half does.
func TestGenreListMarksHalvesSwitchedOff(t *testing.T) {
	for _, info := range GenreList(nil) {
		for _, half := range info.Subgenres {
			if !half.Available {
				t.Errorf("%s is not available with nothing switched off", half.ID)
			}
		}
	}
	for _, info := range GenreList(Switches{"npc-rounds": false, "discussion-live": false}) {
		switch info.ID {
		case GenreNPC:
			if len(info.Subgenres) != 2 || !info.Subgenres[0].Available || info.Subgenres[1].Available {
				t.Errorf("npc halves %+v, want live available, rounds not", info.Subgenres)
			}
			if !slices.Equal(info.Needs, []Toggle{ToggleAudioLive}) {
				t.Errorf("npc needs %v, want audio-live: only live is left", info.Needs)
			}
		case GenreDiscussion:
			if len(info.Subgenres) != 1 || info.Subgenres[0].Available {
				t.Errorf("discussion halves %+v, want live, not available", info.Subgenres)
			}
			if !slices.Equal(info.Needs, []Toggle{ToggleAudioLive}) {
				t.Errorf("discussion needs %v, want audio-live", info.Needs)
			}
		}
	}
}

func TestCatalogueListsItsPlatforms(t *testing.T) {
	var ids []Platform
	for _, p := range Platforms() {
		ids = append(ids, p.ID)
	}
	if want := []Platform{PlatformOpenAI, PlatformMistral, PlatformMock}; !slices.Equal(ids, want) {
		t.Errorf("platforms = %v, want %v", ids, want)
	}

	mock := Platforms()[2]
	if mock.UserKeys {
		t.Error("the mock takes no key")
	}
	if mock.Toggles != (Toggles{Images: true, AudioOut: true, AudioIn: true, AudioLive: true}) {
		t.Errorf("mock toggles = %+v, want every one on", mock.Toggles)
	}
}

// Tiers decide quality, never whether a feature exists: every tier of every
// platform names a model for exactly the types its toggles enable.
func TestEveryTierNamesAModelPerEnabledType(t *testing.T) {
	for _, p := range Platforms() {
		var tiers []Tier
		for _, tier := range p.Tiers {
			tiers = append(tiers, tier.Tier)
			if tier.Label != tier.Tier.Label() {
				t.Errorf("%s/%s: label %q", p.ID, tier.Tier, tier.Label)
			}

			want := p.Toggles.ModelTypes()
			for _, kind := range want {
				if tier.Models[kind].Name == "" {
					t.Errorf("%s/%s: no %s model", p.ID, tier.Tier, kind)
				}
			}
			for kind := range tier.Models {
				if !slices.Contains(want, kind) {
					t.Errorf("%s/%s: lists a %s model its toggles leave off", p.ID, tier.Tier, kind)
				}
			}
		}
		if !slices.Equal(tiers, adapters.Tiers()) {
			t.Errorf("%s: tiers = %v, want %v", p.ID, tiers, adapters.Tiers())
		}
	}
}

func TestAcceptsKeys(t *testing.T) {
	for id, want := range map[Platform]bool{
		PlatformOpenAI:  true,
		PlatformMistral: true,
		PlatformMock:    false,
		"ionos":         false,
		"":              false,
	} {
		if got := AcceptsKeys(id); got != want {
			t.Errorf("AcceptsKeys(%q) = %v, want %v", id, got, want)
		}
	}
}

// A caller holds a copy: changing what Platforms returned leaves the tier
// tables, and the next caller's copy, as they were.
func TestPlatformsAreCopies(t *testing.T) {
	for _, p := range Platforms() {
		for _, tier := range p.Tiers {
			for kind, model := range tier.Models {
				for name := range model.Params {
					model.Params[name] = "tampered"
				}
				model.Name = "tampered"
				tier.Models[kind] = model
			}
		}
	}

	for _, p := range Platforms() {
		for _, tier := range p.Tiers {
			for kind, model := range tier.Models {
				if model.Name == "tampered" {
					t.Errorf("%s/%s/%s: name changed through a copy", p.ID, tier.Tier, kind)
				}
				for name, value := range model.Params {
					if value == "tampered" {
						t.Errorf("%s/%s/%s: param %s changed through a copy", p.ID, tier.Tier, kind, name)
					}
				}
			}
		}
	}

	entry, _ := catalogueEntry(PlatformOpenAI)
	models, err := entry.Models(TierLow)
	if err != nil {
		t.Fatal(err)
	}
	models[ModelSpeech].Params[adapters.ParamVoice] = "tampered"
	again, _ := entry.Models(TierLow)
	if again[ModelSpeech].Params[adapters.ParamVoice] == "tampered" {
		t.Error("a tier's model set shares its parameters with the table")
	}
}

// The code's tables hold together, before any admin's overrides: every model
// a tier names is in the model table, takes and makes what its work needs,
// and a model a story thread runs on has a context window (catalogueProblems,
// the same check every admin change passes).
func TestCodeCatalogueHoldsTogether(t *testing.T) {
	for _, p := range defaultEntries() {
		for _, problem := range catalogueProblems(p) {
			t.Error(problem)
		}
	}
}

// Every entry of the code's model table says when and where its price, and
// its window if it has one, was read.
func TestCodeModelFactsAreSourced(t *testing.T) {
	for _, p := range defaultEntries() {
		for name, facts := range p.Facts {
			if facts.Read == "" || facts.Source == "" {
				t.Errorf("%s: %s's price says neither when nor where it was read", p.ID, name)
			}
			if facts.Window > 0 && (facts.WindowRead == "" || facts.WindowSource == "") {
				t.Errorf("%s: %s's window says neither when nor where it was read", p.ID, name)
			}
		}
	}
}

// The check finds each way tables can fall apart.
func TestCatalogueProblemsFindsEachFault(t *testing.T) {
	base := func() adapters.Platform { return defaultEntries()[0].Clone() }
	for name, broken := range map[string]func(p *adapters.Platform){
		"model not in the table": func(p *adapters.Platform) {
			m := p.Tiers[0].Models[ModelStory]
			m.Name = "nowhere"
			p.Tiers[0].Models[ModelStory] = m
		},
		"hearing model hears no audio": func(p *adapters.Platform) {
			name := p.Tiers[0].Models[ModelHearing].Name
			f := p.Facts[name]
			f.In = []Medium{adapters.MediumText}
			p.Facts[name] = f
		},
		"story model without a window": func(p *adapters.Platform) {
			name := p.Tiers[0].Models[ModelStory].Name
			f := p.Facts[name]
			f.Window = 0
			p.Facts[name] = f
		},
	} {
		p := base()
		broken(&p)
		if len(catalogueProblems(p)) == 0 {
			t.Errorf("%s: not found", name)
		}
	}
}

// An editor offers a genre's own fields, the same for both halves: an NPC
// is one character's voice, with no status, and the image style its cover is
// drawn in; an Adventure has all of them, and its narrator a voice.
func TestGenresNameTheirFields(t *testing.T) {
	fields := map[Genre][]GameField{}
	for _, g := range GenreList(nil) {
		fields[g.ID] = g.Fields
	}
	npc := fields[GenreNPC]
	if !slices.Contains(npc, FieldVoiceStyle) || !slices.Contains(npc, FieldImageStyle) || slices.Contains(npc, FieldStatusFields) {
		t.Errorf("npc fields: %v", npc)
	}
	adventure := fields[GenreAdventure]
	for _, want := range []GameField{FieldScenario, FieldGameStart, FieldImageStyle, FieldStatusFields, FieldVoiceStyle} {
		if !slices.Contains(adventure, want) {
			t.Errorf("adventure lacks %q: %v", want, adventure)
		}
	}
}

// GET genres lists each genre with its halves, the toggles each needs and
// its prompts; a genre needs what all its halves need.
func TestGenreListShowsThePairs(t *testing.T) {
	list := GenreList(nil)
	var npc *GenreInfo
	for i := range list {
		if list[i].ID == GenreNPC {
			npc = &list[i]
		}
	}
	if npc == nil {
		t.Fatalf("GenreList has no npc: %v", list)
	}
	if len(npc.Needs) != 0 {
		t.Errorf("npc needs %v, want none: npc-rounds runs without a toggle", npc.Needs)
	}
	if len(npc.Subgenres) != 2 {
		t.Fatalf("npc subgenres: %+v", npc.Subgenres)
	}
	liveHalf, rounds := npc.Subgenres[0], npc.Subgenres[1]
	if liveHalf.ID != SubgenreNPCLive || liveHalf.Mode != ModeLive || !slices.Equal(liveHalf.Needs, []Toggle{ToggleAudioLive}) {
		t.Errorf("live half: %+v", liveHalf)
	}
	if rounds.ID != SubgenreNPCRounds || rounds.Mode != ModeRounds || rounds.Needs == nil || len(rounds.Needs) != 0 {
		t.Errorf("rounds half: %+v", rounds)
	}
	if len(liveHalf.Prompts) == 0 || len(rounds.Prompts) == 0 {
		t.Error("a half lists no prompts")
	}
	for _, info := range list {
		if info.ID == GenreDiscussion && !slices.Equal(info.Needs, []Toggle{ToggleAudioLive}) {
			t.Errorf("discussion needs %v, want audio-live", info.Needs)
		}
	}
}

// Each half names the voices it speaks in, its voice slots, and what a game
// may choose for each: a built-in voice of a gender, or any the cast finds
// fitting; and a voice of its own only where the graph makes one. A genre's
// slots are its halves', a voice of one name being one slot: an NPC's
// character may have a voice of its own, which NPC-Live speaks in. An editor
// offers exactly these.
func TestGenresNameTheirVoiceSlots(t *testing.T) {
	builtin := []VoiceChoice{VoiceMale, VoiceFemale, VoiceAny}
	own := []VoiceChoice{VoiceMale, VoiceFemale, VoiceAny, VoiceCustom}
	want := map[Genre][]VoiceSlot{
		GenreAdventure:  {{Name: "narrator", Choices: builtin}},
		GenreNPC:        {{Name: "character", Choices: own}},
		GenreDiscussion: {{Name: "a", Choices: builtin}, {Name: "b", Choices: builtin}},
	}
	for _, info := range GenreList(nil) {
		if !reflect.DeepEqual(info.VoiceSlots, want[info.ID]) {
			t.Errorf("%s voice slots = %+v, want %+v", info.ID, info.VoiceSlots, want[info.ID])
		}
	}
	halves := map[Subgenre][]VoiceSlot{
		SubgenreNPCLive:   {{Name: "character", Choices: own}},
		SubgenreNPCRounds: {{Name: "character", Choices: builtin}},
	}
	for half, slots := range halves {
		if got := half.VoiceSlots(); !reflect.DeepEqual(got, slots) {
			t.Errorf("%s voice slots = %+v, want %+v", half, got, slots)
		}
	}
}

// A spec names its game's genre and the player's wish; the launch picks
// the half. A session stored before genres came in pairs named its half as
// its genre, and resumes as that half.
func TestSpecResolvesItsHalf(t *testing.T) {
	cases := []struct {
		spec  SessionSpec
		genre Genre
		half  Subgenre
	}{
		{SessionSpec{Genre: GenreNPC, Mode: ModeRounds}, GenreNPC, SubgenreNPCRounds},
		{SessionSpec{Subgenre: SubgenreNPCLive}, GenreNPC, SubgenreNPCLive},
		{SessionSpec{Genre: "npc-live"}, GenreNPC, SubgenreNPCLive},
		{SessionSpec{Genre: GenreAdventure}, GenreAdventure, SubgenreAdventureRounds},
		{SessionSpec{Genre: GenreDiscussion}, GenreDiscussion, SubgenreDiscussionLive},
	}
	for _, c := range cases {
		got, err := c.spec.resolved([]Offer{MockOffer()})
		if err != nil || got.Genre != c.genre || got.Subgenre != c.half {
			t.Errorf("%+v resolved to %s/%s, %v; want %s/%s", c.spec, got.Genre, got.Subgenre, err, c.genre, c.half)
		}
	}
	got, err := SessionSpec{Genre: GenreNPC}.resolved([]Offer{MockOffer()})
	if err != nil || got.Subgenre != SubgenreNPCLive {
		t.Errorf("both halves fitting and no wish: %s, %v; want the first half, live", got.Subgenre, err)
	}
	issues := Validate(SessionSpec{Genre: GenreAdventure, Subgenre: SubgenreNPCLive}, []Offer{MockOffer()})
	if !hasError(issues) {
		t.Error("a half of another genre passed")
	}
}
