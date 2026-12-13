package testing

import (
	"fmt"
	"testing"
	"time"

	"cgl/testing/testutil"

	"github.com/stretchr/testify/suite"
)

// What lies in an area of the usage page, and who is active (#541).
type UsageAreaTestSuite struct {
	testutil.BaseSuite
}

func TestUsageAreaSuite(t *testing.T) {
	s := &UsageAreaTestSuite{}
	s.SuiteName = "Usage area"
	suite.Run(t, s)
}

// activeDays is how many days the account is marked active.
func (s *UsageAreaTestSuite) activeDays(userID string) int {
	return s.DatabaseCount(fmt.Sprintf(`SELECT count(*) FROM account_activity WHERE user_id = '%s'`, userID))
}

// orgWithWorkshop is an organisation with a head (whose key, shared with the
// organisation, pays the workshop), a staff member, a workshop, a game made
// in it, and a guest of the workshop who has played it.
type orgWithWorkshop struct {
	orgID, workshopID           string
	head, staff, guest          *testutil.UserClient
	headName, staffName         string
	guestName, gameID, keyShare string
}

func (s *UsageAreaTestSuite) orgWithWorkshop(name string) orgWithWorkshop {
	admin := s.DevUser()
	o := orgWithWorkshop{}
	o.orgID = Must(admin.CreateInstitution(testutil.Unique(name))).Id.String()
	o.headName, o.staffName = testutil.Unique(name+"-head"), testutil.Unique(name+"-staff")
	o.head, o.staff = s.CreateUser(o.headName), s.CreateUser(o.staffName)
	Must(o.head.AcceptInvite(Must(admin.InviteToInstitution(o.orgID, "head", o.head.ID)).Id.String()))
	Must(o.staff.AcceptInvite(Must(o.head.InviteToInstitution(o.orgID, "staff", o.staff.ID)).Id.String()))
	key := Must(o.head.AddApiKey("mock-"+o.headName, "Workshop Key", "mock"))
	shared := Must(o.head.ShareApiKeyWithInstitution(key.Id.String(), o.orgID)).Id.String()
	o.workshopID = Must(o.head.CreateWorkshop(o.orgID, "Area Workshop")).Id.String()
	Must(o.head.SetWorkshopApiKey(o.workshopID, &shared))
	Must(o.head.SetActiveWorkshop(&o.workshopID))
	o.gameID = Must(o.head.UploadGame("alien-first-contact")).Id.String()
	Must(o.head.SetActiveWorkshop(nil))

	o.guest = Must(s.JoinWorkshop(*Must(o.head.CreateWorkshopInvite(o.workshopID)).InviteToken))
	o.guestName = Must(o.guest.GetMe()).Name
	id := Must(o.guest.CreateSession(testutil.ForGame(o.gameID)))
	MustSucceed(o.guest.Say(id, "I wave."))
	s.Require().Eventually(func() bool {
		return testutil.UsageTotal(Must(o.head.Usage(testutil.UsageQuery{InstitutionID: o.orgID}))).CostUsd > 0
	}, 20*time.Second, 100*time.Millisecond, "the guest's play left no usage")
	return o
}

// A signed-in request marks the account's day as active, once however many
// requests come; a guest's requests mark nothing.
func (s *UsageAreaTestSuite) TestASignedInRequestMarksTheDayOnce() {
	alice := s.CreateUser(testutil.Unique("area-alice"))
	Must(alice.GetMe())
	Must(alice.GetMe())
	s.Equal(1, s.activeDays(alice.ID), "one day, one row")
	s.Equal(1, s.DatabaseCount(fmt.Sprintf(
		`SELECT count(*) FROM account_activity WHERE user_id = '%s' AND day = (now() AT TIME ZONE 'UTC')::date`, alice.ID)),
		"the day is today, as usage.day")

	// the process remembers the day: a further request writes nothing, even
	// once the row is gone
	s.ForgetActivity(alice.ID)
	Must(alice.GetMe())
	s.Equal(0, s.activeDays(alice.ID), "at most one write per account and day")

	head := s.CreateUser(testutil.Unique("area-guest-head"))
	org := Must(s.DevUser().CreateInstitution(testutil.Unique("Area Guest Org"))).Id.String()
	Must(head.AcceptInvite(Must(s.DevUser().InviteToInstitution(org, "head", head.ID)).Id.String()))
	workshop := Must(head.CreateWorkshop(org, "Guest Workshop")).Id.String()
	guest := Must(s.JoinWorkshop(*Must(head.CreateWorkshopInvite(workshop)).InviteToken))
	Must(guest.GetMe())
	s.Equal(0, s.activeDays(guest.ID), "guests are not marked")
}

// The activity goes with the account.
func (s *UsageAreaTestSuite) TestActivityGoesWithTheAccount() {
	bob := s.CreateUser(testutil.Unique("area-bob"))
	Must(bob.GetMe())
	s.Require().Equal(1, s.activeDays(bob.ID))
	MustSucceed(s.DevUser().DeleteUser(bob.ID))
	s.Equal(0, s.activeDays(bob.ID))
}

// Head and staff count what lies in their organisation and its workshops,
// and list their members and the workshop's guests by name.
func (s *UsageAreaTestSuite) TestAnOrganisationCountsWhatLiesInIt() {
	o := s.orgWithWorkshop("Area Org")
	Must(o.staff.GetMe())

	for _, who := range []*testutil.UserClient{o.head, o.staff} {
		counts := Must(who.UsageCounts(testutil.UsageArea{InstitutionID: o.orgID}))
		s.Require().NotNil(counts.Counts, "%s reads their organisation", who.Name)
		c := counts.Counts
		s.EqualValues(2, c.Persons.Total, "its members: head and staff")
		s.EqualValues(1, testutil.RoleCount(counts, "head"))
		s.EqualValues(1, testutil.RoleCount(counts, "staff"))
		s.EqualValues(0, testutil.RoleCount(counts, "guest"), "a guest is no member")
		s.EqualValues(2, c.Persons.Active)
		s.EqualValues(2, c.Persons.New)
		s.Require().Len(c.Persons.ByActiveDays, 4)
		s.EqualValues(2, c.Persons.ByActiveDays[0].Count, "one day each, this month")
		s.EqualValues(1, c.Persons.ByActiveDays[0].Least)
		s.EqualValues(1, *c.Persons.ByActiveDays[0].Most)
		s.Nil(c.Persons.ByActiveDays[3].Most, "more than 10 has no bound")
		s.EqualValues(1, c.Persons.OwnKey, "the head's key paid the guest's play")
		s.Require().NotNil(c.Workshops)
		s.EqualValues(1, c.Workshops.Total)
		s.EqualValues(1, c.Workshops.Active, "a session was played in it")
		s.EqualValues(1, c.Games.Total)
		s.EqualValues(1, c.Games.New)
		s.Nil(c.Organisations, "organisations are counted for the whole site only")
		s.Require().NotNil(c.ActivitySince)
		s.Equal(time.Now().UTC().Format("2006-01-02"), *c.ActivitySince, "counted from the day the table was made")

		people := Must(who.UsagePeople(testutil.UsageArea{InstitutionID: o.orgID}, 0, 0))
		s.Equal(2, people.Total)
		head := testutil.PersonNamed(people, o.headName)
		s.Require().NotNil(head)
		s.Equal("head", string(*head.Role))
		s.EqualValues(1, head.ActiveDays)
		s.Equal(time.Now().UTC().Format("2006-01-02"), *head.LastActive)
		s.True(head.OwnKey)
		s.False(testutil.PersonNamed(people, o.staffName).OwnKey)

		inWorkshop := Must(who.UsageCounts(testutil.UsageArea{WorkshopID: o.workshopID}))
		s.Require().NotNil(inWorkshop.Counts)
		s.EqualValues(1, inWorkshop.Counts.Persons.Total, "the workshop's guest")
		s.EqualValues(1, testutil.RoleCount(inWorkshop, "guest"))
		s.EqualValues(0, inWorkshop.Counts.Persons.Active, "guests are not marked active")
		s.Nil(inWorkshop.Counts.Workshops, "no workshop lies in a workshop")
		s.EqualValues(1, inWorkshop.Counts.Games.Total)
		guests := Must(who.UsagePeople(testutil.UsageArea{WorkshopID: o.workshopID}, 0, 0))
		s.Equal(1, guests.Total)
		s.NotNil(testutil.PersonNamed(guests, o.guestName))
	}
}

// Nobody reads an area that is not theirs: another organisation's head,
// an individual, a guest. The admin reads every area.
func (s *UsageAreaTestSuite) TestOnlyItsOwnReadAnArea() {
	o := s.orgWithWorkshop("Area Own Org")
	other := s.orgWithWorkshop("Area Other Org")
	individual := s.CreateUser(testutil.Unique("area-individual"))

	for name, area := range map[string]testutil.UsageArea{
		"the organisation": {InstitutionID: o.orgID},
		"its workshop":     {WorkshopID: o.workshopID},
		"the whole site":   {},
	} {
		for _, who := range []*testutil.UserClient{other.head, other.staff, individual, o.guest} {
			counts := Must(who.UsageCounts(area))
			s.Nil(counts.Counts, "%s reads no counts of %s", who.Name, name)
			people := Must(who.UsagePeople(area, 0, 0))
			s.Empty(people.People, "%s lists nobody of %s", who.Name, name)
			s.Zero(people.Total)
		}
	}
	for _, who := range []*testutil.UserClient{o.head, o.staff} {
		s.Nil(Must(who.UsageCounts(testutil.UsageArea{})).Counts, "the whole site is the admin's")
	}

	admin := s.DevUser()
	site := Must(admin.UsageCounts(testutil.UsageArea{}))
	s.Require().NotNil(site.Counts)
	s.Require().NotNil(site.Counts.Organisations)
	s.GreaterOrEqual(site.Counts.Organisations.Total, 2)
	s.GreaterOrEqual(testutil.RoleCount(site, "guest"), 2)
	s.NotNil(Must(admin.UsageCounts(testutil.UsageArea{InstitutionID: o.orgID})).Counts)
	everyone := Must(admin.UsagePeople(testutil.UsageArea{}, 0, 0))
	for _, name := range []string{o.headName, o.staffName, o.guestName, individual.Name} {
		s.NotNil(testutil.PersonNamed(everyone, name), "the admin lists %s", name)
	}
}

// The persons come the most active first, and page.
func (s *UsageAreaTestSuite) TestThePersonsPage() {
	o := s.orgWithWorkshop("Area Paging Org")
	Must(o.staff.GetMe())
	s.ActiveOn(o.staff.ID, 1) // a second day for the staff member
	area := testutil.UsageArea{InstitutionID: o.orgID,
		From: time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02"), To: time.Now().UTC().Format("2006-01-02")}

	first := Must(o.head.UsagePeople(area, 0, 1))
	s.Equal(2, first.Total)
	s.Require().Len(first.People, 1)
	s.Equal(o.staffName, first.People[0].Name, "two days come before one")
	s.EqualValues(2, first.People[0].ActiveDays)
	second := Must(o.head.UsagePeople(area, 1, 1))
	s.Require().Len(second.People, 1)
	s.Equal(o.headName, second.People[0].Name)

	counts := Must(o.head.UsageCounts(area))
	s.EqualValues(1, counts.Counts.Persons.ByActiveDays[0].Count, "the head: one day")
	s.EqualValues(1, counts.Counts.Persons.ByActiveDays[1].Count, "the staff member: two days")
}

// Playing stays anonymous: play holds no account.
func (s *UsageAreaTestSuite) TestPlayHoldsNoAccount() {
	s.Equal(0, s.DatabaseCount(`SELECT count(*) FROM information_schema.columns
		WHERE table_name = 'play' AND column_name IN ('user_id', 'account_id', 'created_by')`))
}

// The query refuses a period it cannot read and an area of two kinds.
func (s *UsageAreaTestSuite) TestTheQueryRefusesWhatItDoesNotKnow() {
	admin := s.DevUser()
	id := "00000000-0000-0000-0000-000000000001"
	for name, area := range map[string]testutil.UsageArea{
		"no day":       {From: "2026-01-01", To: "nope"},
		"to too early": {From: "2026-02-01", To: "2026-01-01"},
		"both ids":     {InstitutionID: id, WorkshopID: id},
		"no id":        {InstitutionID: "none"},
	} {
		_, err := admin.UsageCounts(area)
		s.BadRequest(err, name)
		_, err = admin.UsagePeople(area, 0, 0)
		s.BadRequest(err, name)
	}
	_, err := s.Public().UsageCounts(testutil.UsageArea{})
	s.Unauthorized(err)
}
