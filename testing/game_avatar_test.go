package testing

import (
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// GameAvatarTestSuite gives games' live characters heads: uploaded files,
// checked and kept with the game. Who may do so is the permission matrix's.
type GameAvatarTestSuite struct {
	testutil.BaseSuite
}

func TestGameAvatarSuite(t *testing.T) {
	s := &GameAvatarTestSuite{}
	s.SuiteName = "Game Avatar Tests"
	suite.Run(t, s)
}

// A character has no head until one is uploaded, and none once it is removed.
func (s *GameAvatarTestSuite) TestAHeadIsSetSeenAndRemoved() {
	admin, head := s.DevUser(), testutil.AvatarHead()
	game := Must(admin.UploadGame("alien-first-contact")).Id.String()
	_, err := admin.GameAvatar(game, "character")
	s.NotFound(err)

	MustSucceed(admin.SetGameAvatar(game, "character", head))
	s.Equal(head, Must(admin.GameAvatar(game, "character")))

	MustSucceed(admin.RemoveGameAvatar(game, "character"))
	_, err = admin.GameAvatar(game, "character")
	s.NotFound(err)
}

// A file that is no head is refused, and the character keeps the one it had.
func (s *GameAvatarTestSuite) TestWhatIsNoHeadIsRefused() {
	admin, head := s.DevUser(), testutil.AvatarHead()
	game := Must(admin.UploadGame("alien-first-contact")).Id.String()
	MustSucceed(admin.SetGameAvatar(game, "character", head))

	tooLong, truncated := append(testutil.AvatarHead(), 0), head[:len(head)-1]
	broken := testutil.AvatarHead()
	copy(broken[len(broken)-4:], []byte{0, 0, 0xC0, 0x7F}) // NaN
	for name, file := range map[string][]byte{"too long": tooLong, "truncated": truncated, "NaN": broken, "a zip": []byte("PK\x03\x04")} {
		s.Refused(admin.SetGameAvatar(game, "character", file), "not_a_head", name)
	}
	s.BadRequest(admin.SetGameAvatar(game, "nobody", head), "a character no genre has")
	s.Equal(head, Must(admin.GameAvatar(game, "character")))
}

// Whoever plays a session sees the head of its game, a share link's guest
// included, and nobody sees it through someone else's session. The account can
// be deleted with the game and its head.
func (s *GameAvatarTestSuite) TestASessionShowsItAndItGoesWithTheAccount() {
	owner := s.CreateUser("avatar-owner")
	key := Must(owner.AddApiKey("mock-avatar", "Avatar Key", "mock")).Id.String()
	game := Must(owner.UploadGame("alien-first-contact")).Id.String()
	Must(owner.SetGamePublic(game, true))
	MustSucceed(s.DevUser().SetGameAvatar(game, "character", testutil.AvatarHead()))

	link := Must(owner.CreateGameShare(game, key, nil))
	guests := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	s.Equal(testutil.AvatarHead(), Must(s.Public().SessionAvatar(guests, "character")))

	own := Must(owner.CreateSession(testutil.ForGame(game)))
	s.Equal(testutil.AvatarHead(), Must(owner.SessionAvatar(own, "character")))
	_, err := s.CreateUser("avatar-stranger").SessionAvatar(own, "character")
	s.True(testutil.DeniedAccess(err), "someone else's session: %v", err)

	s.NoError(s.DevUser().DeleteUser(owner.ID))
}
