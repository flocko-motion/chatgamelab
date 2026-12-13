package testing

import (
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// PlayOptionsTestSuite tests the start panel's side of the platform: what a
// player may pick before a game starts, and that a pick holds for that
// session only.
type PlayOptionsTestSuite struct {
	testutil.BaseSuite
}

func TestPlayOptionsSuite(t *testing.T) {
	s := &PlayOptionsTestSuite{}
	s.SuiteName = "Play Options Tests"
	suite.Run(t, s)
}

// The start panel lists the key that pays, with the halves of the game's
// genre it runs and the tiers it allows.
func (s *PlayOptionsTestSuite) TestTheStartPanelListsTheKeyThatPays() {
	pia := s.CreateUser("options-pia")
	Must(pia.AddApiKey("mock-options-pia", "Pia's key", "mock"))
	game := Must(pia.UploadGame("bridge-troll"))

	options := Must(pia.GamePlayOptions(game.Id.String()))
	s.Require().Len(options.Offers, 1)
	offer := options.Offers[0]
	s.Equal("Pia's key", offer.KeyName)
	s.Equal("personal", offer.Source)
	s.Require().Len(offer.Option.Halves, 2, "the mock key runs both halves of npc")
	s.Equal("live", string(offer.Option.Halves[0].Mode), "live first")
	s.NotEmpty(offer.Option.Tiers)
}

// A game nobody can pay for is refused as its start would be.
func (s *PlayOptionsTestSuite) TestNoKeyIsRefusedLikeTheStart() {
	quinn := s.CreateUser("options-quinn")
	game := Must(quinn.UploadGame("bridge-troll"))

	_, err := quinn.GamePlayOptions(game.Id.String())
	s.Refused(err, testutil.CodeNoKey)
}

// The player's picks start the session; the next game starts from the
// defaults again.
func (s *PlayOptionsTestSuite) TestPicksHoldForOneSessionOnly() {
	ray := s.CreateUser("options-ray")
	Must(ray.AddApiKey("mock-options-ray", "Ray's key", "mock"))
	game := Must(ray.UploadGame("bridge-troll"))
	options := Must(ray.GamePlayOptions(game.Id.String()))
	offer := options.Offers[0].Option
	s.Require().NotEqual("low", string(offer.Default.Tier), "the pick must differ from the default to tell them apart")
	s.Require().True(offer.Default.Toggles.Images, "the default has pictures on")

	picked := Must(ray.CreateSession(testutil.ForGame(game.Id.String()).
		InMode("rounds").PaidBy(offer.Offer).AtTier("low").WithImages(false)))
	choice := Must(ray.SettledState(picked)).Settled.Choice
	s.Equal("low", string(choice.Tier), "the tier picked")
	s.False(choice.Toggles.Images, "pictures switched off")

	later := Must(ray.CreateSession(testutil.ForGame(game.Id.String()).InMode("rounds")))
	choice = Must(ray.SettledState(later)).Settled.Choice
	s.Equal(offer.Default.Tier, choice.Tier, "a later game starts at the default tier")
	s.Equal(offer.Default.Toggles.Images, choice.Toggles.Images, "and with the default pictures")
}

// A key the player can no longer pick gives way to the one that pays: a wish
// never stops a start.
func (s *PlayOptionsTestSuite) TestAKeyThatCannotPayGivesWay() {
	sam := s.CreateUser("options-sam")
	Must(sam.AddApiKey("mock-options-sam", "Sam's key", "mock"))
	game := Must(sam.UploadGame("bridge-troll"))

	id := Must(sam.CreateSession(testutil.ForGame(game.Id.String()).PaidBy("gone").AtTier("high")))
	s.NotNil(Must(sam.SettledState(id)).Settled)
}
