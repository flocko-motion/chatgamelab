package testing

import (
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// GenreSwitchesTestSuite checks what the site offers of the genres (#738):
// the admin switches each half, live or rounds, on and off. Off, nothing new
// starts in it, and nothing that exists is lost.
type GenreSwitchesTestSuite struct {
	testutil.BaseSuite
}

func TestGenreSwitchesSuite(t *testing.T) {
	s := &GenreSwitchesTestSuite{}
	s.SuiteName = "Genre Switches"
	suite.Run(t, s)
}

// Every half is on again after a test, as the tests share the site.
func (s *GenreSwitchesTestSuite) TearDownTest() {
	s.switchHalves(true, "adventure-rounds", "npc-live", "npc-rounds", "discussion-live")
}

func (s *GenreSwitchesTestSuite) switchHalves(on bool, halves ...string) testutil.SystemSettings {
	s.T().Helper()
	return Must(s.DevUser().SwitchHalves(on, halves...))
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
func (s *GenreSwitchesTestSuite) TestEverythingIsOnUntilTheAdminSwitchesItOff() {
	user, _ := s.player()
	s.Empty(Must(s.DevUser().GetSystemSettings()).SwitchedOffHalves)
	s.Equal([]string{"adventure-rounds", "npc-live", "npc-rounds", "discussion-live"}, s.offered(user))

	s.switchHalves(false, "npc-live")
	s.ElementsMatch([]string{"npc-live", "discussion-live"}, s.switchHalves(false, "discussion-live").SwitchedOffHalves)
	s.Equal([]string{"adventure-rounds", "npc-rounds"}, s.offered(user))

	s.Equal([]string{"discussion-live"}, s.switchHalves(true, "npc-live").SwitchedOffHalves)
}

// Only the admin switches, and only halves there are.
func (s *GenreSwitchesTestSuite) TestOnlyTheAdminSwitches() {
	user, _ := s.player()
	_, err := user.SwitchHalves(false, "npc-live")
	s.Forbidden(err)
	_, err = s.DevUser().SwitchHalves(false, "npc-live", "chess-live")
	s.Refused(err, testutil.CodeValidation)
	s.Empty(Must(s.DevUser().GetSystemSettings()).SwitchedOffHalves, "all or none")
}

// With one half off, a game plays in the other: the start panel has no
// choice to make, and a start asking for the half that is off gets the other.
func (s *GenreSwitchesTestSuite) TestWithOneHalfOffAGamePlaysInTheOther() {
	user, game := s.player()
	for off, other := range map[string]string{"live": "rounds", "rounds": "live"} {
		s.switchHalves(false, "npc-"+off)

		s.Equal(testutil.Playable, Must(user.ReadGame(game)).Playability)
		halves := Must(user.GamePlayOptions(game)).Offers[0].Option.Halves
		s.Require().Len(halves, 1)
		s.Equal(other, string(halves[0].Mode))

		for _, asked := range []string{"", off} {
			id := Must(user.CreateSession(testutil.ForGame(game).InMode(asked)))
			s.Equal("npc-"+other, Must(user.SessionTopology(id)).Name, "asked for %q", asked)
		}
		s.switchHalves(true, "npc-"+off)
	}
}

// With every half off, an existing game stays, readable and editable, and
// says why it does not start: in the app and on a share link alike.
func (s *GenreSwitchesTestSuite) TestAGameOfAGenreSwitchedOffStaysButDoesNotStart() {
	user, game := s.player()
	key := Must(user.AddApiKey(testutil.Unique("mock-share"), "Share key", "mock"))
	link := Must(user.CreateGameShare(game, key.Id.String(), nil)).Token
	s.switchHalves(false, "npc-live", "npc-rounds")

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

	s.switchHalves(false, "npc-live", "npc-rounds")
	s.Equal(testutil.CodeSwitchedOff, Must(user.ReadGame(game)).Playability)
}

// A session goes on in its half after the half is switched off, also once
// the server restarted.
func (s *GenreSwitchesTestSuite) TestASessionGoesOnInAHalfSwitchedOffSince() {
	user, game := s.player()
	id := Must(user.CreateSession(testutil.ForGame(game).InMode("rounds")))
	Must(user.SettledState(id))
	s.switchHalves(false, "npc-live", "npc-rounds")

	s.NoError(user.Say(id, "Good evening, troll."))
	s.RestartBackend()
	s.Equal("npc-rounds", Must(user.SessionTopology(id)).Name)
	s.NoError(user.Say(id, "Are you still there?"))
}
