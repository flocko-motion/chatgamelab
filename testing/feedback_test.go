package testing

import (
	"strings"
	"testing"
	"time"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// FeedbackTestSuite checks feedback (#703): the forms of an organisation and
// of the site, which one applies to a session, the one response a player
// gives in it, and what outlives what.
type FeedbackTestSuite struct {
	testutil.BaseSuite
}

func TestFeedbackSuite(t *testing.T) {
	s := &FeedbackTestSuite{}
	s.SuiteName = "Feedback"
	suite.Run(t, s)
}

// feedbackWorld is an organisation with a workshop its key pays for, a guest
// in it, and a game of the guest's.
type feedbackWorld struct {
	org, workshop, game, share string
	head, staff, guest         *testutil.UserClient
}

func (s *FeedbackTestSuite) world() feedbackWorld {
	admin := s.DevUser()
	w := feedbackWorld{org: Must(admin.CreateInstitution(testutil.Unique("Feedback"))).Id.String()}
	member := func(role string) *testutil.UserClient {
		u := s.CreateUser(testutil.Unique(role))
		Must(u.AcceptInvite(Must(admin.InviteToInstitution(w.org, role, u.ID)).Id.String()))
		return u
	}
	w.head, w.staff = member("head"), member("staff")
	w.workshop = Must(w.head.CreateWorkshop(w.org, testutil.Unique("Werkstatt"))).Id.String()
	key := Must(w.head.AddApiKey(testutil.Unique("mock-feedback"), "Feedback key", "mock")).Id.String()
	w.share = Must(w.head.ShareApiKeyWithInstitution(key, w.org)).Id.String()
	Must(w.head.SetWorkshopApiKey(w.workshop, &w.share))
	w.guest = Must(s.JoinWorkshop(*Must(w.head.CreateWorkshopInvite(w.workshop)).InviteToken))
	w.game = Must(w.guest.UploadGame("alien-first-contact")).Id.String()
	return w
}

// survey is a form with a question of each kind.
func survey() testutil.FeedbackFormDraft {
	return testutil.FeedbackFormDraft{
		Name: testutil.Unique("Umfrage"),
		Questions: []testutil.FeedbackQuestion{
			testutil.AskText("Wie war es?"),
			testutil.Remembered(testutil.AskOneOf("Wie alt bist du?", "unter 14", "14 oder älter")),
			testutil.AskAnyOf("Was mochtest du?", "Bilder", "Text", "Ton"),
		},
	}
}

// workshopForm is a new form of the organisation's, used in the workshop.
func (s *FeedbackTestSuite) workshopForm(w feedbackWorld) testutil.FeedbackForm {
	form := Must(w.head.CreateFeedbackForm(survey()))
	Must(w.head.UseFeedbackFormInWorkshop(w.workshop, form.Id.String()))
	return form
}

// siteForm is a new site form, active until the test ends.
func (s *FeedbackTestSuite) siteForm() testutil.FeedbackForm {
	admin := s.DevUser()
	form := Must(admin.CreateFeedbackForm(survey()))
	Must(admin.UseFeedbackFormOnSite(form.Id.String()))
	s.T().Cleanup(func() { Must(admin.UseFeedbackFormOnSite("")) })
	return form
}

// An organisation's forms are shared: staff change what the head wrote. A
// question kept keeps its id.
func (s *FeedbackTestSuite) TestHeadAndStaffShareTheirForms() {
	w := s.world()
	form := Must(w.head.CreateFeedbackForm(survey()))
	s.Equal(3, form.TimerMinutes, "the default timer")
	s.Require().NotNil(form.Institution)
	s.Equal(w.org, form.Institution.Id.String())
	s.True(form.Questions[1].Remember)

	five := 5
	changed := Must(w.staff.UpdateFeedbackForm(form.Id.String(), testutil.FeedbackFormDraft{
		Name: "Neu", TimerMinutes: &five, LeaveTrigger: true,
		Questions: []testutil.FeedbackQuestion{testutil.Kept(form, 1), testutil.AskText("Und sonst?")},
	}))
	s.Equal("Neu", changed.Name)
	s.Equal(5, changed.TimerMinutes)
	s.True(changed.LeaveTrigger)
	s.Require().Len(changed.Questions, 2)
	s.Equal(form.Questions[1].Id, changed.Questions[0].Id)

	s.Len(Must(w.staff.ListFeedbackForms()), 1)
	s.Empty(Must(w.staff.ListFeedbackForms("site")))
	MustSucceed(w.staff.DeleteFeedbackForm(form.Id.String()))
	s.Empty(Must(w.head.ListFeedbackForms()))
}

func (s *FeedbackTestSuite) TestAFormIsCheckedAsItIsWritten() {
	w := s.world()
	refused := func(why string, change func(d *testutil.FeedbackFormDraft)) {
		d := survey()
		change(&d)
		_, err := w.head.CreateFeedbackForm(d)
		s.Invalid(err, why)
	}
	zero := 0
	refused("no name", func(d *testutil.FeedbackFormDraft) { d.Name = " " })
	refused("no minutes", func(d *testutil.FeedbackFormDraft) { d.TimerMinutes = &zero })
	refused("no wording", func(d *testutil.FeedbackFormDraft) { d.Questions[0].Text = "" })
	refused("an unknown kind", func(d *testutil.FeedbackFormDraft) { d.Questions[0].Kind = "smiley" })
	refused("one option", func(d *testutil.FeedbackFormDraft) { d.Questions[1] = testutil.AskOneOf("?", "ja") })
	refused("an option twice", func(d *testutil.FeedbackFormDraft) { d.Questions[1] = testutil.AskOneOf("?", "ja", "ja") })
	refused("another form's question", func(d *testutil.FeedbackFormDraft) {
		d.Questions[0] = testutil.Kept(Must(w.head.CreateFeedbackForm(survey())), 0)
	})
}

// A workshop uses its own organisation's forms, the site its own.
func (s *FeedbackTestSuite) TestAFormIsUsedOnlyWhereItBelongs() {
	admin, w, other := s.DevUser(), s.world(), s.world()
	theirs := Must(other.head.CreateFeedbackForm(survey())).Id.String()
	sites := Must(admin.CreateFeedbackForm(survey())).Id.String()

	_, err := w.head.UseFeedbackFormInWorkshop(w.workshop, theirs)
	s.NotFound(err, "another organisation's form")
	_, err = admin.UseFeedbackFormInWorkshop(w.workshop, theirs)
	s.Invalid(err, "another organisation's form, by the admin")
	_, err = admin.UseFeedbackFormInWorkshop(w.workshop, sites)
	s.Invalid(err, "the site's form")
	_, err = admin.UseFeedbackFormOnSite(theirs)
	s.Invalid(err, "an organisation's form on the site")

	form := s.workshopForm(w).Id
	s.Equal(form, *Must(w.head.GetWorkshop(w.workshop)).FeedbackFormId)
	s.Nil(Must(w.guest.GetWorkshop(w.workshop)).FeedbackFormId, "the workshop's settings are not its guests'")
	s.Nil(Must(w.head.UseFeedbackFormInWorkshop(w.workshop, "")).FeedbackFormId)
}

// The workshop's form applies first, then the site's; without either there
// is no feedback.
func (s *FeedbackTestSuite) TestWhichFormAppliesInAWorkshop() {
	w := s.world()
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	s.Nil(Must(w.guest.SessionFeedback(session)).Form)
	_, err := w.guest.GiveFeedback(session)
	s.NotFound(err, "no form applies")

	site := s.siteForm()
	s.Equal(site.Id, Must(w.guest.SessionFeedback(session)).Form.Id)

	form := s.workshopForm(w)
	s.Equal(form.Id, Must(w.guest.SessionFeedback(session)).Form.Id)
}

// Through a share link, the shared game's workshop decides, also where the
// link is no workshop's.
func (s *FeedbackTestSuite) TestWhichFormAppliesThroughAShareLink() {
	w := s.world()
	site, form := s.siteForm(), s.workshopForm(w)

	link := Must(w.head.CreateGameShare(w.game, w.share, nil))
	session := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	s.Equal(form.Id, Must(s.Public().SessionFeedback(session)).Form.Id)

	own := Must(w.head.UploadGame("alien-first-contact")).Id.String()
	link = Must(w.head.CreateGameShare(own, w.share, nil))
	session = Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	s.Equal(site.Id, Must(s.Public().SessionFeedback(session)).Form.Id, "a game of no workshop")
}

// One response per session: giving it again replaces it. It holds each
// question as it was worded, and what is empty is left out.
func (s *FeedbackTestSuite) TestAPlayerGivesOneResponseAndChangesIt() {
	w := s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	s.Nil(Must(w.guest.SessionFeedback(session)).Response)

	Must(w.guest.GiveFeedbackBy("timer", session, testutil.Answer(form, 0, "Gut"), testutil.Answer(form, 1)))
	given := Must(w.guest.GiveFeedbackBy("leaving", session,
		testutil.Answer(form, 2, "Bilder", "Ton"), testutil.Answer(form, 0, " Sehr gut ")))
	s.Require().NotNil(given.Response)
	s.Len(given.Response.Answers, 2)

	responses := Must(w.staff.ListFeedbackResponses())
	s.Require().Len(responses, 1)
	s.EqualValues("leaving", responses[0].Trigger)
	s.Equal(w.game, responses[0].Game.Id.String())
	s.Equal(w.workshop, responses[0].Workshop.Id.String())
	s.False(responses[0].SessionShared)

	edited := survey()
	edited.Questions = []testutil.FeedbackQuestion{testutil.Kept(form, 0)}
	edited.Questions[0].Text = "Ganz anders gefragt?"
	Must(w.head.UpdateFeedbackForm(form.Id.String(), edited))
	response := Must(w.head.GetFeedbackResponse(responses[0].Id.String()))
	s.Equal("Wie war es?", response.Answers[0].Question)
	s.Equal([]string{"Sehr gut"}, response.Answers[0].Values)
	s.Equal([]string{"Bilder", "Ton"}, response.Answers[1].Values)

	_, err := w.guest.GiveFeedback(session, testutil.Answer(form, 2, "Bilder"))
	s.Refused(err, testutil.CodeFeedbackFormChanged, "the question is gone")
}

func (s *FeedbackTestSuite) TestAnswersFitTheirQuestions() {
	w := s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))

	_, err := w.guest.GiveFeedback(session, testutil.Answer(form, 1, "unter 14", "14 oder älter"))
	s.Invalid(err, "two answers to a single choice")
	_, err = w.guest.GiveFeedback(session, testutil.Answer(form, 1, "100"))
	s.Refused(err, testutil.CodeFeedbackFormChanged, "no option of the question")
	_, err = w.guest.GiveFeedback(session, testutil.Answer(form, 0, "a"), testutil.Answer(form, 0, "b"))
	s.Invalid(err, "a question answered twice")
	_, err = w.guest.GiveFeedback(session, testutil.Answer(form, 0, strings.Repeat("a", 10001)))
	s.Invalid(err, "too long")
	_, err = w.guest.GiveFeedbackBy("guardian", session)
	s.Invalid(err, "an unknown trigger")
	Must(w.guest.GiveFeedback(session))
}

// A workshop paused at its end still takes feedback; a suspended
// organisation takes none.
func (s *FeedbackTestSuite) TestPausedTakesFeedbackSuspendedNone() {
	w := s.world()
	s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	link := Must(w.head.CreateGameShare(w.game, w.share, nil))
	shared := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))

	Must(w.head.EditWorkshop(w.workshop, func(u *testutil.WorkshopUpdate) { u.IsPaused = true }))
	Must(w.guest.GiveFeedback(session))

	Must(s.DevUser().SuspendInstitution(w.org, "Test"))
	_, err := w.guest.GiveFeedback(session)
	s.NotFound(err, "the guest's session")
	_, err = s.Public().GiveFeedback(shared)
	s.Forbidden(err, "the share link's session")
}

// Someone else's organisation may pay for a shared game: suspended, its
// sessions take no feedback either, as they no longer play.
func (s *FeedbackTestSuite) TestASuspendedPayerTakesNoFeedback() {
	w, payer := s.world(), s.world()
	s.workshopForm(w)
	Must(w.head.SetGamePublic(w.game, true))
	link := Must(payer.head.CreateGameShare(w.game, payer.share, nil))
	session := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	Must(s.Public().GiveFeedback(session))

	Must(s.DevUser().SuspendInstitution(payer.org, "Test"))
	_, err := s.Public().GiveFeedback(session)
	s.Forbidden(err)
}

// A response stays with the form it was given with, whatever the workshop
// uses by now: changing it never moves it to other readers.
func (s *FeedbackTestSuite) TestAChangedResponseKeepsItsForm() {
	w := s.world()
	first := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session, testutil.Answer(first, 0, "Gut")))

	s.siteForm()
	Must(w.head.UseFeedbackFormInWorkshop(w.workshop, ""))
	s.Equal(first.Id, Must(w.guest.SessionFeedback(session)).Form.Id)
	Must(w.guest.GiveFeedback(session, testutil.Answer(first, 0, "Besser")))

	responses := Must(w.head.ListFeedbackResponses())
	s.Require().Len(responses, 1)
	s.Equal(first.Id, responses[0].Form.Id)
	s.Equal(w.workshop, responses[0].Workshop.Id.String())
}

// Deleting the active site form leaves the site without one.
func (s *FeedbackTestSuite) TestTheActiveSiteFormIsDeleted() {
	admin, w := s.DevUser(), s.world()
	form := s.siteForm()
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session))

	MustSucceed(admin.DeleteFeedbackForm(form.Id.String()))
	s.Nil(Must(admin.GetSystemSettings()).Feedback.FormId)
	s.Nil(Must(w.guest.SessionFeedback(session)).Form)
	s.Empty(Must(admin.ListFeedbackResponses(testutil.OfForm(form))))
}

// What a response names is gone, and it stays.
func (s *FeedbackTestSuite) TestAResponseOutlivesSessionGameAccountAndWorkshop() {
	w := s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session, testutil.Answer(form, 0, "Gut")))
	id := Must(w.head.ListFeedbackResponses())[0].Id.String()
	name := Must(w.head.GetWorkshop(w.workshop)).Name

	MustSucceed(w.guest.DeleteSession(session))
	_, err := w.guest.SessionFeedback(session)
	s.NotFound(err, "without its session, the player no longer sees it")
	s.Equal("Gut", Must(w.head.GetFeedbackResponse(id)).Answers[0].Values[0])

	MustSucceed(w.head.DeleteWorkshop(w.workshop)) // with its guest and the guest's game
	s.False(s.AccountStored(w.guest.ID))
	response := Must(w.head.GetFeedbackResponse(id))
	s.Equal(name, response.Workshop.Name)
	s.NotEmpty(response.Game.Name)
}

// Deleting a form takes its responses along, and whatever used it uses none.
func (s *FeedbackTestSuite) TestAFormTakesItsResponsesAlong() {
	w := s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session))
	s.Equal(1, Must(w.head.GetFeedbackForm(form.Id.String())).ResponseCount)

	MustSucceed(w.head.DeleteFeedbackForm(form.Id.String()))
	s.Empty(Must(w.head.ListFeedbackResponses()))
	s.Nil(Must(w.head.GetWorkshop(w.workshop)).FeedbackFormId)
	s.Nil(Must(w.guest.SessionFeedback(session)).Form)
}

func (s *FeedbackTestSuite) TestAnOrganisationTakesItsFormsAndResponsesAlong() {
	admin, w := s.DevUser(), s.world()
	form := s.workshopForm(w)
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	s.Len(Must(admin.ListFeedbackResponses(testutil.OfForm(form))), 1)

	MustSucceed(admin.DeleteInstitution(w.org))
	_, err := admin.GetFeedbackForm(form.Id.String())
	s.NotFound(err)
	s.Empty(Must(admin.ListFeedbackResponses(testutil.OfForm(form))))
}

// The responses narrow by form and workshop, and what the filter shows is
// deleted together.
func (s *FeedbackTestSuite) TestResponsesAreFilteredAndDeletedTogether() {
	w := s.world()
	first := s.workshopForm(w)
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	second := s.workshopForm(w)
	otherGame := Must(w.guest.UploadGame("alien-first-contact")).Id.String()
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(otherGame)))))

	s.Len(Must(w.head.ListFeedbackResponses()), 2)
	s.Len(Must(w.head.ListFeedbackResponses(testutil.OfForm(first))), 1)
	s.Len(Must(w.head.ListFeedbackResponses(testutil.OfWorkshop(w.workshop))), 2)
	s.Empty(Must(w.head.ListFeedbackResponses(testutil.OfForm(first), testutil.OfForm(second))))
	page := Must(w.head.ListFeedbackResponsesPage(testutil.ListQuery{Limit: 1}))
	s.Len(page.Items, 1)
	s.Equal(2, page.Total)
	_, err := w.head.ListFeedbackResponses("form:nonsense")
	s.Invalid(err)
	_, err = w.head.DeleteFeedbackResponses("form:nonsense")
	s.Invalid(err, "an unknown filter deletes nothing")
	_, err = w.head.DeleteFeedbackResponses()
	s.Invalid(err, "no filter, which would be all of them")

	s.Equal(1, Must(w.head.DeleteFeedbackResponses(testutil.OfForm(first))))
	left := Must(w.head.ListFeedbackResponses())
	s.Require().Len(left, 1)
	s.Equal(second.Id, left[0].Form.Id)
	MustSucceed(w.staff.DeleteFeedbackResponse(left[0].Id.String()))
	s.Empty(Must(w.head.ListFeedbackResponses()))
}

// The responses narrow by the time they were given, for head and admin alike;
// the download and deleting together keep to it.
func (s *FeedbackTestSuite) TestResponsesAreFilteredByTime() {
	w := s.world()
	form := s.workshopForm(w)
	of := testutil.OfForm(form)
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	otherGame := Must(w.guest.UploadGame("alien-first-contact")).Id.String()
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(otherGame)))))
	page := Must(w.head.ListFeedbackResponsesPage(testutil.ListQuery{SortBy: "createdAt", SortDir: "asc"}))
	s.Require().Len(page.Items, 2)
	first, second := page.Items[0], page.Items[1]

	onlyOne := func(want testutil.FeedbackResponse, got []testutil.FeedbackResponse) {
		s.Require().Len(got, 1)
		s.Equal(want.Id, got[0].Id)
	}
	onlyOne(first, Must(w.head.ListFeedbackResponses(testutil.Before(second.CreatedAt))))
	onlyOne(second, Must(w.head.ListFeedbackResponses(testutil.From(second.CreatedAt))))
	onlyOne(first, Must(s.DevUser().ListFeedbackResponses(of, testutil.From(first.CreatedAt), testutil.Before(second.CreatedAt))))
	s.Empty(Must(w.head.ListFeedbackResponses(testutil.Before(first.CreatedAt))))
	s.Empty(Must(w.head.ListFeedbackResponses(testutil.From(second.CreatedAt), testutil.Before(second.CreatedAt))))
	_, err := w.head.ListFeedbackResponses("from:yesterday")
	s.Invalid(err)
	_, err = w.head.DeleteFeedbackResponses("before:")
	s.Invalid(err, "an unknown filter deletes nothing")

	s.Len(Must(w.head.DownloadFeedback(testutil.From(second.CreatedAt))), 3, "one response, table and README")
	s.Equal(1, Must(w.head.DeleteFeedbackResponses(testutil.Before(second.CreatedAt))))
	onlyOne(second, Must(w.head.ListFeedbackResponses()))
}

// Who confirmed deleting one response does not delete a second that came in
// meanwhile.
func (s *FeedbackTestSuite) TestDeletingTogetherKeepsToTheCount() {
	w := s.world()
	form := s.workshopForm(w)
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	otherGame := Must(w.guest.UploadGame("alien-first-contact")).Id.String()
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(otherGame)))))

	s.Conflict(w.head.DeleteCountedFeedbackResponses(1, testutil.OfForm(form)))
	s.Len(Must(w.head.ListFeedbackResponses()), 2)
	MustSucceed(w.head.DeleteCountedFeedbackResponses(2, testutil.OfForm(form)))
	s.Empty(Must(w.head.ListFeedbackResponses()))
}

// A shared session is part of its response; saving again without sharing
// takes it back.
func (s *FeedbackTestSuite) TestASharedSessionComesWithItsResponse() {
	w := s.world()
	s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session))
	id := Must(w.head.ListFeedbackResponses())[0].Id.String()
	s.Equal(testutil.PublicSessionID(session), id, "a response does not give its session away")

	s.SessionWasShared(session, "Hallo", "block a: Hallo")
	s.True(Must(w.head.ListFeedbackResponses())[0].SessionShared)
	response := Must(w.head.GetFeedbackResponse(id))
	s.Equal("Hallo", *response.Transcript)
	s.Equal("block a: Hallo", *response.Log)

	Must(w.guest.GiveFeedback(session))
	response = Must(w.head.GetFeedbackResponse(id))
	s.False(response.SessionShared)
	s.Nil(response.Transcript)
	s.Nil(response.Log)
}

// With the player's consent, saving copies the session as it is now; saving
// again takes a fresh copy, also once the server has let the session go.
func (s *FeedbackTestSuite) TestAPlayerSharesTheirSession() {
	w := s.world()
	s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.SettledState(session))
	given := Must(w.guest.GiveFeedbackSharingSession(session))
	s.True(given.Response.SessionShared)
	id := testutil.PublicSessionID(session)
	first := Must(w.head.GetFeedbackResponse(id))
	s.NotContains(*first.Transcript, "I wave at the ship")
	s.Contains(*first.Log, "== Timeline ==")

	MustSucceed(w.guest.Say(session, "I wave at the ship"))
	s.Eventually(func() bool {
		Must(w.guest.GiveFeedbackSharingSession(session))
		return strings.Contains(*Must(w.head.GetFeedbackResponse(id)).Transcript, "I wave at the ship")
	}, 10*time.Second, 200*time.Millisecond, "a fresh copy holds the turn played since")

	s.RestartBackend()
	Must(w.guest.GiveFeedbackSharingSession(session))
	again := Must(w.head.GetFeedbackResponse(id))
	s.Contains(*again.Transcript, "I wave at the ship")
	s.NotContains(*again.Transcript+*again.Log, session, "a session's id opens it")
}

// A share link's guest shares their session as well; nobody shares someone
// else's.
func (s *FeedbackTestSuite) TestWhoSharesASession() {
	w := s.world()
	s.workshopForm(w)
	link := Must(w.head.CreateGameShare(w.game, w.share, nil))
	shared := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	s.True(Must(s.Public().GiveFeedbackSharingSession(shared)).Response.SessionShared)

	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	_, err := w.staff.GiveFeedbackSharingSession(session)
	s.NotFound(err, "someone else's session")
}

// A session the server cannot load now is not shared, and says so; what was
// shared before stays, and the answers can be saved without it.
func (s *FeedbackTestSuite) TestASessionThatCannotBeLoadedIsNotShared() {
	w := s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedbackSharingSession(session))
	Must(w.head.EditWorkshop(w.workshop, func(u *testutil.WorkshopUpdate) { u.IsPaused = true }))
	Must(w.guest.GiveFeedbackSharingSession(session))

	s.RestartBackend()
	_, err := w.guest.GiveFeedbackSharingSession(session, testutil.Answer(form, 0, "Gut"))
	s.Refused(err, testutil.CodeSessionNotShareable)
	s.True(Must(w.guest.SessionFeedback(session)).Response.SessionShared)
	s.False(Must(w.guest.GiveFeedback(session, testutil.Answer(form, 0, "Gut"))).Response.SessionShared)
}

// The download holds what the list shows for the same filter, and only what
// the caller may read.
func (s *FeedbackTestSuite) TestTheResponsesAreDownloaded() {
	w, other := s.world(), s.world()
	form := s.workshopForm(w)
	otherGame := Must(w.guest.UploadGame("alien-first-contact")).Id.String()
	shared, alone := Must(w.guest.CreateSession(testutil.ForGame(w.game))), Must(w.guest.CreateSession(testutil.ForGame(otherGame)))
	Must(w.guest.GiveFeedback(shared, testutil.Answer(form, 0, "Gut"), testutil.Answer(form, 2, "Bilder", "Ton")))
	Must(w.guest.GiveFeedback(alone, testutil.Answer(form, 1, "unter 14")))
	s.SessionWasShared(shared, "Hallo", "block a: Hallo")
	s.workshopForm(other)
	Must(other.guest.GiveFeedback(Must(other.guest.CreateSession(testutil.ForGame(other.game)))))

	files := Must(w.staff.DownloadFeedback())
	sharedID, aloneID := testutil.PublicSessionID(shared), testutil.PublicSessionID(alone)
	names := []string{}
	for name, text := range files {
		names = append(names, name)
		s.NotContains(name+text, shared, "a session's id opens it")
		s.NotContains(name+text, alone, "a session's id opens it")
	}
	s.ElementsMatch([]string{sharedID + ".yaml", sharedID + ".transcript.txt", sharedID + ".log.txt",
		aloneID + ".yaml", "responses.csv", "README.txt"}, names)
	s.Contains(files[sharedID+".yaml"], "Wie war es?")
	s.Contains(files[sharedID+".transcript.txt"], "Hallo")
	s.Contains(files[sharedID+".log.txt"], "block a: Hallo")
	s.Contains(files["responses.csv"], "Wie war es?,Wie alt bist du?,Was mochtest du?")
	s.Contains(files["responses.csv"], "Bilder; Ton")

	s.Len(Must(w.head.DownloadFeedback(testutil.OfForm(form))), 6)
	s.Len(Must(w.head.DownloadFeedback(testutil.OfForm(Must(w.head.CreateFeedbackForm(survey()))))), 2, "no response, only table and README")
	s.Contains(Must(s.DevUser().DownloadFeedback(testutil.OfWorkshop(w.workshop))), sharedID+".yaml")
	_, err := w.head.DownloadFeedback("form:nonsense")
	s.Invalid(err)
}

// The responses can be narrowed to the forms and workshops they name, a
// deleted workshop included; another organisation's stay unknown.
func (s *FeedbackTestSuite) TestWhatTheResponsesCanBeNarrowedTo() {
	w, other := s.world(), s.world()
	form := s.workshopForm(w)
	Must(w.head.CreateFeedbackForm(survey())) // without responses
	name := Must(w.head.GetWorkshop(w.workshop)).Name
	Must(w.guest.GiveFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	MustSucceed(w.head.DeleteWorkshop(w.workshop))

	forms, workshops, err := w.staff.FeedbackResponseChoices()
	s.Require().NoError(err)
	s.Equal([]string{form.Name}, forms)
	s.Equal([]string{name}, workshops)

	forms, workshops, err = other.head.FeedbackResponseChoices()
	s.Require().NoError(err)
	s.Empty(forms)
	s.Empty(workshops)

	forms, _, err = s.DevUser().FeedbackResponseChoices()
	s.Require().NoError(err)
	s.Contains(forms, form.Name)
}

// A dev server hands a developer the session's log, each prompt as it was
// sent; whoever may not play the session gets none.
func (s *FeedbackTestSuite) TestADevServerHandsOutTheLog() {
	w := s.world()
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	MustSucceed(w.guest.Say(session, "I wave at the ship"))
	s.Eventually(func() bool {
		return strings.Contains(Must(w.guest.SessionLog(session)).Transcript, "I wave at the ship")
	}, 10*time.Second, 100*time.Millisecond)
	s.Contains(Must(w.guest.SessionLog(session)).Log, "STRICT RULES: ")

	_, err := s.CreateUser(testutil.Unique("log-stranger")).SessionLog(session)
	s.Refused(err, testutil.CodeDenied)
}

// A debug snapshot is the session as text for the admin alone. It takes no
// form, and creating it again refreshes it under the same id.
func (s *FeedbackTestSuite) TestAPlayerCreatesADebugSnapshot() {
	admin, w := s.DevUser(), s.world()
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.SettledState(session))
	s.Nil(Must(w.guest.SessionFeedback(session)).Form)

	id := Must(w.guest.CreateDebugSnapshot(session))
	s.NotEqual(session, id, "a session's id opens it")
	s.NotEqual(testutil.PublicSessionID(session), id, "that is its feedback's id")
	snapshot := Must(admin.GetFeedbackResponse(id))
	s.Nil(snapshot.Form)
	s.Empty(snapshot.Answers)
	s.EqualValues("snapshot", snapshot.Trigger)
	s.Equal(w.game, snapshot.Game.Id.String())
	s.Contains(*snapshot.Log, "version: ")
	s.NotContains(*snapshot.Transcript+*snapshot.Log, session, "a session's id opens it")

	MustSucceed(w.guest.Say(session, "I wave at the ship"))
	s.Eventually(func() bool {
		s.Equal(id, Must(w.guest.CreateDebugSnapshot(session)))
		return strings.Contains(*Must(admin.GetFeedbackResponse(id)).Transcript, "I wave at the ship")
	}, 10*time.Second, 200*time.Millisecond, "a fresh copy holds the turn played since")
	s.Len(Must(admin.ListFeedbackResponses(testutil.DebugSnapshots, testutil.OfWorkshop(w.workshop))), 1)
}

// A snapshot and the session's feedback stand beside each other: neither
// changes the other, whichever comes first.
func (s *FeedbackTestSuite) TestADebugSnapshotLeavesTheFeedbackAlone() {
	admin, w := s.DevUser(), s.world()
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	id := Must(w.guest.CreateDebugSnapshot(session))
	form := s.workshopForm(w)
	feedback := Must(w.guest.SessionFeedback(session))
	s.Equal(form.Id, feedback.Form.Id, "the form that applies still applies")
	s.Nil(feedback.Response, "a snapshot is no response")

	Must(w.guest.GiveFeedback(session, testutil.Answer(form, 0, "Gut")))
	s.Equal(id, Must(w.guest.CreateDebugSnapshot(session)))
	given := Must(w.guest.SessionFeedback(session)).Response
	s.Equal([]string{"Gut"}, given.Answers[0].Values)
	s.False(given.SessionShared, "only the snapshot holds the session")
	Must(w.guest.GiveFeedback(session, testutil.Answer(form, 0, "Besser")))
	s.NotEmpty(*Must(admin.GetFeedbackResponse(id)).Transcript)

	MustSucceed(w.head.DeleteFeedbackForm(form.Id.String()))
	Must(admin.GetFeedbackResponse(id))
}

// Only the admin finds, reads, downloads and deletes a snapshot, by its id or
// among all of them; the organisation's head and staff don't see it.
func (s *FeedbackTestSuite) TestOnlyTheAdminReadsDebugSnapshots() {
	admin, w := s.DevUser(), s.world()
	form := s.workshopForm(w)
	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	Must(w.guest.GiveFeedback(session))
	id := Must(w.guest.CreateDebugSnapshot(session))

	for _, reader := range []*testutil.UserClient{w.head, w.staff} {
		listed := Must(reader.ListFeedbackResponses())
		s.Require().Len(listed, 1)
		s.Equal(form.Id, listed[0].Form.Id)
		s.Empty(Must(reader.ListFeedbackResponses(testutil.DebugSnapshots)))
		s.False(Must(reader.OffersDebugSnapshots()))
		_, err := reader.GetFeedbackResponse(id)
		s.NotFound(err)
		s.NotFound(reader.DeleteFeedbackResponse(id))
		s.NotContains(Must(reader.DownloadFeedback()), id+".yaml")
	}

	s.True(Must(admin.OffersDebugSnapshots()))
	found := Must(admin.ListFeedbackResponsesPage(testutil.ListQuery{Search: id})).Items
	s.Require().Len(found, 1, "the player's message names its id")
	s.Equal(id, found[0].Id.String())
	s.Len(Must(admin.ListFeedbackResponsesPage(testutil.ListQuery{Search: testutil.PublicSessionID(session)})).Items, 1, "feedback is found by its id too")
	s.Empty(Must(admin.ListFeedbackResponsesPage(testutil.ListQuery{Search: id[:8]})).Items, "a part of an id finds nothing, as many ids hold a short word by chance")
	s.Empty(Must(admin.ListFeedbackResponses(testutil.DebugSnapshots, testutil.OfForm(form))))

	files := Must(admin.DownloadFeedback(testutil.DebugSnapshots, testutil.OfWorkshop(w.workshop)))
	s.Len(files, 5, "the snapshot's three, the table and the README")
	for _, file := range []string{id + ".yaml", id + ".transcript.txt", id + ".log.txt"} {
		s.NotEmpty(files[file], file)
	}
	for name, text := range files {
		s.NotContains(name+text, session, "a session's id opens it")
	}

	s.Equal(1, Must(admin.DeleteFeedbackResponses(testutil.DebugSnapshots, testutil.OfWorkshop(w.workshop))))
	_, err := admin.GetFeedbackResponse(id)
	s.NotFound(err)
	s.Len(Must(w.head.ListFeedbackResponses()), 1, "the feedback stays")
}

// A share link's guest creates a snapshot as well; nobody creates one of
// someone else's session, and a session that cannot be loaded gives none.
func (s *FeedbackTestSuite) TestWhoCreatesADebugSnapshot() {
	admin, w := s.DevUser(), s.world()
	link := Must(w.head.CreateGameShare(w.game, w.share, nil))
	shared := Must(s.Public().CreateSession(testutil.ForShare(link.Token)))
	Must(admin.GetFeedbackResponse(Must(s.Public().CreateDebugSnapshot(shared))))

	session := Must(w.guest.CreateSession(testutil.ForGame(w.game)))
	_, err := w.staff.CreateDebugSnapshot(session)
	s.NotFound(err, "someone else's session")
	_, err = w.guest.GiveFeedbackBy("snapshot", session)
	s.NotFound(err, "no form applies")
	s.workshopForm(w)
	_, err = w.guest.GiveFeedbackBy("snapshot", session)
	s.Invalid(err, "no trigger of a form")

	Must(w.head.EditWorkshop(w.workshop, func(u *testutil.WorkshopUpdate) { u.IsPaused = true }))
	s.RestartBackend()
	_, err = w.guest.CreateDebugSnapshot(session)
	s.Refused(err, testutil.CodeSessionNotShareable)
	s.Len(Must(admin.ListFeedbackResponses(testutil.DebugSnapshots, testutil.OfWorkshop(w.workshop))), 1, "only the link guest's")

	Must(admin.SuspendInstitution(w.org, "Test"))
	_, err = s.Public().CreateDebugSnapshot(shared)
	s.Forbidden(err, "a suspended organisation's session")
}

// The admin sets the texts beside every form; the player gets them.
func (s *FeedbackTestSuite) TestTheSitesTextsStandBesideEveryForm() {
	admin, w := s.DevUser(), s.world()
	note, consent, empty := "Bitte keine Namen.", "Ich bin einverstanden.", ""
	s.Empty(Must(admin.GetSystemSettings()).Feedback.PrivacyNote)
	Must(admin.UpdateSystemSettings(testutil.SettingsUpdate{Feedback: &testutil.FeedbackSettings{PrivacyNote: &note, ConsentText: &consent}}))
	feedback := Must(w.guest.SessionFeedback(Must(w.guest.CreateSession(testutil.ForGame(w.game)))))
	s.Equal(note, feedback.PrivacyNote)
	s.Equal(consent, feedback.ConsentText)

	settings := Must(admin.UpdateSystemSettings(testutil.SettingsUpdate{Feedback: &testutil.FeedbackSettings{PrivacyNote: &empty}}))
	s.Empty(settings.Feedback.PrivacyNote)
	s.Equal(consent, settings.Feedback.ConsentText, "what is not sent stays")
	Must(admin.UpdateSystemSettings(testutil.SettingsUpdate{Feedback: &testutil.FeedbackSettings{ConsentText: &empty}}))
}
