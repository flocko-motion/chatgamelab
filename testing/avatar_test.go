package testing

import (
	"slices"
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// AvatarTestSuite keeps the site's heads and has games' live characters use
// them. Who may do what is the permission matrix's.
type AvatarTestSuite struct {
	testutil.BaseSuite
}

func TestAvatarSuite(t *testing.T) {
	s := &AvatarTestSuite{}
	s.SuiteName = "Avatar Tests"
	suite.Run(t, s)
}

// listed is a head as the caller's list shows it, nil if it does not.
func (s *AvatarTestSuite) listed(c *testutil.UserClient, id string) *testutil.Avatar {
	heads := Must(c.ListAvatars())
	i := slices.IndexFunc(heads, func(a testutil.Avatar) bool { return a.Id.String() == id })
	if i < 0 {
		return nil
	}
	return &heads[i]
}

// A head is uploaded, renamed, replaced and deleted.
func (s *AvatarTestSuite) TestAHeadIsUploadedChangedAndDeleted() {
	admin := s.DevUser()
	id := Must(admin.CreateAvatar("  Troll ")).Id.String()
	s.Equal("Troll", s.listed(admin, id).Name)
	s.Equal(testutil.AvatarHead(), Must(admin.AvatarHead(id)))
	s.Equal(testutil.AvatarPicture(), Must(admin.AvatarPicture(id)))

	MustSucceed(admin.RenameAvatar(id, "Bridge Troll"))
	s.Equal("Bridge Troll", s.listed(admin, id).Name)
	s.Equal(testutil.AvatarHead(), Must(admin.AvatarHead(id)), "renaming keeps the head")

	other := testutil.AvatarHead()
	copy(other[len(other)-4:], []byte{0, 0, 0, 0x3F}) // the last number: 0.5
	MustSucceed(admin.ReplaceAvatar(id, other))
	s.Equal(other, Must(admin.AvatarHead(id)))
	s.Equal("Bridge Troll", s.listed(admin, id).Name, "replacing keeps the name")

	MustSucceed(admin.DeleteAvatar(id))
	s.Nil(s.listed(admin, id))
	_, err := admin.AvatarHead(id)
	s.NotFound(err)
	s.NotFound(admin.DeleteAvatar(id))
}

// A file that is no head, or no picture of one, is refused, and so is a head
// without a name.
func (s *AvatarTestSuite) TestWhatIsNoHeadIsRefused() {
	admin, head, picture := s.DevUser(), testutil.AvatarHead(), testutil.AvatarPicture()
	id := Must(admin.CreateAvatar("Kept")).Id.String()

	broken := testutil.AvatarHead()
	copy(broken[len(broken)-4:], []byte{0, 0, 0xC0, 0x7F}) // NaN
	for name, file := range map[string][]byte{
		"too long": append(testutil.AvatarHead(), 0), "truncated": head[:len(head)-1], "NaN": broken, "a zip": []byte("PK\x03\x04"),
	} {
		_, err := admin.UploadAvatar("Broken", file, picture)
		s.Refused(err, "not_a_head", name)
		s.Refused(admin.ReplaceAvatar(id, file), "not_a_head", name)
	}
	_, err := admin.UploadAvatar("Broken", head, []byte("<svg/>"))
	s.Refused(err, "not_a_head", "the picture")
	_, err = admin.UploadAvatar(" ", head, picture)
	s.Refused(err, "validation_error", "no name")
	s.Equal(head, Must(admin.AvatarHead(id)))
}

// A game uses the head picked for it until it is taken away or deleted, and a
// copy uses the same. Only the admin is told how many games use a head.
func (s *AvatarTestSuite) TestAGameUsesAHead() {
	admin, owner := s.DevUser(), s.CreateUser("avatar-picker")
	head := Must(admin.CreateAvatar("Picked")).Id.String()
	game := Must(owner.UploadGame("alien-first-contact")).Id.String()
	s.Empty(Must(owner.GameAvatars(game)))

	MustSucceed(owner.PickGameAvatar(game, "character", head))
	picked := map[string]string{"character": head}
	s.Equal(picked, Must(owner.GameAvatars(game)))
	copied := Must(owner.CloneGame(game)).Id.String()
	s.Equal(picked, Must(owner.GameAvatars(copied)))
	s.Equal(2, *s.listed(admin, head).Games)
	s.Nil(s.listed(owner, head).Games)

	MustSucceed(owner.UnpickGameAvatar(copied, "character"))
	s.Empty(Must(owner.GameAvatars(copied)))
	s.BadRequest(owner.PickGameAvatar(game, "nobody", head), "a character no genre has")
	MustSucceed(admin.DeleteAvatar(head))
	s.Empty(Must(owner.GameAvatars(game)))
	s.NotFound(owner.PickGameAvatar(game, "character", head))
}

// Whoever plays a session sees the head of its game, a share link's guest
// included, and nobody sees it through someone else's session. The account
// can be deleted with the game; the head stays.
func (s *AvatarTestSuite) TestASessionShowsIt() {
	admin, owner := s.DevUser(), s.CreateUser("avatar-owner")
	key := Must(owner.AddApiKey("mock-avatar", "Avatar Key", "mock")).Id.String()
	head := Must(admin.CreateAvatar("Played")).Id.String()
	game := Must(owner.UploadGame("alien-first-contact")).Id.String()
	Must(owner.SetGamePublic(game, true))
	MustSucceed(owner.PickGameAvatar(game, "character", head))

	link := Must(owner.CreateGameShare(game, key, nil))
	guests := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	s.Equal(testutil.AvatarHead(), Must(s.Public().SessionAvatar(guests, "character")))

	own := Must(owner.CreateSession(testutil.ForGame(game)))
	s.Equal(testutil.AvatarHead(), Must(owner.SessionAvatar(own, "character")))
	_, err := s.CreateUser("avatar-stranger").SessionAvatar(own, "character")
	s.True(testutil.DeniedAccess(err), "someone else's session: %v", err)

	s.NoError(admin.DeleteUser(owner.ID))
	s.Equal(0, *s.listed(admin, head).Games)
}
