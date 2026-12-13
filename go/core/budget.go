// package: core / budgets
// type:    logic
// job:     a key's monthly budget: its two amounts, what the key spent this month, and the state that follows
// limits:  what a state allows a session is offer.go's; the owner's notifications of it are budget_notice.go's
package core

import (
	"context"
	"database/sql"
	"time"
	_ "time/tzdata" // the budget's month is Berlin's, even without the system's tzdata

	"cgl/core/internal/store"
	"cgl/db"
	"cgl/log"

	"engine/published"

	"github.com/google/uuid"
)

// A key's owner may give it a monthly budget in euros: two amounts, both
// optional (spec: Budgets). From the first the key is economical: it pays
// only for the economy tier, text only. From the second it is spent: it pays
// nothing more that month, like a revoked key. The month is the calendar
// month in Europe/Berlin; a session counts on the day it started (#502).
//
// The state is never stored: it follows from what the key spent this month,
// read before each turn and at each start, over everything the key paid,
// through all its shares, playing and editing alike.

// BudgetState is where a key stands against its budget this month.
type BudgetState string

const (
	BudgetOpen       BudgetState = "open"       // the key's own limits apply
	BudgetEconomical BudgetState = "economical" // economy tier, text only
	BudgetSpent      BudgetState = "spent"      // the key pays nothing more this month
)

// Budget is a key's two monthly amounts, in whole euros; nil is not set.
type Budget struct {
	EconomyEUR *int32 // from here on the key is economical
	StopEUR    *int32 // from here on the key is spent; above EconomyEUR
}

// State is where the budget stands after spentEUR this month.
func (b Budget) State(spentEUR float64) BudgetState {
	reached := func(amount *int32) bool { return amount != nil && spentEUR >= float64(*amount) }
	switch {
	case reached(b.StopEUR):
		return BudgetSpent
	case reached(b.EconomyEUR):
		return BudgetEconomical
	}
	return BudgetOpen
}

// maxBudgetEUR caps an amount: a million euros.
const maxBudgetEUR = 1_000_000

// check refuses a budget an owner may not set: each amount is above nothing
// and at most maxBudgetEUR, and the stop lies above the economy amount.
func (b Budget) check() error {
	for _, amount := range []*int32{b.EconomyEUR, b.StopEUR} {
		if amount != nil && (*amount <= 0 || *amount > maxBudgetEUR) {
			return refuse("a budget's amount is more than 0 and at most %d euros", maxBudgetEUR)
		}
	}
	if b.EconomyEUR != nil && b.StopEUR != nil && *b.StopEUR <= *b.EconomyEUR {
		return refuse("a budget's stop lies above its economy amount")
	}
	return nil
}

// berlin is the budget's time zone.
var berlin = mustLoadLocation("Europe/Berlin")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// month is a budget's calendar month in Berlin.
type month struct {
	Name        string    // YYYY-MM
	First, Last time.Time // its first and last day, as dates
	Next        time.Time // the day the next month begins, as a date
}

// budgetMonth is the month in Berlin at the time at.
func budgetMonth(at time.Time) month {
	local := at.In(berlin)
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.UTC)
	next := first.AddDate(0, 1, 0)
	return month{Name: first.Format("2006-01"), First: first, Last: next.AddDate(0, 0, -1), Next: next}
}

// budgetOf is a budget as the database holds it.
func budgetOf(economy, stop sql.NullInt32) Budget {
	var b Budget
	if economy.Valid {
		b.EconomyEUR = &economy.Int32
	}
	if stop.Valid {
		b.StopEUR = &stop.Int32
	}
	return b
}

// set says whether the budget has an amount.
func (b Budget) set() bool { return b.EconomyEUR != nil || b.StopEUR != nil }

// keySpentEUR is what key spent in month, in euros at the month's rate. It
// reads past every gate: it is for the core's own decisions, never handed
// to a caller (the key's card reads it through the usage query).
func keySpentEUR(ctx context.Context, key uuid.UUID, m month) (float64, error) {
	usd, err := store.Queries().V2KeySpentUSD(ctx, db.V2KeySpentUSDParams{ApiKeyID: key, FromDay: m.First, ToDay: m.Last})
	if err != nil {
		return 0, err
	}
	return published.EuroRate(m.Name).Euro(usd), nil
}

// budgetStateOf is where key stands against its budget b now. A key without
// a budget is open without reading anything. A sum that cannot be read
// leaves the key open: a game goes on rather than stop for it. Telling the
// owner is NoteBudgets', when a game is played.
func budgetStateOf(ctx context.Context, key uuid.UUID, b Budget) BudgetState {
	if !b.set() {
		return BudgetOpen
	}
	spent, err := keySpentEUR(ctx, key, budgetMonth(time.Now()))
	if err != nil {
		log.Warn("a key's spending is unreadable, so its budget does not apply", "key_id", key, "error", err)
		return BudgetOpen
	}
	return b.State(spent)
}

// NoteBudgets tells the owners of the payers' keys that a key reached its
// budget, by mail once a month each (budget_notice.go). The platform calls
// it where a game is played, starting, resuming or before a turn, so a list
// of games tells nobody anything.
func NoteBudgets(ctx context.Context, payers []Payer) {
	m := budgetMonth(time.Now())
	noted := map[uuid.UUID]bool{}
	for _, p := range payers {
		reached := p.Budget == BudgetEconomical || p.Budget == BudgetSpent
		if !reached || noted[p.KeyID] {
			continue
		}
		noted[p.KeyID] = true
		mailBudgetState(ctx, p.KeyID, p.Budget, m)
	}
}

// KeyBudget is a key's budget as its owner sees it on the key's card: the
// amounts, what it spent this month and the state that follows, the day the
// month starts afresh, and what a turn has cost on average lately.
type KeyBudget struct {
	Budget
	State       BudgetState
	SpentEUR    float64   // this month, estimated
	Renews      time.Time // the first day of the next month, as a date
	TurnCostEUR *float64  // a turn's average cost over the last turnCostDays; nil: no turn
}

// turnCostDays is how far back a key's average turn cost looks.
const turnCostDays = 30

// keyBudgets are the budgets of the caller's own keys, by key. What a key
// spent is read through the usage query, so the card shows only what the
// caller may see of their keys' usage.
func keyBudgets(ctx context.Context, keys []OwnKey) (map[uuid.UUID]KeyBudget, error) {
	out := make(map[uuid.UUID]KeyBudget, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	now := time.Now()
	m := budgetMonth(now)
	spent, err := Usage(ctx, UsageQuery{From: &m.First, To: &m.Last, GroupBy: []UsageGroup{UsageByKey}})
	if err != nil {
		return nil, err
	}
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -turnCostDays)
	played, err := Usage(ctx, UsageQuery{From: &since, Purpose: UsagePlay, GroupBy: []UsageGroup{UsageByKey}})
	if err != nil {
		return nil, err
	}
	byKey := func(sums []UsageSum) map[uuid.UUID]UsageSum {
		out := map[uuid.UUID]UsageSum{}
		for _, s := range sums {
			if s.Key != nil {
				out[*s.Key] = s
			}
		}
		return out
	}
	spentBy, playedBy := byKey(spent), byKey(played)
	for _, k := range keys {
		id, b := k.Self.Key.ID, k.Self.Key.budget
		kb := KeyBudget{Budget: b, SpentEUR: spentBy[id].CostEUR, Renews: m.Next}
		kb.State = b.State(kb.SpentEUR)
		if p := playedBy[id]; p.Turns > 0 {
			avg := p.CostEUR / float64(p.Turns)
			kb.TurnCostEUR = &avg
		}
		out[id] = kb
	}
	return out, nil
}

// SetKeyBudget gives the key behind share id its budget, for its owner
// ({Manage, ApiKey, Own}): two amounts in whole euros, each optional, the
// stop above the economy amount. A changed budget applies from the next
// turn, and starts its owner's notifications afresh. It answers the key's
// budget as it now stands.
func SetKeyBudget(ctx context.Context, id uuid.UUID, b Budget) (*KeyBudget, error) {
	share, err := ownKey(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := b.check(); err != nil {
		return nil, err
	}
	if err := store.Queries().V2SetKeyBudget(ctx, db.V2SetKeyBudgetParams{
		ID: share.Key.ID, EconomyEur: nullInt32(b.EconomyEUR), StopEur: nullInt32(b.StopEUR),
		ModifiedBy: account(ctx).UUID,
	}); err != nil {
		return nil, err
	}
	share.Key.budget = b
	budgets, err := keyBudgets(ctx, []OwnKey{{Self: share}})
	if err != nil {
		return nil, err
	}
	kb := budgets[share.Key.ID]
	return &kb, nil
}

func nullInt32(v *int32) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *v, Valid: true}
}
