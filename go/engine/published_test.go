package engine

import (
	"testing"

	"engine/internal/ports"
	"engine/published"
)

// A model the price list holds is priced from it: without a fetch, with the
// price in the release's file.
func TestListedModelIsPricedFromThePriceList(t *testing.T) {
	want, ok := published.ModelPrices.Current().Of("openai", "gpt-6.2-sol")
	if !ok {
		t.Fatal("the price list lacks gpt-6.2-sol")
	}
	facts := platformInfo(t, DefaultPlatforms(), PlatformOpenAI).Models["gpt-6.2-sol"]
	if facts.Price != want.Price || facts.Read != want.Read || facts.Source != published.PricesURL {
		t.Errorf("facts = %+v, want the price list's %+v from %s", facts, want, published.PricesURL)
	}

	ledger := newUsageLedger()
	ledger.price(PlatformOpenAI)
	ledger.record(ports.Usage{Node: "n", Model: "gpt-6.2-sol", InputTokens: 1_000_000})
	if report := ledger.report(); !report.Complete || report.TotalCost != want.Price.InputPerMTok {
		t.Errorf("report = complete %v, cost %v; want %v", report.Complete, report.TotalCost, want.Price.InputPerMTok)
	}

	// A model the price list lacks keeps the price of its model table.
	if byHand := platformInfo(t, DefaultPlatforms(), PlatformOpenAI).Models["gpt-live-1.1"]; byHand.Price.AudioPerMinute == 0 || byHand.PriceListID != "" {
		t.Errorf("gpt-live-1.1 = %+v, want its price by hand", byHand)
	}
}

// An admin's entry for a listed model sets its window and leaves its price
// the price list's.
func TestOverrideLeavesAListedModelsPrice(t *testing.T) {
	t.Cleanup(func() { _ = SetOverrides(Overrides{}) })
	listed := platformInfo(t, DefaultPlatforms(), PlatformOpenAI).Models["gpt-6.2-sol"]
	err := SetOverrides(Overrides{Facts: map[Platform]map[string]ModelFactsOverride{
		PlatformOpenAI: {"gpt-6.2-sol": {Price: Price{InputPerMTok: 99}, Window: 500_000, Since: "2026-12-12"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	facts := platformInfo(t, Platforms(), PlatformOpenAI).Models["gpt-6.2-sol"]
	if facts.Price != listed.Price || facts.Source != published.PricesURL || facts.Read != listed.Read {
		t.Errorf("price = %+v from %s, want the price list's", facts.Price, facts.Source)
	}
	if facts.Window != 500_000 || facts.WindowSource != OverrideSource {
		t.Errorf("window = %d from %s, want the admin's", facts.Window, facts.WindowSource)
	}
}

// The price of a listed model is not the admin's to set; any other is.
func TestCheckModelEntryRefusesAListedModelsPrice(t *testing.T) {
	listed := platformInfo(t, DefaultPlatforms(), PlatformOpenAI).Models["gpt-6.2-sol"]

	if err := CheckModelEntry(PlatformOpenAI, "gpt-6.2-sol", &ModelFactsOverride{Price: Price{InputPerMTok: 99}}); err == nil {
		t.Error("another price for a listed model was taken")
	}
	if err := CheckModelEntry(PlatformOpenAI, "gpt-6.2-sol", &ModelFactsOverride{Price: listed.Price, Window: 500_000}); err != nil {
		t.Errorf("a listed model's entry with its own price: %v", err)
	}
	if err := CheckModelEntry(PlatformOpenAI, "gpt-6.2-sol", nil); err != nil {
		t.Errorf("resetting a listed model's entry: %v", err)
	}
	if err := CheckModelEntry(PlatformOpenAI, "gpt-live-1.1", &ModelFactsOverride{Price: Price{AudioPerMinute: 0.07}}); err != nil {
		t.Errorf("a price for a model the price list lacks: %v", err)
	}
	if err := CheckModelEntry(PlatformOpenAI, "gpt-new", &ModelFactsOverride{Price: Price{InputPerMTok: 1}}); err != nil {
		t.Errorf("a price for a model the admin adds: %v", err)
	}
}
