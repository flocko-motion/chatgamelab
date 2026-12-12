package testing

import (
	"testing"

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

// A signed-in caller with no usage gets an empty result, with every filter
// and grouping the query offers.
func (s *UsageTestSuite) TestASignedInCallerWithNoUsageGetsAnEmptyResult() {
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
