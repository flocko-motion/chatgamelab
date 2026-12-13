package testing

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// A key's monthly budget (#506): from its first amount the key pays only for
// the economy tier, text only; from its second it pays nothing more that
// month. Its owner sees it on the key's card and hears of each state in the
// bell and by mail; players hear only what changes for them.
type KeyBudgetTestSuite struct {
	testutil.BaseSuite
}

func TestKeyBudgetSuite(t *testing.T) {
	s := &KeyBudgetTestSuite{}
	s.SuiteName = "KeyBudget"
	suite.Run(t, s)
}

// player is a user whose default key is the mock's, a game of theirs, and
// the key's own share and id.
func (s *KeyBudgetTestSuite) player(name string) (user *testutil.UserClient, gameID string, share testutil.ApiKeyShare) {
	user = s.CreateUser(name)
	share = Must(user.AddApiKey("mock-"+name, name+" Key", "mock"))
	game := Must(user.UploadGame("alien-first-contact"))
	return user, game.Id.String(), share
}

// spend plays a session of the game until the key has spent something this
// month, and answers the session.
func (s *KeyBudgetTestSuite) spend(user *testutil.UserClient, gameID string, share testutil.ApiKeyShare) string {
	id := Must(user.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(user.Say(id, "I look around."))
	s.Require().Eventually(func() bool {
		return Must(user.ApiKeyBudget(share.ApiKeyId.String())).SpentEur > 0
	}, 20*time.Second, 100*time.Millisecond, "the key never spent anything")
	s.KeyPaid(share, 5)
	return id
}

// The owner gives a key two amounts; its card shows them, what it spent this
// month, that it is open, and the day the month starts afresh. Nobody else
// sets a budget on it.
func (s *KeyBudgetTestSuite) TestTheOwnerSetsABudgetAndTheCardShowsIt() {
	user, _, share := s.player("budget-card")

	budget := Must(user.SetApiKeyBudget(share.Id.String(), testutil.Euros(5), testutil.Euros(10)))
	s.Equal(5, *budget.EconomyEur)
	s.Equal(10, *budget.StopEur)
	s.Equal("open", string(budget.State))

	card := Must(user.ApiKeyBudget(share.ApiKeyId.String()))
	s.Equal(budget, card, "the card shows the budget as set")
	s.True(strings.HasSuffix(card.Renews, "-01"), "the month starts afresh on a first: %s", card.Renews)

	other := s.CreateUser("budget-card-other")
	_, err := other.SetApiKeyBudget(share.Id.String(), testutil.Euros(1), nil)
	s.NotFound(err, "someone else's key does not exist for them")

	_, err = user.SetApiKeyBudget(share.Id.String(), testutil.Euros(10), testutil.Euros(10))
	s.Refused(err, testutil.CodeValidation, "the stop lies above the economy amount")
	s.DatabaseRefuses(fmt.Sprintf(
		"UPDATE api_key SET budget_economy_eur = 10, budget_stop_eur = 5 WHERE id = '%s'", share.ApiKeyId),
		"the database holds no stop below the economy amount either")

	cleared := Must(user.SetApiKeyBudget(share.Id.String(), nil, nil))
	s.Nil(cleared.EconomyEur)
	s.Nil(cleared.StopEur)
}

// From the first amount, the key's sessions play on economy, text only: a
// running one switches at its next turn, and the player hears only that
// images and sound are gone. The owner hears of it in the bell and once by
// mail.
func (s *KeyBudgetTestSuite) TestAnEconomicalKeyPlaysEconomyTextOnly() {
	user, gameID, share := s.player("budget-economy")
	id := s.spend(user, gameID, share)
	Must(user.SetApiKeyBudget(share.Id.String(), testutil.Euros(1), nil))

	MustSucceed(user.Say(id, "I walk on."))
	s.Require().Eventually(func() bool {
		settled := Must(user.SessionState(id)).Settled
		return settled != nil && string(settled.Choice.Tier) == "low" && !settled.Choice.Toggles.Images
	}, 10*time.Second, 100*time.Millisecond, "the session never switched to economy, text only")
	history := Must(user.SessionHistory(id))
	s.True(testutil.HasErrorCode(history, testutil.FeaturesReduced), "the player hears that features are gone")
	for _, ev := range history {
		s.NotContains(strings.ToLower(ev.Value), "budget", "the player hears nothing of budgets")
	}

	s.Equal("economical", string(Must(user.ApiKeyBudget(share.ApiKeyId.String())).State))
	n := Must(user.Notification(testutil.KeyEconomical))
	s.Require().NotNil(n, "the owner hears that the key became economical")
	s.Require().NotNil(n.Budget)
	s.Equal(share.ApiKeyId, n.Budget.ApiKeyId)
	s.Equal(1, *n.Budget.EconomyEur)

	keyMails := func() int { return len(s.MailsAbout(user.Email, "budget-economy Key")) }
	s.Eventually(func() bool { return keyMails() == 1 }, 5*time.Second, 100*time.Millisecond, "one mail")
	MustSucceed(user.Say(id, "I walk further."))
	time.Sleep(300 * time.Millisecond)
	s.Equal(1, keyMails(), "the mail goes once a month")

	MustSucceed(user.Acknowledge(*n))
	s.Nil(Must(user.Notification(testutil.KeyEconomical)), "acknowledged, the entry goes")
}

// From the second amount the key pays nothing more: no new turn starts and
// no new session, saying only that no key is available. A raised budget
// lets the same session go on.
func (s *KeyBudgetTestSuite) TestASpentKeyPaysNothingUntilTheBudgetIsRaised() {
	user, gameID, share := s.player("budget-spent")
	id := s.spend(user, gameID, share)
	Must(user.SetApiKeyBudget(share.Id.String(), nil, testutil.Euros(1)))

	s.Refused(user.Say(id, "I walk on."), testutil.CodeNoKey, "no turn starts")
	_, err := user.CreateSession(testutil.ForGame(gameID))
	s.Refused(err, testutil.CodeNoKey, "no session starts")
	s.Equal("spent", string(Must(user.ApiKeyBudget(share.ApiKeyId.String())).State))
	s.NotNil(Must(user.Notification(testutil.KeySpent)), "the owner hears that the key spent its budget")
	s.Nil(Must(user.Notification(testutil.KeyEconomical)), "only the current state has an entry")

	Must(user.SetApiKeyBudget(share.Id.String(), nil, testutil.Euros(1000)))
	s.NoError(user.Say(id, "I walk on."), "a raised budget lets the session go on")
	s.Nil(Must(user.Notification(testutil.KeySpent)), "a raised budget ends the entry")
}

// Looking at games tells the owner nothing: only playing finds a key's
// budget reached and mails it.
func (s *KeyBudgetTestSuite) TestListingGamesSendsNoBudgetMail() {
	user, gameID, share := s.player("budget-list")
	s.spend(user, gameID, share)
	Must(user.SetApiKeyBudget(share.Id.String(), nil, testutil.Euros(1)))

	Must(user.ListGames())
	time.Sleep(300 * time.Millisecond)
	s.Empty(s.MailsAbout(user.Email, "budget-list Key"), "no mail from a list")

	_, err := user.CreateSession(testutil.ForGame(gameID))
	s.Refused(err, testutil.CodeNoKey, "no session starts")
	s.Eventually(func() bool { return len(s.MailsAbout(user.Email, "budget-list Key")) == 1 },
		5*time.Second, 100*time.Millisecond, "playing mails it")
}

// A spent key gives way to the next payer: the site's free use plays on.
func (s *KeyBudgetTestSuite) TestASpentKeyGivesWayToTheNextPayer() {
	admin := s.DevUser()
	free := Must(admin.AddApiKey("mock-budget-free", "Free use", "mock"))
	freeKey := free.ApiKeyId.String()
	Must(admin.SetSystemFreeUseApiKey(&freeKey))
	defer func() { Must(admin.SetSystemFreeUseApiKey(nil)) }()

	user, gameID, share := s.player("budget-next")
	id := s.spend(user, gameID, share)
	Must(user.SetApiKeyBudget(share.Id.String(), nil, testutil.Euros(1)))
	s.NoError(user.Say(id, "I walk on."), "the site's free use pays")
}

// A workshop that allows neither images nor audio plays without them, on
// whichever key pays.
func (s *KeyBudgetTestSuite) TestAWorkshopWithoutImagesPlaysWithoutThem() {
	org := Must(s.DevUser().CreateInstitution(testutil.Unique("Budget")))
	head := s.CreateUser(testutil.Unique("budget-head"))
	Must(head.AcceptInviteByToken(Must(s.DevUser().InviteToInstitution(org.Id.String(), "head", head.ID)).Id.String()))
	key := Must(head.AddApiKey("mock-budget-ws", "Workshop key", "mock"))
	ws := Must(head.CreateWorkshop(org.Id.String(), testutil.Unique("Ohne Bilder")))
	orgShare := Must(head.ShareApiKeyWithInstitution(key.Id.String(), org.Id.String())).Id.String()
	wsID := ws.Id.String()
	Must(head.SetWorkshopApiKey(wsID, &orgShare))
	no := false
	Must(head.UpdateWorkshopLimits(wsID, nil, &no, &no))
	Must(head.SetActiveWorkshop(&wsID))

	game := Must(head.UploadGame("alien-first-contact"))
	id := Must(head.CreateSession(testutil.ForGame(game.Id.String())))
	settled := Must(head.SessionState(id)).Settled
	s.Require().NotNil(settled)
	s.False(settled.Choice.Toggles.Images, "no images in a workshop that allows none")
	s.False(settled.Choice.Toggles.AudioOut, "no audio in a workshop that allows none")
}
