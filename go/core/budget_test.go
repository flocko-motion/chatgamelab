package core

import (
	"strings"
	"testing"
	"time"

	"cgl/lang"
)

func eur(n int32) *int32 { return &n }

// A key is open below its first amount, economical from it, spent from the
// second; an amount not set never applies.
func TestBudgetStateFollowsTheTwoAmounts(t *testing.T) {
	for _, c := range []struct {
		name          string
		spentEUR      float64
		economy, stop *int32
		want          BudgetState
	}{
		{"no budget", 1000, nil, nil, BudgetOpen},
		{"below the first", 4.99, eur(5), eur(10), BudgetOpen},
		{"at the first", 5, eur(5), eur(10), BudgetEconomical},
		{"between", 7.5, eur(5), eur(10), BudgetEconomical},
		{"at the second", 10, eur(5), eur(10), BudgetSpent},
		{"only a first", 50, eur(5), nil, BudgetEconomical},
		{"only a second", 9.99, nil, eur(10), BudgetOpen},
		{"only a second, reached", 10, nil, eur(10), BudgetSpent},
	} {
		if got := (Budget{EconomyEUR: c.economy, StopEUR: c.stop}).State(c.spentEUR); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// A budget holds whole euros above nothing and up to a million, and its stop
// lies above its economy amount where both are set.
func TestABudgetsStopLiesAboveItsEconomyAmount(t *testing.T) {
	for _, c := range []struct {
		name          string
		economy, stop *int32
		ok            bool
	}{
		{"none", nil, nil, true},
		{"only economy", eur(20), nil, true},
		{"only stop", nil, eur(10), true},
		{"stop above economy", eur(20), eur(30), true},
		{"stop at economy", eur(20), eur(20), false},
		{"stop below economy", eur(20), eur(10), false},
		{"nothing", eur(0), nil, false},
		{"beyond a million", nil, eur(1_000_001), false},
	} {
		err := Budget{EconomyEUR: c.economy, StopEUR: c.stop}.check()
		if (err == nil) != c.ok {
			t.Errorf("%s: %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

// The budget's month is the calendar month in Europe/Berlin: an evening of
// the month's last day in UTC is already the next month in Berlin.
func TestBudgetMonthIsBerlins(t *testing.T) {
	at := time.Date(2026, 11, 30, 23, 30, 0, 0, time.UTC) // 1 December, 00:30 in Berlin
	m := budgetMonth(at)
	if m.Name != "2026-12" {
		t.Errorf("month %q, want 2026-12", m.Name)
	}
	if got := m.First.Format(time.DateOnly); got != "2026-12-01" {
		t.Errorf("first day %s", got)
	}
	if got := m.Last.Format(time.DateOnly); got != "2026-12-31" {
		t.Errorf("last day %s", got)
	}
	if got := m.Next.Format(time.DateOnly); got != "2027-01-01" {
		t.Errorf("next month begins %s", got)
	}
}

// The mail says the state once and the spending on its own line, with money
// and the day as the owner's language writes them.
func TestBudgetMailSaysTheStateOnceInTheOwnersLanguage(t *testing.T) {
	notice := BudgetNotice{KeyName: "Class key", StopEUR: eur(5), SpentEUR: 6.4,
		Renews: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}
	b := Branding{SiteName: "Site", OperatorName: "Operator"}

	de := budgetMail(BudgetSpent, notice, "Ada", "de", b)
	for _, want := range []string{"5 €", "6 €", "01.01.2027"} {
		if !strings.Contains(de.Body, want) {
			t.Errorf("de mail lacks %q:\n%s", want, de.Body)
		}
	}
	state := lang.Text("de", "mail.budget.spent", map[string]string{"key": "Class key", "stop": "5 €"})
	if n := strings.Count(de.Body, state); n != 1 {
		t.Errorf("the state is said %d times, want once:\n%s", n, de.Body)
	}

	en := budgetMail(BudgetSpent, notice, "Ada", "en", b)
	for _, want := range []string{"€6", "01/01/2027"} {
		if !strings.Contains(en.Body, want) {
			t.Errorf("en mail lacks %q:\n%s", want, en.Body)
		}
	}
}
