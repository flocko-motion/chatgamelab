package testing

import (
	"fmt"
	"testing"
	"time"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// The usage query sums what play and editing cost (#502).
type UsageTestSuite struct {
	testutil.BaseSuite
}

func TestUsageSuite(t *testing.T) {
	s := &UsageTestSuite{}
	s.SuiteName = "Usage"
	suite.Run(t, s)
}

// player is a user whose default key is the mock's, and a game of theirs.
func (s *UsageTestSuite) player(name string) (user *testutil.UserClient, gameID string, key testutil.ApiKeyShare) {
	user = s.CreateUser(name)
	key = Must(user.AddApiKey("mock-"+name, name+" Key", "mock"))
	game := Must(user.UploadGame("alien-first-contact"))
	return user, game.Id.String(), key
}

// spent waits until the usage the caller sees under q has a cost, and
// answers it: a session's usage is stored as the engine saves its state.
func (s *UsageTestSuite) spent(caller *testutil.UserClient, q testutil.UsageQuery) testutil.Usage {
	var usage testutil.Usage
	s.Require().Eventually(func() bool {
		usage = Must(caller.Usage(q))
		return testutil.UsageTotal(usage).CostUsd > 0
	}, 20*time.Second, 100*time.Millisecond, "no usage was stored")
	return usage
}

// settled waits until the usage the payer sees under q holds what the
// player's session itself reports, and answers it.
func (s *UsageTestSuite) settled(payer, player *testutil.UserClient, sessionID string, q testutil.UsageQuery) testutil.Usage {
	var usage testutil.Usage
	s.Require().Eventually(func() bool {
		in, out := testutil.Tokens(Must(player.SessionState(sessionID)))
		usage = Must(payer.Usage(q))
		total := testutil.UsageTotal(usage)
		return in > 0 && total.InputTokens == in && total.OutputTokens == out
	}, 20*time.Second, 200*time.Millisecond, "the stored usage never matched the session's own report")
	return usage
}

// A caller with no keys has no usage to see: no rows, with every filter and
// grouping the query offers.
func (s *UsageTestSuite) TestACallerWithoutKeysGetsNoRows() {
	alice := s.CreateUser("usage-alice")

	usage := Must(alice.Usage(testutil.UsageQuery{}))
	s.NotNil(usage.Rows, "rows is a list, also when empty")
	s.Empty(usage.Rows)

	id := "00000000-0000-0000-0000-000000000001"
	usage = Must(alice.Usage(testutil.UsageQuery{
		From: "2026-01-01", To: "2026-12-31", Purpose: "play",
		ApiKeyID: id, ApiKeyShareID: id, InstitutionID: id, PayingInstitutionID: id, WorkshopID: id, GameID: id, GameShareID: id,
		GroupBy: []string{
			"month", "day", "model", "modelClass", "institution", "payingInstitution",
			"workshop", "game", "gameShare", "apiKey", "apiKeyShare",
		},
	}))
	s.Empty(usage.Rows)

	// none asks for the usage without such a value, as play outside every
	// organisation.
	none := "none"
	usage = Must(alice.Usage(testutil.UsageQuery{
		InstitutionID: none, PayingInstitutionID: none, WorkshopID: none, GameID: none, GameShareID: none,
	}))
	s.Empty(usage.Rows)
}

// A play starts when its session does, to the moment: the usage query and
// the session's own report convert its cost at the same month's rate.
func (s *UsageTestSuite) TestAPlayStartsWhenItsSessionDoes() {
	user, gameID, _ := s.player("usage-start")
	id := Must(user.CreateSession(testutil.ForGame(gameID)))

	s.Equal(1, s.DatabaseCount(fmt.Sprintf(`SELECT count(*) FROM play p JOIN game_session gs ON gs.id = p.session_id
		WHERE gs.id = '%s'
		  AND abs(extract(epoch FROM p.started_at - (gs.spec->>'startedAt')::timestamptz)) < 0.000002`, id)),
		"the play's start is the session's")
}

// A started session leaves a play behind that counts its turns, and stays
// when the session is deleted.
func (s *UsageTestSuite) TestAStartedSessionLeavesAPlayThatStays() {
	user, gameID, _ := s.player("usage-play")
	id := Must(user.CreateSession(testutil.ForGame(gameID)))
	byGame := testutil.UsageQuery{GroupBy: []string{"game"}}

	// the admin counts every session started, also before it spent anything
	started := Must(s.DevUser().Usage(testutil.UsageQuery{GameID: gameID, GroupBy: []string{"game"}}))
	s.Require().Len(started.Rows, 1)
	s.Equal(gameID, testutil.Ref(started.Rows[0].GameId))
	s.Equal(1, started.Rows[0].Sessions)
	s.Equal(0, started.Rows[0].Turns)

	MustSucceed(user.Say(id, "I wave."))
	MustSucceed(user.Say(id, "I wave again."))
	played := s.settled(user, user, id, byGame)
	s.Require().Len(played.Rows, 1)
	s.Equal(1, played.Rows[0].Sessions)
	s.Equal(2, played.Rows[0].Turns)

	MustSucceed(user.DeleteSession(id))
	s.Empty(Must(user.ListSessions()))
	s.Equal(testutil.Sums(played.Rows), testutil.Sums(Must(user.Usage(byGame)).Rows), "the play and its usage stay when the session is deleted")

	MustSucceed(user.DeleteGame(gameID))
	after := Must(user.Usage(byGame)).Rows
	s.Equal(testutil.Sums(played.Rows), testutil.Sums(after), "and when its game is deleted")
	s.Require().NotNil(after[0].Game)
	s.True(after[0].Game.Deleted, "the game is named as deleted")
}

// A session's usage is kept per share and model, under the day it started,
// with its amounts, its cost, the date its price was read and the model's
// class.
func (s *UsageTestSuite) TestASessionsUsageIsKeptPerShareAndModel() {
	user, gameID, key := s.player("usage-rows")
	id := Must(user.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(user.Say(id, "I wave."))

	usage := s.settled(user, user, id, testutil.UsageQuery{GroupBy: []string{"day", "apiKeyShare", "model", "modelClass"}})
	today := time.Now().UTC().Format("2006-01-02")
	for _, row := range usage.Rows {
		s.Equal(today, testutil.Text(row.Day))
		s.Equal(key.Id.String(), testutil.Ref(row.ApiKeyShareId), "the share that paid")
		s.Equal("mock", testutil.Text(row.Platform))
		s.NotEmpty(testutil.Text(row.Model))
		s.Contains([]string{"text", "image", "text-and-audio", "live"}, testutil.Text(row.ModelClass))
		s.True(row.Priced)
		s.NotEmpty(testutil.Text(row.PriceRead))
		s.Positive(row.CostUsd)
		// in euros too, at the month's exchange rate, with the day the rate is of
		s.Require().NotNil(row.CostEur)
		s.Positive(*row.CostEur)
		s.NotEqual(row.CostUsd, *row.CostEur)
		s.Regexp(`^\d{4}-\d{2}-\d{2}$`, testutil.Text(row.RateRead))
	}

	// what the session reports is what is kept, per model
	report := map[string]float32{}
	for _, m := range Must(user.SessionState(id)).Usage.ByModel {
		report[m.Model] = m.Cost
	}
	kept := map[string]float32{}
	for _, row := range usage.Rows {
		kept[testutil.Text(row.Model)] += row.CostUsd
	}
	s.InDeltaMapValues(report, kept, 1e-6)
}

// When a session is resumed on another key, the rows of both shares together
// are what the session spent: nothing counts twice.
func (s *UsageTestSuite) TestAKeyChangeOnResumeCountsNothingTwice() {
	user, gameID, first := s.player("usage-switch")
	id := Must(user.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(user.Say(id, "I wave."))
	byShare := testutil.UsageQuery{GroupBy: []string{"apiKeyShare"}}
	before := s.settled(user, user, id, byShare)
	s.Require().Len(before.Rows, 1)
	s.Equal(first.Id.String(), testutil.Ref(before.Rows[0].ApiKeyShareId))

	second := Must(user.AddApiKey("mock-usage-switch-2", "Second Key", "mock"))
	Must(user.SetDefaultApiKey(second.Id.String()))
	s.RestartBackend()
	MustSucceed(user.Say(id, "Still here?"))

	// settled: the rows together hold what the session reports
	after := s.settled(user, user, id, byShare)
	s.Require().Len(after.Rows, 2)
	paid := map[string]testutil.UsageRow{}
	for _, row := range after.Rows {
		paid[testutil.Ref(row.ApiKeyShareId)] = row
	}
	s.Equal(before.Rows[0].InputTokens, paid[first.Id.String()].InputTokens, "the first share keeps what it paid")
	s.InDelta(before.Rows[0].CostUsd, paid[first.Id.String()].CostUsd, 1e-6)
	s.Positive(paid[second.Id.String()].InputTokens, "the second share pays from the resume on")
	s.Equal(1, testutil.UsageTotal(Must(user.Usage(testutil.UsageQuery{}))).Sessions, "one session, on two shares")
}

// What a key pays outside sessions is kept as edit: a review, a theme pick, a
// cover, a voice sample and the admin's model test, summed per day, share and
// model.
func (s *UsageTestSuite) TestEditingIsKeptAsEdit() {
	user, gameID, key := s.player("usage-edit")
	edit := testutil.UsageQuery{Purpose: "edit", GroupBy: []string{"day", "apiKeyShare", "model"}}
	s.Empty(Must(user.Usage(edit)).Rows)

	cost := func() float32 { return testutil.UsageTotal(Must(user.Usage(edit))).CostUsd }
	var last float32
	grew := func(what string) {
		s.T().Helper()
		now := cost()
		s.Greater(now, last, what+" is kept as edit usage")
		last = now
	}
	Must(user.ReviewGame(reviewForm()))
	grew("a review")
	Must(user.PickTheme(reviewForm()))
	grew("a theme pick")
	Must(user.MakeCover(gameID, ""))
	grew("a cover")
	s.True(Must(user.Usage(testutil.UsageQuery{Purpose: "edit"})).Rows[0].Priced, "every model so far has a price")
	Must(user.VoiceSample("npc", "deep and slow", "A lighthouse keeper."))
	grew("a voice sample")
	s.False(Must(user.Usage(testutil.UsageQuery{Purpose: "edit"})).Rows[0].Priced, "a sum with an unpriced model is a lower bound")

	usage := Must(user.Usage(edit))
	today := time.Now().UTC().Format("2006-01-02")
	models := map[string]int{}
	for _, row := range usage.Rows {
		s.Equal(today, testutil.Text(row.Day))
		s.Equal(key.Id.String(), testutil.Ref(row.ApiKeyShareId))
		s.Zero(row.Sessions, "editing is no session")
		models[testutil.Text(row.Model)]++
	}
	for model, rows := range models {
		s.Equal(1, rows, "one row per day, share and model: "+model)
	}

	// a second review adds to the day's sum, in the same rows
	Must(user.ReviewGame(reviewForm()))
	grew("a second review")
	s.Len(Must(user.Usage(edit)).Rows, len(usage.Rows))

	s.Empty(Must(user.Usage(testutil.UsageQuery{Purpose: "play"})).Rows, "none of it is play")
	s.Empty(Must(user.Usage(testutil.UsageQuery{GameID: gameID})).Rows, "edit usage belongs to no game")
	s.Equal(len(usage.Rows), len(Must(user.Usage(testutil.UsageQuery{GameID: "none", GroupBy: edit.GroupBy})).Rows))

	// the admin's model test
	admin := s.DevUser()
	Must(admin.AddApiKey("mock-usage-probe", "Probe Key", "mock"))
	edits := func() int {
		return testutil.UsageTotal(Must(admin.Usage(testutil.UsageQuery{Purpose: "edit"}))).InputTokens
	}
	before := edits()
	s.True(Must(admin.ProbeModel("mock", "story", "mock-story")))
	s.Greater(edits(), before, "a model test is kept as edit usage")
}

// The site's free use pays through a share of its key, as every payer does:
// its usage names that share, and a session is never without one.
func (s *UsageTestSuite) TestTheSitesFreeUsePaysThroughAShare() {
	admin := s.DevUser()
	key := Must(admin.AddApiKey("mock-usage-site", "Site Key", "mock"))
	keyID := key.ApiKeyId.String()
	Must(admin.SetSystemFreeUseApiKey(&keyID))
	s.T().Cleanup(func() { Must(admin.SetSystemFreeUseApiKey(nil)) })

	var site string
	for _, share := range Must(admin.GetApiKeys()).Shares {
		if share.Site {
			s.Equal(keyID, share.ApiKeyId.String())
			site = share.Id.String()
		}
	}
	s.Require().NotEmpty(site, "the site's free use is a share of the key")
	s.NotEqual(key.Id.String(), site, "apart from the admin's own use of it")

	game := Must(admin.UploadGame("alien-first-contact"))
	Must(admin.SetGamePublic(game.Id.String(), true))
	player := s.CreateUser("usage-site-player")
	id := Must(player.CreateSession(testutil.ForGame(game.Id.String())))
	MustSucceed(player.Say(id, "I wave."))

	s.Equal(1, s.DatabaseCount("SELECT count(*) FROM game_session WHERE id = '"+id+"' AND api_key_share_id = '"+site+"'"),
		"the session is paid by the site's share")
	s.Equal(0, s.DatabaseCount("SELECT count(*) FROM game_session WHERE api_key_share_id IS NULL"), "no session is without a share")
	s.Equal(0, s.DatabaseCount("SELECT count(*) FROM usage WHERE api_key_share_id IS NULL"), "and no usage")

	usage := s.spent(admin, testutil.UsageQuery{GameID: game.Id.String(), GroupBy: []string{"apiKey", "apiKeyShare"}})
	s.Require().Len(usage.Rows, 1)
	s.Equal(keyID, testutil.Ref(usage.Rows[0].ApiKeyId))
	s.Equal(site, testutil.Ref(usage.Rows[0].ApiKeyShareId))
	s.Empty(Must(player.Usage(testutil.UsageQuery{})).Rows, "the player paid nothing")

	// clearing the free use ends the share; what it paid stays, and the turn
	// still running may add to it
	Must(admin.SetSystemFreeUseApiKey(nil))
	for _, share := range Must(admin.GetApiKeys()).Shares {
		s.False(share.Site, "the site's share is gone from the key")
	}
	s.GreaterOrEqual(Must(admin.Usage(testutil.UsageQuery{ApiKeyShareID: site})).Rows[0].CostUsd, usage.Rows[0].CostUsd)
}

// A deleted key has no secret and plays no more; what it and its shares paid
// stays as it was, per key, share, organisation and month.
func (s *UsageTestSuite) TestADeletedKeysUsageStays() {
	admin := s.DevUser()
	org := Must(admin.CreateInstitution(testutil.Unique("Usage Org")))
	head := s.CreateUser("usage-del-head")
	Must(head.AcceptInvite(Must(admin.InviteToInstitution(org.Id.String(), "head", head.ID)).Id.String()))
	staff := s.CreateUser("usage-del-staff")
	Must(staff.AcceptInvite(Must(head.InviteToInstitution(org.Id.String(), "staff", staff.ID)).Id.String()))

	key := Must(head.AddApiKey("mock-usage-del", "Org Key", "mock"))
	shared := Must(head.ShareApiKeyWithInstitution(key.Id.String(), org.Id.String()))
	sharedID := shared.Id.String()

	// the head plays on their own use of the key; then it becomes the
	// organisation's free use, and a staff member plays on that
	game := Must(head.UploadGame("alien-first-contact"))
	gameID := game.Id.String()
	own := Must(head.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(head.Say(own, "I wave."))
	Must(head.SetInstitutionFreeUseApiKey(org.Id.String(), &sharedID))
	free := Must(staff.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(staff.Say(free, "I wave too."))
	s.settled(head, head, own, testutil.UsageQuery{ApiKeyShareID: key.Id.String()})
	s.settled(head, staff, free, testutil.UsageQuery{ApiKeyShareID: sharedID})

	everyWay := testutil.UsageQuery{GroupBy: []string{"month", "apiKey", "apiKeyShare", "payingInstitution", "institution"}}
	before := Must(head.Usage(everyWay))
	s.Require().Len(before.Rows, 2, "the own use and the organisation's")
	month := time.Now().UTC().Format("2006-01")
	for _, row := range before.Rows {
		s.Equal(month, testutil.Text(row.Month))
		s.Equal(key.ApiKeyId.String(), testutil.Ref(row.ApiKeyId))
		s.Equal(org.Id.String(), testutil.Ref(row.InstitutionId), "both played in the organisation")
		s.Equal(1, row.Sessions)
		switch testutil.Ref(row.ApiKeyShareId) {
		case key.Id.String():
			s.Empty(testutil.Ref(row.PayingInstitutionId), "their own use is no organisation's")
		case sharedID:
			s.Equal(org.Id.String(), testutil.Ref(row.PayingInstitutionId))
		default:
			s.Fail("a row of another share")
		}
	}
	s.Len(Must(head.Usage(testutil.UsageQuery{PayingInstitutionID: org.Id.String()})).Rows, 1)
	s.Len(Must(head.Usage(testutil.UsageQuery{PayingInstitutionID: "none"})).Rows, 1)

	MustSucceed(head.DeleteApiKey(key.Id.String(), true))

	s.Empty(Must(head.GetApiKeys()).ApiKeys, "the key is no key of theirs any more")
	_, err := head.GetApiKeyInfo(key.Id.String())
	s.NotFound(err)
	s.Equal(0, s.DatabaseCount("SELECT count(*) FROM api_key WHERE id = '"+key.ApiKeyId.String()+"' AND key <> ''"), "its secret is gone")
	_, err = staff.CreateSession(testutil.ForGame(gameID))
	s.Refused(err, testutil.CodeNoKey, "it plays no more")

	after := Must(head.Usage(everyWay)).Rows
	s.Equal(testutil.Sums(before.Rows), testutil.Sums(after), "what it paid stays as it was")
	for _, row := range after {
		s.Require().NotNil(row.ApiKey)
		s.True(row.ApiKey.Deleted, "the key is named as deleted")
	}
}

// When an account is deleted, what its keys paid stays, under keys without
// owner, name or secret.
func (s *UsageTestSuite) TestADeletedAccountsUsageStays() {
	user, gameID, key := s.player("usage-gone")
	id := Must(user.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(user.Say(id, "I wave."))
	s.settled(user, user, id, testutil.UsageQuery{})

	admin := s.DevUser()
	ofKey := testutil.UsageQuery{ApiKeyID: key.ApiKeyId.String(), GroupBy: []string{"apiKey", "apiKeyShare", "game", "model"}}
	before := Must(admin.Usage(ofKey))
	s.Require().NotEmpty(before.Rows)

	MustSucceed(admin.DeleteUser(user.ID))

	s.Equal(testutil.Sums(before.Rows), testutil.Sums(Must(admin.Usage(ofKey)).Rows), "what the account's key paid stays as it was")
	s.Equal(1, s.DatabaseCount("SELECT count(*) FROM api_key WHERE id = '"+key.ApiKeyId.String()+
		"' AND user_id IS NULL AND name = '' AND key = '' AND deleted_at IS NOT NULL"), "the key leads to no one")
}

// The query sums per key, share, organisation, workshop, game, model class
// and month; a key's owner gets what their own keys paid, the admin all.
func (s *UsageTestSuite) TestSumsAndWhoSeesThem() {
	admin := s.DevUser()
	org := Must(admin.CreateInstitution(testutil.Unique("Usage Sums Org")))
	orgID := org.Id.String()
	head := s.CreateUser("usage-sum-head")
	Must(head.AcceptInvite(Must(admin.InviteToInstitution(orgID, "head", head.ID)).Id.String()))
	key := Must(head.AddApiKey("mock-usage-sum", "Workshop Key", "mock"))
	shared := Must(head.ShareApiKeyWithInstitution(key.Id.String(), orgID))
	sharedID := shared.Id.String()
	workshop := Must(head.CreateWorkshop(orgID, "Usage Workshop"))
	workshopID := workshop.Id.String()
	Must(head.SetWorkshopApiKey(workshopID, &sharedID))
	Must(head.SetActiveWorkshop(&workshopID))
	game := Must(head.UploadGame("alien-first-contact"))
	gameID := game.Id.String()

	// a guest of the workshop plays on the workshop's key; an individual
	// elsewhere plays their own game on their own key
	guest := Must(s.JoinWorkshop(*Must(head.CreateWorkshopInvite(workshopID)).InviteToken))
	id := Must(guest.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(guest.Say(id, "I wave."))
	other, otherGame, otherKey := s.player("usage-sum-other")
	otherID := Must(other.CreateSession(testutil.ForGame(otherGame)))
	MustSucceed(other.Say(otherID, "I wave."))
	s.settled(other, other, otherID, testutil.UsageQuery{})
	s.settled(head, guest, id, testutil.UsageQuery{})

	sums := Must(head.Usage(testutil.UsageQuery{GroupBy: []string{
		"month", "modelClass", "apiKey", "apiKeyShare", "payingInstitution", "institution", "workshop", "game",
	}}))
	s.NotEmpty(sums.Rows)
	classes := map[string]bool{}
	for _, row := range sums.Rows {
		s.Equal(time.Now().UTC().Format("2006-01"), testutil.Text(row.Month))
		s.Equal(key.ApiKeyId.String(), testutil.Ref(row.ApiKeyId))
		s.Equal(sharedID, testutil.Ref(row.ApiKeyShareId))
		s.Equal(orgID, testutil.Ref(row.PayingInstitutionId))
		s.Equal(orgID, testutil.Ref(row.InstitutionId), "played in the workshop's organisation")
		s.Equal(workshopID, testutil.Ref(row.WorkshopId))
		s.Equal(gameID, testutil.Ref(row.GameId))
		s.Equal(1, row.Sessions)
		s.False(classes[testutil.Text(row.ModelClass)], "one row per model class")
		classes[testutil.Text(row.ModelClass)] = true
	}
	s.True(classes["text"], "the story is told by a text model")

	// each filter narrows to the same usage, and to none elsewhere
	whole := testutil.UsageTotal(Must(head.Usage(testutil.UsageQuery{})))
	for name, q := range map[string]testutil.UsageQuery{
		"the key":                 {ApiKeyID: key.ApiKeyId.String()},
		"the share":               {ApiKeyShareID: sharedID},
		"the organisation":        {InstitutionID: orgID},
		"the paying organisation": {PayingInstitutionID: orgID},
		"the workshop":            {WorkshopID: workshopID},
		"the game":                {GameID: gameID},
		"play":                    {Purpose: "play"},
		"today":                   {From: time.Now().UTC().Format("2006-01-02"), To: time.Now().UTC().Format("2006-01-02")},
	} {
		s.Equal(whole.InputTokens, testutil.UsageTotal(Must(head.Usage(q))).InputTokens, name)
	}
	for name, q := range map[string]testutil.UsageQuery{
		"another game":            {GameID: otherGame},
		"outside workshops":       {WorkshopID: "none"},
		"outside organisations":   {InstitutionID: "none"},
		"edit":                    {Purpose: "edit"},
		"before today":            {To: time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")},
		"through a link":          {GameShareID: "00000000-0000-0000-0000-000000000001"},
		"another one's key share": {ApiKeyShareID: otherKey.Id.String()},
	} {
		s.Empty(Must(head.Usage(q)).Rows, name)
	}

	// who sees what: the guest who played paid nothing; the other player
	// sees their own key's usage only; the admin sees both
	s.Empty(Must(guest.Usage(testutil.UsageQuery{})).Rows)
	theirs := Must(other.Usage(testutil.UsageQuery{GroupBy: []string{"apiKey"}}))
	s.Require().Len(theirs.Rows, 1)
	s.Equal(otherKey.ApiKeyId.String(), testutil.Ref(theirs.Rows[0].ApiKeyId))
	s.Empty(Must(other.Usage(testutil.UsageQuery{ApiKeyID: key.ApiKeyId.String()})).Rows, "another's key has no usage for them")

	all := Must(admin.Usage(testutil.UsageQuery{GroupBy: []string{"apiKey"}}))
	seen := map[string]bool{}
	for _, row := range all.Rows {
		seen[testutil.Ref(row.ApiKeyId)] = true
	}
	s.True(seen[key.ApiKeyId.String()] && seen[otherKey.ApiKeyId.String()], "the admin sees every key's usage")
	s.Equal(whole.InputTokens, testutil.UsageTotal(Must(admin.Usage(testutil.UsageQuery{ApiKeyID: key.ApiKeyId.String()}))).InputTokens)
}

// Head and staff see what their organisation costs (#505): what was played
// in it, whichever key paid, and what its keys paid for play outside it. A
// key they may not see has neither id nor name for them. Names come with the
// ids, where the caller may see the entry.
func (s *UsageTestSuite) TestAnOrganisationSeesWhatItCosts() {
	admin := s.DevUser()
	siteKey := Must(admin.AddApiKey("mock-usage-org-site", "Site Key", "mock"))
	siteKeyID := siteKey.ApiKeyId.String()
	Must(admin.SetSystemFreeUseApiKey(&siteKeyID))
	s.T().Cleanup(func() { Must(admin.SetSystemFreeUseApiKey(nil)) })
	public := Must(admin.UploadGame("alien-first-contact"))
	publicID := public.Id.String()
	Must(admin.SetGamePublic(publicID, true))

	orgName := testutil.Unique("Usage Cost Org")
	org := Must(admin.CreateInstitution(orgName))
	orgID := org.Id.String()
	head := s.CreateUser("usage-org-head")
	Must(head.AcceptInvite(Must(admin.InviteToInstitution(orgID, "head", head.ID)).Id.String()))
	staff := s.CreateUser("usage-org-staff")
	Must(staff.AcceptInvite(Must(head.InviteToInstitution(orgID, "staff", staff.ID)).Id.String()))
	keyless := s.CreateUser("usage-org-keyless")
	Must(keyless.AcceptInvite(Must(head.InviteToInstitution(orgID, "staff", keyless.ID)).Id.String()))

	// the head's key is shared with the organisation and pays its workshop
	key := Must(head.AddApiKey("mock-usage-org", "Organisation Key", "mock"))
	keyID := key.ApiKeyId.String()
	shared := Must(head.ShareApiKeyWithInstitution(key.Id.String(), orgID))
	sharedID := shared.Id.String()
	// a game the organisation's key sponsors, played outside it
	sponsored := Must(head.UploadGame("alien-first-contact"))
	sponsoredID := sponsored.Id.String()
	Must(head.SetGamePublic(sponsoredID, true))
	Must(head.SetGameSponsor(sponsoredID, sharedID))
	workshop := Must(head.CreateWorkshop(orgID, "Usage Cost Workshop"))
	workshopID := workshop.Id.String()
	Must(head.SetWorkshopApiKey(workshopID, &sharedID))
	Must(head.SetActiveWorkshop(&workshopID))
	game := Must(head.UploadGame("alien-first-contact"))
	gameID := game.Id.String()

	// in the workshop, on the organisation's key
	guest := Must(s.JoinWorkshop(*Must(head.CreateWorkshopInvite(workshopID)).InviteToken))
	inWorkshop := Must(guest.CreateSession(testutil.ForGame(gameID)))
	MustSucceed(guest.Say(inWorkshop, "I wave."))
	// in the organisation, on a member's own key
	ownKey := Must(staff.AddApiKey("mock-usage-org-own", "Private Key", "mock"))
	ownGame := Must(staff.UploadGame("alien-first-contact"))
	ownGameID := ownGame.Id.String()
	onOwnKey := Must(staff.CreateSession(testutil.ForGame(ownGameID)))
	MustSucceed(staff.Say(onOwnKey, "I wave."))
	// in the organisation, on the site's key
	onSiteKey := Must(keyless.CreateSession(testutil.ForGame(publicID)))
	MustSucceed(keyless.Say(onSiteKey, "I wave."))
	// in the organisation, on another organisation's key that sponsors a game
	otherOrg := Must(admin.CreateInstitution(testutil.Unique("Usage Other Org")))
	otherOrgID := otherOrg.Id.String()
	stranger := s.CreateUser("usage-org-stranger")
	Must(stranger.AcceptInvite(Must(admin.InviteToInstitution(otherOrgID, "head", stranger.ID)).Id.String()))
	strangerKey := Must(stranger.AddApiKey("mock-usage-org-sponsor", "Sponsor Key", "mock"))
	strangerShare := Must(stranger.ShareApiKeyWithInstitution(strangerKey.Id.String(), otherOrgID))
	foreign := Must(stranger.UploadGame("alien-first-contact"))
	foreignID := foreign.Id.String()
	Must(stranger.SetGamePublic(foreignID, true))
	Must(stranger.SetGameSponsor(foreignID, strangerShare.Id.String()))
	onSponsor := Must(keyless.CreateSession(testutil.ForGame(foreignID)))
	MustSucceed(keyless.Say(onSponsor, "I wave."))
	// outside the organisation, on its key
	outsider := s.CreateUser("usage-org-outsider")
	outside := Must(outsider.CreateSession(testutil.ForGame(sponsoredID)))
	MustSucceed(outsider.Say(outside, "I wave."))

	s.settled(admin, guest, inWorkshop, testutil.UsageQuery{GameID: gameID})
	s.settled(admin, staff, onOwnKey, testutil.UsageQuery{GameID: ownGameID})
	s.settled(admin, keyless, onSiteKey, testutil.UsageQuery{GameID: publicID, InstitutionID: orgID})
	s.settled(admin, keyless, onSponsor, testutil.UsageQuery{GameID: foreignID, InstitutionID: orgID})
	s.settled(admin, outsider, outside, testutil.UsageQuery{GameID: sponsoredID})

	tokens := func(u testutil.Usage) int { return testutil.UsageTotal(u).InputTokens }
	playedIn := testutil.UsageQuery{InstitutionID: orgID}
	paidOutside := testutil.UsageQuery{PayingInstitutionID: orgID, OutsideInstitutionID: orgID}
	all := tokens(Must(admin.Usage(playedIn)))
	sponsoredTokens := tokens(Must(admin.Usage(testutil.UsageQuery{GameID: sponsoredID})))
	s.Positive(sponsoredTokens)

	// head and staff alike, with or without a key of their own
	for name, member := range map[string]*testutil.UserClient{"the head": head, "staff without a key": keyless} {
		s.Equal(all, tokens(Must(member.Usage(playedIn))), "%s sees all that was played in the organisation", name)
		s.Equal(4, testutil.UsageTotal(Must(member.Usage(playedIn))).Sessions, name)
		s.Equal(sponsoredTokens, tokens(Must(member.Usage(paidOutside))), "%s sees what its keys paid outside", name)

		// who paid: the organisation's key by name, the site's key as such,
		// a member's own key as a key without id and name
		var own, site, other int
		for _, row := range Must(member.Usage(testutil.UsageQuery{InstitutionID: orgID, GroupBy: []string{"apiKey", "apiKeyShare"}})).Rows {
			s.Require().NotNil(row.ApiKey, name)
			s.NotEqual(ownKey.ApiKeyId.String(), testutil.Ref(row.ApiKeyId), "%s gets no id of a member's own key", name)
			s.NotEqual(ownKey.Id.String(), testutil.Ref(row.ApiKeyShareId), "%s gets no id of its share", name)
			switch testutil.Ref(row.ApiKeyId) {
			case keyID:
				own++
				s.Equal("Organisation Key", testutil.Text(row.ApiKey.Name))
				s.Equal(sharedID, testutil.Ref(row.ApiKeyShareId))
				s.False(row.ApiKey.Site)
			case siteKeyID:
				site++
				s.True(row.ApiKey.Site)
				s.Nil(row.ApiKey.Name, "the site's key has no name for %s", name)
			case "":
				other++
				s.Nil(row.ApiKey.Name)
				s.Empty(testutil.Ref(row.ApiKeyShareId))
				s.Positive(row.CostUsd)
				s.Equal(2, row.Sessions, "a member's own key and the sponsor's, as one")
			}
		}
		s.Equal([]int{1, 1, 1}, []int{own, site, other}, "%s: one row per key", name)

		// asking for the hidden key or its share by id finds nothing
		s.Empty(Must(member.Usage(testutil.UsageQuery{ApiKeyID: ownKey.ApiKeyId.String()})).Rows, name)
		s.Empty(Must(member.Usage(testutil.UsageQuery{ApiKeyShareID: ownKey.Id.String()})).Rows, name)

		// nor does anything else tell the hidden keys apart: whose share paid,
		// the platform and the model; the class of model still counts
		hidden := 0
		for _, row := range Must(member.Usage(testutil.UsageQuery{InstitutionID: orgID,
			GroupBy: []string{"apiKey", "payingInstitution", "model", "modelClass"}})).Rows {
			if testutil.Ref(row.ApiKeyId) != "" {
				continue
			}
			hidden++
			s.Empty(testutil.Ref(row.PayingInstitutionId), "%s learns no paying organisation of a hidden key", name)
			s.Empty(testutil.Text(row.Platform), "%s learns no platform of a hidden key", name)
			s.Empty(testutil.Text(row.Model), "%s learns no model of a hidden key", name)
			s.NotEmpty(testutil.Text(row.ModelClass), name)
		}
		s.Positive(hidden, name)
		s.Empty(Must(member.Usage(testutil.UsageQuery{PayingInstitutionID: otherOrgID})).Rows,
			"%s finds nothing by the sponsor's organisation", name)

		// a workshop of theirs, by game, with the names
		rows := Must(member.Usage(testutil.UsageQuery{WorkshopID: workshopID, GroupBy: []string{"institution", "workshop", "game"}})).Rows
		s.Require().Len(rows, 1, name)
		s.Equal(gameID, testutil.Ref(rows[0].GameId))
		s.Equal(1, rows[0].Sessions)
		s.Require().NotNil(rows[0].Institution)
		s.Equal(orgName, testutil.Text(rows[0].Institution.Name))
		s.Require().NotNil(rows[0].Workshop)
		s.Equal("Usage Cost Workshop", testutil.Text(rows[0].Workshop.Name))
		s.False(rows[0].Workshop.Deleted)
		s.Require().NotNil(rows[0].Game)
		s.Equal(game.Name, testutil.Text(rows[0].Game.Name))

		s.True(Must(member.GetInstitution(orgID)).MayReadUsage, name)
		s.True(Must(member.GetWorkshop(workshopID)).MayReadUsage, name)
	}

	// the member who paid sees their own key
	theirs := Must(staff.Usage(testutil.UsageQuery{ApiKeyID: ownKey.ApiKeyId.String(), GroupBy: []string{"apiKey"}}))
	s.Require().Len(theirs.Rows, 1)
	s.Equal("Private Key", testutil.Text(theirs.Rows[0].ApiKey.Name))

	// the admin sees every key, and its name
	names := map[string]string{}
	for _, row := range Must(admin.Usage(testutil.UsageQuery{InstitutionID: orgID, GroupBy: []string{"apiKey"}})).Rows {
		s.Require().NotNil(row.ApiKey)
		s.NotEmpty(testutil.Ref(row.ApiKeyId))
		names[testutil.Ref(row.ApiKeyId)] = testutil.Text(row.ApiKey.Name)
		s.Equal(testutil.Ref(row.ApiKeyId) == siteKeyID, row.ApiKey.Site)
	}
	s.Equal(map[string]string{
		siteKeyID:                     "Site Key",
		key.ApiKeyId.String():         "Organisation Key",
		ownKey.ApiKeyId.String():      "Private Key",
		strangerKey.ApiKeyId.String(): "Sponsor Key",
	}, names, "the admin names every key")

	// nobody else: one without key and organisation, the head of another
	// organisation without a key, a guest of the workshop
	thirdOrg := Must(admin.CreateInstitution(testutil.Unique("Usage Third Org")))
	thirdHead := s.CreateUser("usage-org-third-head")
	Must(thirdHead.AcceptInvite(Must(admin.InviteToInstitution(thirdOrg.Id.String(), "head", thirdHead.ID)).Id.String()))
	for name, caller := range map[string]*testutil.UserClient{"an outsider": outsider, "another organisation's head": thirdHead, "a guest": guest} {
		for scope, q := range map[string]testutil.UsageQuery{
			"everything": {}, "the organisation": playedIn, "what it paid": {PayingInstitutionID: orgID},
			"what it paid outside": paidOutside, "the workshop": {WorkshopID: workshopID}, "its key": {ApiKeyID: keyID},
		} {
			s.Empty(Must(caller.Usage(q)).Rows, "%s asks for %s", name, scope)
		}
	}
	s.False(Must(guest.GetWorkshop(workshopID)).MayReadUsage)

	// a deleted game and a deleted workshop are named as deleted
	MustSucceed(head.DeleteGame(gameID))
	Must(head.SetActiveWorkshop(nil))
	MustSucceed(head.DeleteWorkshop(workshopID))
	rows := Must(head.Usage(testutil.UsageQuery{WorkshopID: workshopID, GroupBy: []string{"workshop", "game"}})).Rows
	s.Require().Len(rows, 1)
	s.Require().NotNil(rows[0].Workshop)
	s.True(rows[0].Workshop.Deleted)
	s.Nil(rows[0].Workshop.Name)
	s.Require().NotNil(rows[0].Game)
	s.True(rows[0].Game.Deleted)
}

// outsideInstitutionId takes an id only.
func (s *UsageTestSuite) TestOutsideAnOrganisationTakesAnId() {
	alice := s.CreateUser("usage-outside")
	for _, value := range []string{"none", "mine"} {
		_, err := alice.Usage(testutil.UsageQuery{OutsideInstitutionID: value})
		s.BadRequest(err, value)
	}
}

// A caller who is not signed in is refused.
func (s *UsageTestSuite) TestAVisitorIsRefused() {
	_, err := s.Public().Usage(testutil.UsageQuery{})
	s.Unauthorized(err)
}

// The query refuses what it does not know: a grouping, a purpose, a day or
// an id that is none.
func (s *UsageTestSuite) TestTheQueryRefusesWhatItDoesNotKnow() {
	alice := s.CreateUser("usage-strict")
	for name, q := range map[string]testutil.UsageQuery{
		"an unknown grouping":    {GroupBy: []string{"player"}},
		"a grouping named twice": {GroupBy: []string{"month", "month"}},
		"an unknown purpose":     {Purpose: "test"},
		"a from that is no day":  {From: "2026-13-01"},
		"a to that is no day":    {To: "yesterday"},
		"a to before its from":   {From: "2026-02-01", To: "2026-01-31"},
		"a key that is no id":    {ApiKeyID: "mine"},
		"usage without a key":    {ApiKeyID: "none"},
		"usage without a share":  {ApiKeyShareID: "none"},
		"a game that is no id":   {GameID: "mine"},
	} {
		_, err := alice.Usage(q)
		s.BadRequest(err, name)
	}
}
