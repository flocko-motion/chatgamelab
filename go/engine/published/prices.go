package published

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"engine/internal/adapters"
	"engine/internal/adapters/mistral"
	"engine/internal/adapters/openai"
)

// PricesURL is models.dev's price list: an open database of models and their
// prices in US dollars per million tokens, by provider and model.
const PricesURL = "https://models.dev/api.json"

// listedTables are the model tables whose models the price list may hold, by
// platform. A platform's id is its provider's id in the price list; a model's
// entry names its id there (ModelFacts.PriceListID).
var listedTables = map[string]adapters.ModelTable{
	"openai":  openai.Models,
	"mistral": mistral.Models,
}

// ModelPrice is a model's price as the price list gives it: text in, cached
// text in and text out.
type ModelPrice struct {
	Price adapters.Price `json:"price"`
	// Read is the day the price was fetched, as YYYY-MM-DD.
	Read string `json:"read"`
}

// Prices are the prices of the model tables' models that the price list
// holds, by platform and the model table's model id.
type Prices struct {
	Source string                           `json:"source"`
	Models map[string]map[string]ModelPrice `json:"models"`
}

// Of is a model's price, and whether the prices hold it.
func (p Prices) Of(platform, model string) (ModelPrice, bool) {
	price, ok := p.Models[platform][model]
	return price, ok
}

// On is a model table with the prices on it: a copy in which every model that
// names its id in the price list has the price, its date and the price list
// as its source.
func (p Prices) On(platform string, table adapters.ModelTable) adapters.ModelTable {
	out := table.Clone()
	for model, facts := range out {
		if facts.PriceListID == "" {
			continue
		}
		if listed, ok := p.Of(platform, model); ok {
			facts.Price, facts.Read, facts.Source = listed.Price, listed.Read, PricesURL
			out[model] = facts
		}
	}
	return out
}

// ModelPrices are the models' prices from models.dev.
var ModelPrices = newPrices(PricesURL, releaseFile("prices.json"))

func newPrices(url string, release []byte) *Source[Prices] {
	return newSource(&Source[Prices]{
		name: "model prices", file: "prices.json", url: url,
		fetch:       fetchPrices,
		vet:         vetPrices,
		differences: priceDifferences,
	}, release)
}

// fetchPrices reads the price of every model a model table lists there: the
// base price, without the tiers for a long context. A listed model the price
// list lacks is left out.
func fetchPrices(ctx context.Context, url string, _ Prices, today string) (Prices, error) {
	raw, err := get(ctx, url)
	if err != nil {
		return Prices{}, err
	}
	var list map[string]struct {
		Models map[string]struct {
			Cost *struct {
				Input     *float64 `json:"input"`
				Output    *float64 `json:"output"`
				CacheRead float64  `json:"cache_read"`
			} `json:"cost"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return Prices{}, fmt.Errorf("no price list: %v", err)
	}
	out := Prices{Source: PricesURL, Models: map[string]map[string]ModelPrice{}}
	for platform, table := range listedTables {
		for model, facts := range table {
			if facts.PriceListID == "" {
				continue
			}
			cost := list[platform].Models[facts.PriceListID].Cost
			if cost == nil || cost.Input == nil || cost.Output == nil {
				continue
			}
			if out.Models[platform] == nil {
				out.Models[platform] = map[string]ModelPrice{}
			}
			out.Models[platform][model] = ModelPrice{
				Price: adapters.Price{InputPerMTok: *cost.Input, CachedInputPerMTok: cost.CacheRead, OutputPerMTok: *cost.Output},
				Read:  today,
			}
		}
	}
	return out, nil
}

// vetPrices is the fetched prices on the release's: a model the fetch lacks,
// or whose price is more than tenfold off the release's, keeps the release's.
func vetPrices(release, fetched Prices) (Prices, []string) {
	out := Prices{Source: fetched.Source, Models: map[string]map[string]ModelPrice{}}
	var dropped []string
	for platform, models := range release.Models {
		out.Models[platform] = maps.Clone(models)
	}
	for platform, models := range fetched.Models {
		if out.Models[platform] == nil {
			out.Models[platform] = map[string]ModelPrice{}
		}
		for model, got := range models {
			was, ok := release.Of(platform, model)
			if !ok {
				out.Models[platform][model] = got
				continue
			}
			if !plausible(was.Price.InputPerMTok, got.Price.InputPerMTok) ||
				!plausible(was.Price.CachedInputPerMTok, got.Price.CachedInputPerMTok) ||
				!plausible(was.Price.OutputPerMTok, got.Price.OutputPerMTok) {
				dropped = append(dropped, fmt.Sprintf("%s/%s: %+v", platform, model, got.Price))
				continue
			}
			out.Models[platform][model] = got
		}
	}
	return out, dropped
}

// priceDifferences names the models whose price in the release's file is not
// the publisher's, the listed models the file lacks, and the file's models
// the publisher or the model tables lack.
func priceDifferences(release, fetched Prices) []string {
	var out []string
	for _, platform := range slices.Sorted(maps.Keys(fetched.Models)) {
		for _, model := range slices.Sorted(maps.Keys(fetched.Models[platform])) {
			got := fetched.Models[platform][model]
			was, ok := release.Of(platform, model)
			switch {
			case !ok:
				out = append(out, fmt.Sprintf("%s/%s: the file lacks it", platform, model))
			case was.Price != got.Price:
				out = append(out, fmt.Sprintf("%s/%s: the file says %+v, the source %+v", platform, model, was.Price, got.Price))
			}
		}
	}
	for _, platform := range slices.Sorted(maps.Keys(release.Models)) {
		for _, model := range slices.Sorted(maps.Keys(release.Models[platform])) {
			if _, ok := fetched.Of(platform, model); !ok {
				out = append(out, fmt.Sprintf("%s/%s: the file holds it, the source or the model table lacks it", platform, model))
			}
		}
	}
	return out
}
