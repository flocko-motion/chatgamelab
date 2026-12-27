package testing

import (
	"slices"
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// GenreSwitchesTestSuite checks what the site offers of the genres (#738):
// the admin switches each half, live or rounds, on and off, and each extra of
// a half, such as the avatar (#745). Off, nothing new starts in it, and
// nothing that exists is lost.
type GenreSwitchesTestSuite struct {
	testutil.BaseSuite
}

func TestGenreSwitchesSuite(t *testing.T) {
	s := &GenreSwitchesTestSuite{}
	s.SuiteName = "Genre Switches"
	suite.Run(t, s)
}

// Every switch is back at its default after a test, as the tests share the
// site.
func (s *GenreSwitchesTestSuite) TearDownTest() {
	s.switches(true, "adventure-rounds", "npc-live", "npc-rounds", "discussion-live")
	s.switches(false, "npc-live.avatar")
}

func (s *GenreSwitchesTestSuite) switches(on bool, ids ...string) testutil.SystemSettings {
	s.T().Helper()
	return Must(s.DevUser().Switch(on, ids...))
}

// off is the switches that are off in the settings, in order.
func off(settings testutil.SystemSettings) []string {
	ids := []string{}
	for id, on := range settings.Switches {
		if !on {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// player is a fresh player with a key that runs every genre, and a game of
// theirs whose genre, npc, plays live and in rounds.
func (s *GenreSwitchesTestSuite) player() (*testutil.UserClient, string) {
	s.T().Helper()
	user := s.CreateUser(testutil.Unique("genres"))
	Must(user.AddApiKey(testutil.Unique("mock-genres"), "Key", "mock"))
	return user, Must(user.UploadGame("bridge-troll")).Id.String()
}

// offered is the halves the genres list says new sessions may play.
func (s *GenreSwitchesTestSuite) offered(user *testutil.UserClient) []string {
	s.T().Helper()
	halves := []string{}
	for _, genre := range Must(user.ListGenres()) {
		for _, half := range genre.Subgenres {
			if half.Available {
				halves = append(halves, string(half.Id))
			}
		}
	}
	return halves
}

// A site offers every half until its admin switches one off, which leaves
// the others as they are.
func (s *GenreSwitchesTestSuite) TestEveryHalfIsOnUntilTheAdminSwitchesItOff() {
	user, _ := s.player()
	s.Equal([]string{"npc-live.avatar"}, off(Must(s.DevUser().GetSystemSettings())), "an experimental extra is off")
	s.Equal([]string{"adventure-rounds", "npc-live", "npc-rounds", "discussion-live"}, s.offered(user))

	s.switches(false, "npc-live")
	s.Equal([]string{"discussion-live", "npc-live", "npc-live.avatar"}, off(s.switches(false, "discussion-live")))
	s.Equal([]string{"adventure-rounds", "npc-rounds"}, s.offered(user))

	s.Equal([]string{"discussion-live", "npc-live.avatar"}, off(s.switches(true, "npc-live")))
}

// Only the admin switches, and only what the genres have.
func (s *GenreSwitchesTestSuite) TestOnlyTheAdminSwitches() {
	user, _ := s.player()
	_, err := user.Switch(false, "npc-live")
	s.Forbidden(err)
	_, err = s.DevUser().Switch(false, "npc-live", "chess-live")
	s.Refused(err, testutil.CodeValidation)
	s.Equal([]string{"npc-live.avatar"}, off(Must(s.DevUser().GetSystemSettings())), "all or none")
}

// With one half off, a game plays in the other: the start panel has no
// choice to make, and a start asking for the half that is off gets the other.
func (s *GenreSwitchesTestSuite) TestWithOneHalfOffAGamePlaysInTheOther() {
	user, game := s.player()
	for off, other := range map[string]string{"live": "rounds", "rounds": "live"} {
		s.switches(false, "npc-"+off)

		s.Equal(testutil.Playable, Must(user.ReadGame(game)).Playability)
		halves := Must(user.GamePlayOptions(game)).Offers[0].Option.Halves
		s.Require().Len(halves, 1)
		s.Equal(other, string(halves[0].Mode))

		for _, asked := range []string{"", off} {
			id := Must(user.CreateSession(testutil.ForGame(game).InMode(asked)))
			s.Equal("npc-"+other, Must(user.SessionTopology(id)).Name, "asked for %q", asked)
		}
		s.switches(true, "npc-"+off)
	}
}

// With every half off, an existing game stays, readable and editable, and
// says why it does not start: in the app and on a share link alike.
func (s *GenreSwitchesTestSuite) TestAGameOfAGenreSwitchedOffStaysButDoesNotStart() {
	user, game := s.player()
	key := Must(user.AddApiKey(testutil.Unique("mock-share"), "Share key", "mock"))
	link := Must(user.CreateGameShare(game, key.Id.String(), nil)).Token
	s.switches(false, "npc-live", "npc-rounds")

	s.Equal(testutil.CodeSwitchedOff, Must(user.ReadGame(game)).Playability)
	// A game file carries its genre; it is stored as ever.
	uploaded := Must(user.UploadGame("marktfrau-de"))
	uploaded.Name = testutil.Unique("Renamed")
	s.Equal(uploaded.Name, Must(user.UpdateGame(uploaded.Id.String(), uploaded)).Name)

	_, err := user.CreateSession(testutil.ForGame(game))
	s.Refused(err, testutil.CodeSwitchedOff)
	_, err = user.GamePlayOptions(game)
	s.Refused(err, testutil.CodeSwitchedOff)

	s.Equal(testutil.CodeSwitchedOff, Must(s.Public().GuestGetGameInfo(link)).Playability)
	_, err = s.Public().CreateSession(testutil.ForShare(link))
	s.Refused(err, testutil.CodeSwitchedOff)
}

// A player without a key hears that the genre is off, not that a key is
// missing.
func (s *GenreSwitchesTestSuite) TestTheSwitchIsTheReasonEvenWithoutAKey() {
	user := s.CreateUser(testutil.Unique("genres-nokey"))
	game := Must(user.UploadGame("bridge-troll")).Id.String()
	s.Equal(testutil.CodeNoKey, Must(user.ReadGame(game)).Playability)

	s.switches(false, "npc-live", "npc-rounds")
	s.Equal(testutil.CodeSwitchedOff, Must(user.ReadGame(game)).Playability)
}

// A session goes on in its half after the half is switched off, also once
// the server restarted.
func (s *GenreSwitchesTestSuite) TestASessionGoesOnInAHalfSwitchedOffSince() {
	user, game := s.player()
	id := Must(user.CreateSession(testutil.ForGame(game).InMode("rounds")))
	Must(user.SettledState(id))
	s.switches(false, "npc-live", "npc-rounds")

	s.NoError(user.Say(id, "Good evening, troll."))
	s.RestartBackend()
	s.Equal("npc-rounds", Must(user.SessionTopology(id)).Name)
	s.NoError(user.Say(id, "Are you still there?"))
}

// The avatar is one more way to show a live conversation, for sessions that
// start while it is on; one under way keeps what it started with.
func (s *GenreSwitchesTestSuite) TestTheAvatarIsOfferedOnlyWhileItIsOn() {
	user, game := s.player()
	displays := func(id string) []string {
		s.T().Helper()
		options := Must(user.SessionTopology(id)).Display
		s.Require().NotNil(options)
		s.Require().Len(*options, 1)
		return (*options)[0].Values
	}
	start := func() string { return Must(user.CreateSession(testutil.ForGame(game).InMode("live"))) }

	s.Equal([]string{"subtitles", "dialogue"}, displays(start()))
	s.switches(true, "npc-live.avatar")
	with := start()
	s.Equal([]string{"subtitles", "dialogue", "avatar"}, displays(with))

	s.switches(false, "npc-live.avatar")
	s.RestartBackend()
	s.Equal([]string{"subtitles", "dialogue", "avatar"}, displays(with))
}
