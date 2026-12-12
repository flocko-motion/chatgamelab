package engine

import (
	"context"
	"slices"
	"testing"
	"time"

	"engine/internal/ports"
	"engine/published"
)

// A resumed session's blocks count from zero again: the report holds what the
// session had spent before, and what they report since, together.
func TestUsageCarriesOverAResume(t *testing.T) {
	before := newUsageLedger()
	before.record(ports.Usage{Node: "story", Model: "mock-story", InputTokens: 100, OutputTokens: 40})
	before.record(ports.Usage{Node: "image", Model: "mock-image", Images: 2})

	resumed := newUsageLedger()
	resumed.restore(before.report().ByNode)
	if got := resumed.report(); got.TotalCost != before.report().TotalCost {
		t.Fatalf("a resumed session reports %v, it had spent %v", got.TotalCost, before.report().TotalCost)
	}

	resumed.record(ports.Usage{Node: "story", Model: "mock-story", InputTokens: 10, OutputTokens: 5})
	resumed.record(ports.Usage{Node: "story", Model: "mock-story", InputTokens: 30, OutputTokens: 9}) // cumulative: replaces
	for _, m := range resumed.report().ByModel {
		switch m.Model {
		case "mock-story":
			if m.InputTokens != 130 || m.OutputTokens != 49 {
				t.Errorf("story: %d in, %d out; want 130 in, 49 out", m.InputTokens, m.OutputTokens)
			}
		case "mock-image":
			if m.Images != 2 {
				t.Errorf("images: %d, want 2", m.Images)
			}
		}
	}
}

// ratesOf swaps the exchange rates for the test: a rate a month.
func ratesOf(t *testing.T, usdPerEUR map[string]float64) {
	t.Helper()
	real := euroRate
	t.Cleanup(func() { euroRate = real })
	euroRate = func(month string) published.Rate {
		return published.Rate{Month: month, Day: month + "-01", USDPerEUR: usdPerEUR[month]}
	}
}

// A session's report says what it cost in euros, per model, per block and in
// all, at the rate of the month the session started in, whenever it is read.
func TestUsageIsReportedInEurosAtTheStartMonthsRate(t *testing.T) {
	ratesOf(t, map[string]float64{"2026-11": 1.25, "2026-12": 2})
	t.Cleanup(func() { _ = SetOverrides(Overrides{}) })
	if err := SetOverrides(Overrides{Facts: map[Platform]map[string]ModelFactsOverride{
		PlatformOpenAI: {"priced-by-hand": {In: []Medium{MediumText}, Out: []Medium{MediumText}, Price: Price{InputPerMTok: 5}, Since: "2026-10-03"}},
	}}); err != nil {
		t.Fatal(err)
	}

	ledger := newUsageLedger()
	ledger.price(PlatformOpenAI)
	ledger.startedIn(time.Date(2026, time.November, 30, 23, 59, 0, 0, time.UTC))
	ledger.record(ports.Usage{Node: "story", Model: "priced-by-hand", InputTokens: 1_000_000})

	report := ledger.report()
	if report.TotalCost != 5 || report.TotalCostEUR != 4 {
		t.Errorf("total = $%v, %v €; want $5 and 4 € at November's 1.25", report.TotalCost, report.TotalCostEUR)
	}
	if got := report.ByModel[0].CostEUR; got != 4 {
		t.Errorf("the model's cost = %v €, want 4", got)
	}
	if got := report.ByNode[0].CostEUR; got != 4 {
		t.Errorf("the block's cost = %v €, want 4", got)
	}
}

// A report sums the euros per model class, in the classes' fixed order, and
// names the oldest date a price of the session's models was read. A model
// without a price is of no date, and its class costs nothing.
func TestUsageIsReportedPerModelClassWithTheOldestPriceDate(t *testing.T) {
	ratesOf(t, map[string]float64{"2026-12": 2})
	t.Cleanup(func() { _ = SetOverrides(Overrides{}) })
	text := []Medium{MediumText}
	if err := SetOverrides(Overrides{Facts: map[Platform]map[string]ModelFactsOverride{
		PlatformOpenAI: {
			"writer":  {In: text, Out: text, Price: Price{InputPerMTok: 4}, Since: "2026-10-03"},
			"thinker": {In: text, Out: text, Price: Price{InputPerMTok: 6}, Since: "2026-11-20"},
			"painter": {In: text, Out: []Medium{MediumImage}, Price: Price{PerImage: 1}, Since: "2026-09-14"},
		},
	}}); err != nil {
		t.Fatal(err)
	}

	ledger := newUsageLedger()
	ledger.price(PlatformOpenAI)
	ledger.startedIn(time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	ledger.record(ports.Usage{Node: "story", Model: "writer", InputTokens: 1_000_000})
	ledger.record(ports.Usage{Node: "plan", Model: "thinker", InputTokens: 1_000_000})
	ledger.record(ports.Usage{Node: "picture", Model: "painter", Images: 3})
	ledger.record(ports.Usage{Node: "aside", Model: "nobody-knows", InputTokens: 10})

	report := ledger.report()
	want := []ClassCost{
		{Class: ModelClassText, CostEUR: 5, Priced: true},
		{Class: ModelClassImage, CostEUR: 1.5, Priced: true},
		{Class: ModelClassUnknown},
	}
	if !slices.Equal(report.ByClass, want) {
		t.Errorf("by class = %+v, want %+v", report.ByClass, want)
	}
	if report.PriceRead != "2026-09-14" {
		t.Errorf("price read = %q, want the oldest, 2026-09-14", report.PriceRead)
	}
	if report.Complete {
		t.Error("a report with an unpriced model is called complete")
	}
}

// A session keeps the moment it started with its spec, so a resumed one
// still converts at its start month's rate.
func TestResumedSessionConvertsAtItsStartMonthsRate(t *testing.T) {
	ratesOf(t, map[string]float64{"2026-11": 1.25})
	store := &MemoryPersist{}
	spent := func(s *Session) UsageReport {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			if report := s.Usage(); report.TotalCost > 0 {
				return report
			}
		}
		t.Fatal("the session spent nothing")
		return UsageReport{}
	}

	first, err := Launch(context.Background(), SessionSpec{
		Subgenre: SubgenreAdventureRounds, ID: "november", Persist: store,
		StartedAt: time.Date(2026, time.November, 30, 22, 0, 0, 0, time.UTC),
	}, []Offer{MockOffer()})
	if err != nil {
		t.Fatal(err)
	}
	if report := spent(first); report.TotalCostEUR != report.TotalCost/1.25 {
		t.Errorf("launched: %v € of $%v, want November's 1.25", report.TotalCostEUR, report.TotalCost)
	}
	first.Close()

	resumed, err := Resume(context.Background(), "november", store, []Offer{MockOffer()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(resumed.Close)
	if report := spent(resumed); report.TotalCostEUR != report.TotalCost/1.25 {
		t.Errorf("resumed: %v € of $%v, want November's 1.25", report.TotalCostEUR, report.TotalCost)
	}
}

// A session launched without a start starts now.
func TestLaunchStampsTheStart(t *testing.T) {
	store := &MemoryPersist{}
	before := time.Now()
	s, err := Launch(context.Background(), SessionSpec{Subgenre: SubgenreAdventureRounds, ID: "now", Persist: store}, []Offer{MockOffer()})
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	stored, err := store.LoadState(context.Background(), "now")
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.Spec.StartedAt; got.Before(before) || got.After(time.Now()) {
		t.Errorf("stored start = %v, want the launch's moment", got)
	}
}
