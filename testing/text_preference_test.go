package testing

import (
	"testing"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// TextPreferenceTestSuite tests who sets how long and in which style games
// tell: a player for themselves, head and staff for a workshop.
type TextPreferenceTestSuite struct {
	testutil.BaseSuite
}

func TestTextPreferenceSuite(t *testing.T) {
	s := &TextPreferenceTestSuite{}
	s.SuiteName = "Text Preference Tests"
	suite.Run(t, s)
}

func is(value string) *string { return &value }

// tells checks a length and style; "" is not set.
func (s *TextPreferenceTestSuite) tells(got testutil.TextSettings, length, style string) {
	s.T().Helper()
	var gotLength, gotStyle string
	if got.Length != nil {
		gotLength = string(*got.Length)
	}
	if got.Style != nil {
		gotStyle = string(*got.Style)
	}
	s.Equal(length+"/"+style, gotLength+"/"+gotStyle)
}

// workshop is a head's running workshop with a key, a game in it and an
// invite.
func (s *TextPreferenceTestSuite) workshop() (head *testutil.UserClient, workshop, game, invite string) {
	admin := s.DevUser()
	org := Must(admin.CreateInstitution(testutil.Unique("Text"))).Id.String()
	head = s.CreateUser(testutil.Unique("text-head"))
	Must(head.AcceptInvite(Must(admin.InviteToInstitution(org, "head", head.ID)).Id.String()))
	key := Must(head.AddApiKey(testutil.Unique("mock-text"), "Text key", "mock"))
	share := Must(head.ShareApiKeyWithInstitution(key.Id.String(), org)).Id.String()
	workshop = Must(head.CreateWorkshop(org, testutil.Unique("Werkstatt"))).Id.String()
	Must(head.SetWorkshopApiKey(workshop, &share))
	Must(head.EditWorkshop(workshop, func(w *testutil.WorkshopUpdate) { w.Active = true }))
	Must(head.SetActiveWorkshop(&workshop))
	game = Must(head.UploadGame("alien-first-contact")).Id.String()
	return head, workshop, game, *Must(head.CreateWorkshopInvite(workshop)).InviteToken
}

// Nobody set anything: no preference, and normal holds.
func (s *TextPreferenceTestSuite) TestWithoutAnyChoiceNormalHolds() {
	ada := s.CreateUser("text-ada")
	Must(ada.AddApiKey("mock-text-ada", "Ada's key", "mock"))
	game := Must(ada.UploadGame("alien-first-contact")).Id.String()

	text := Must(ada.GamePlayOptions(game)).Text
	s.tells(text.Own, "", "")
	s.tells(text.Default, "normal", "normal")
}

// A preference is kept for every game; each setting changes on its own, and
// "" ends it.
func (s *TextPreferenceTestSuite) TestAPlayerKeepsTheirPreference() {
	ben := s.CreateUser("text-ben")
	Must(ben.AddApiKey("mock-text-ben", "Ben's key", "mock"))
	game := Must(ben.UploadGame("alien-first-contact")).Id.String()

	s.tells(Must(ben.PreferText(is("short"), nil)), "short", "")
	s.tells(Must(ben.PreferText(nil, is("literary"))), "short", "literary")
	s.tells(Must(ben.GamePlayOptions(game)).Text.Own, "short", "literary")
	s.tells(Must(ben.PreferText(is(""), nil)), "", "literary")

	_, err := ben.PreferText(is("huge"), nil)
	s.Invalid(err)
	s.tells(Must(ben.GamePlayOptions(game)).Text.Own, "", "literary")
}

// A workshop's default reaches those in it, who do not see its settings; a
// guest keeps a preference of their own beside it.
func (s *TextPreferenceTestSuite) TestAWorkshopsDefaultReachesItsGuests() {
	head, workshop, game, invite := s.workshop()
	fresh := Must(head.GetWorkshop(workshop))
	s.Equal("normal/normal", string(*fresh.TextLength)+"/"+string(*fresh.TextStyle), "a workshop starts at normal")

	set := Must(head.SetWorkshopText(workshop, nil, is("simple")))
	s.Equal("normal/simple", string(*set.TextLength)+"/"+string(*set.TextStyle))
	_, err := head.SetWorkshopText(workshop, is("huge"), nil)
	s.Invalid(err)

	guest := Must(s.JoinWorkshop(invite))
	s.Nil(Must(guest.GetWorkshop(workshop)).TextStyle, "a guest sees no settings")
	s.tells(Must(guest.GamePlayOptions(game)).Text.Default, "normal", "simple")

	Must(guest.PreferText(is("long"), nil))
	text := Must(guest.GamePlayOptions(game)).Text
	s.tells(text.Own, "long", "")
	s.tells(text.Default, "normal", "simple")

	_, err = guest.SetWorkshopText(workshop, is("short"), nil)
	s.Forbidden(err)
}

// Nobody signed in has no account to keep a preference on.
func (s *TextPreferenceTestSuite) TestAPreferenceTakesAnAccount() {
	_, err := s.Public().PreferText(is("short"), nil)
	s.Unauthorized(err)
}
