package testing

import (
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// GameMadeByTestSuite checks what a game's card says about where it was made
// (#722): the organisation, the same for everyone who may see the card, and
// whether it was one of its workshops, which goes unnamed. An individual's
// game says nothing.
type GameMadeByTestSuite struct {
	testutil.BaseSuite
}

func TestGameMadeBySuite(t *testing.T) {
	s := &GameMadeByTestSuite{}
	s.SuiteName = "Game made by"
	suite.Run(t, s)
}

// organisation creates an organisation and answers its id and name.
func (s *GameMadeByTestSuite) organisation(name string) (id, fullName string) {
	org := Must(s.DevUser().CreateInstitution(testutil.Unique(name)))
	return org.Id.String(), org.Name
}

// join makes a user a member of an organisation in a role.
func (s *GameMadeByTestSuite) join(user *testutil.UserClient, org, role string) {
	invite := Must(s.DevUser().InviteToInstitution(org, role, user.ID))
	Must(user.AcceptInviteByToken(invite.Id.String()))
}

// publicGame is a public game of user's, written where they are now.
func (s *GameMadeByTestSuite) publicGame(user *testutil.UserClient) string {
	game := Must(user.UploadGame("alien-first-contact")).Id.String()
	Must(user.SetGamePublic(game, true))
	return game
}

// A game of an organisation's staff names the organisation to everyone.
func (s *GameMadeByTestSuite) TestAStaffMembersGameNamesTheirOrganisation() {
	org, name := s.organisation("Werkstatt")
	designer := s.CreateUser(testutil.Unique("designer"))
	s.join(designer, org, "staff")
	game := s.publicGame(designer)

	stranger := s.CreateUser(testutil.Unique("stranger"))
	for who, reader := range map[string]*testutil.UserClient{"designer": designer, "stranger": stranger} {
		card := Must(reader.ReadGame(game))
		s.Require().NotNil(card.MadeBy, who)
		s.Equal(name, card.MadeBy.Organisation, who)
		s.False(card.MadeBy.InWorkshop, who)
	}
	s.Equal(name, Must(stranger.GameInList(game)).MadeBy.Organisation, "lists say it too")
}

// An individual's game says nothing about where it was made.
func (s *GameMadeByTestSuite) TestAnIndividualsGameNamesNoOne() {
	designer := s.CreateUser(testutil.Unique("individual"))
	s.Nil(Must(designer.ReadGame(s.publicGame(designer))).MadeBy)
}

// A game written in a workshop names the workshop's organisation, also when
// its designer is staff of another one, whose people read the same.
func (s *GameMadeByTestSuite) TestAWorkshopGameNamesTheWorkshopsOrganisation() {
	org, name := s.organisation("Gastgeber")
	head := s.CreateUser(testutil.Unique("head"))
	s.join(head, org, "head")
	workshop := Must(head.CreateWorkshop(org, testutil.Unique("Secret workshop name"))).Id.String()
	invite := Must(head.CreateWorkshopInvite(workshop))
	designer := s.CreateUser(testutil.Unique("participant"))
	MustSucceed(designer.AcceptWorkshopInviteByToken(*invite.InviteToken))
	game := Must(designer.UploadGame("alien-first-contact")).Id.String()
	Must(head.SetGamePublic(game, true))

	other, _ := s.organisation("Andere")
	s.join(designer, other, "staff")
	colleague := s.CreateUser(testutil.Unique("colleague"))
	s.join(colleague, other, "staff")

	for who, reader := range map[string]*testutil.UserClient{"host": head, "designer's colleague": colleague} {
		card := Must(reader.ReadGame(game))
		s.Require().NotNil(card.MadeBy, who)
		s.Equal(name, card.MadeBy.Organisation, who)
		s.True(card.MadeBy.InWorkshop, who)
	}
}

// Whoever holds a share link sees the game's card without signing in: its
// genre, where it was made and its cover.
func (s *GameMadeByTestSuite) TestAShareLinkShowsTheCard() {
	org, name := s.organisation("Teilen")
	designer := s.CreateUser(testutil.Unique("sharer"))
	s.join(designer, org, "staff")
	key := Must(designer.AddApiKey(testutil.Unique("mock-made-by"), "Key", "mock"))
	game := Must(designer.UploadGame("alien-first-contact")).Id.String()
	token := Must(designer.CreateGameShare(game, key.Id.String(), nil)).Token

	info := Must(s.Public().GuestGetGameInfo(token))
	s.Equal("adventure", info.Genre)
	s.Require().NotNil(info.MadeBy)
	s.Equal(name, info.MadeBy.Organisation)
	s.Nil(info.CoverAt)
	_, err := s.Public().GuestGetCover(token)
	s.NotFound(err, "no cover yet")

	Must(designer.MakeCover(game, ""))
	s.NotNil(Must(s.Public().GuestGetGameInfo(token)).CoverAt)
	s.True(testutil.IsJPEG(Must(s.Public().GuestGetCover(token))), "the cover shows without signing in")
	_, err = s.Public().GuestGetCover("bogus-token-12345")
	s.NotFound(err, "a guessed token opens no cover")
}
