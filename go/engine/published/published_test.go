package published

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// publisher is a source's publisher for a test: it answers every request
// with what body returns, and keeps the last request's query.
type publisher struct {
	*httptest.Server
	body  func() string
	down  bool
	query string
}

func newPublisher(t *testing.T, body func() string) *publisher {
	p := &publisher{body: body}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.query = r.URL.RawQuery
		if p.down {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(p.body()))
	}))
	t.Cleanup(p.Close)
	return p
}

// ecbCSV is the bank's answer with a rate a day, in the order given.
func ecbCSV(days ...string) string {
	var b strings.Builder
	b.WriteString("KEY,FREQ,TIME_PERIOD,OBS_VALUE,OBS_STATUS\n")
	for _, d := range days {
		day, rate, _ := strings.Cut(d, "=")
		b.WriteString("EXR.D.USD.EUR.SP00.A,D," + day + "," + rate + ",A\n")
	}
	return b.String()
}

const ratesRelease = `{"months":[
	{"month":"2026-12","day":"2026-12-01","usdPerEur":1.09},
	{"month":"2027-01","day":"2027-01-04","usdPerEur":1.10}]}`

func TestRateOfAMonthComesFromTheReleasesHistory(t *testing.T) {
	rates := newRates("http://unused.invalid", []byte(ratesRelease)).Current()

	if got := rates.For("2026-12"); got.USDPerEUR != 1.09 || got.Day != "2026-12-01" {
		t.Errorf("2026-12 = %+v, want 1.09 of 2026-12-01", got)
	}
	// A month the history does not know yet takes the last known.
	if got := rates.For("2027-03"); got.Month != "2027-01" || got.USDPerEUR != 1.10 {
		t.Errorf("2027-03 = %+v, want 2027-01's 1.10", got)
	}
	if got := rates.For("2026-12").Euro(109); got < 99.99 || got > 100.01 {
		t.Errorf("109 US dollars at 1.09 = %v euros, want 100", got)
	}
}

func TestRateOfAMonthIsTheBanksFirstOfTheMonth(t *testing.T) {
	bank := newPublisher(t, func() string {
		return ecbCSV("2027-02-03=1.13", "2027-02-01=1.12", "2027-02-02=1.14", "2027-03-01=1.20")
	})
	source := newRates(bank.URL, []byte(ratesRelease))

	if err := source.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := source.Current().For("2027-02"); got.Day != "2027-02-01" || got.USDPerEUR != 1.12 {
		t.Errorf("2027-02 = %+v, want 1.12 of 2027-02-01", got)
	}
}

func TestRunningSiteFetchesTheMonthsAfterItsHistory(t *testing.T) {
	bank := newPublisher(t, func() string { return ecbCSV("2027-01-04=1.10", "2027-02-01=1.12") })
	source := newRates(bank.URL, []byte(ratesRelease))

	if err := source.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bank.query, "startPeriod=2027-01-01") {
		t.Errorf("asked the bank %q, want from the history's last month on", bank.query)
	}
	if got := source.Current().For("2027-02"); got.USDPerEUR != 1.12 {
		t.Errorf("2027-02 = %+v, want the fetched 1.12", got)
	}

	// The bank does not answer: the last known state stays.
	bank.down = true
	if err := source.Refresh(context.Background()); !errors.Is(err, ErrUnreachable) {
		t.Errorf("Refresh = %v, want ErrUnreachable", err)
	}
	if got := source.Current().For("2027-02"); got.USDPerEUR != 1.12 {
		t.Errorf("2027-02 after a failed fetch = %+v, want 1.12 still", got)
	}
}

func TestRateFarOffTheReleasesIsDropped(t *testing.T) {
	bank := newPublisher(t, func() string { return ecbCSV("2027-02-01=11.5", "2027-03-01=1.15") })
	source := newRates(bank.URL, []byte(ratesRelease))

	if err := source.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := source.Current().For("2027-02"); got.Month != "2027-01" {
		t.Errorf("2027-02 = %+v, want the last known month, its rate being tenfold off", got)
	}
	if got := source.Current().For("2027-03"); got.USDPerEUR != 1.15 {
		t.Errorf("2027-03 = %+v, want 1.15", got)
	}
}

// priceList is models.dev's answer: every listed model at the base price
// given, with a tier for a long context that no one reads.
func priceList(input, cached, output float64, without ...string) string {
	type cost struct {
		Input     float64 `json:"input"`
		Output    float64 `json:"output"`
		CacheRead float64 `json:"cache_read,omitempty"`
		Over      any     `json:"context_over_200k,omitempty"`
	}
	type model struct {
		Cost cost `json:"cost"`
	}
	list := map[string]map[string]map[string]model{}
	for platform, table := range listedTables {
		list[platform] = map[string]map[string]model{"models": {}}
		for _, facts := range table {
			id := facts.PriceListID
			if id == "" || (len(without) > 0 && without[0] == id) {
				continue
			}
			list[platform]["models"][id] = model{Cost: cost{Input: input, Output: output, CacheRead: cached, Over: cost{Input: 99, Output: 99}}}
		}
	}
	raw, _ := json.Marshal(list)
	return string(raw)
}

const pricesRelease = `{"models":{"openai":{"gpt-6.2-sol":{"price":{"inputPerMTok":2,"cachedInputPerMTok":0.1,"outputPerMTok":10},"read":"2026-12-12"}},
	"mistral":{"mistral-large-4-0":{"price":{"inputPerMTok":0.7,"cachedInputPerMTok":0.07,"outputPerMTok":2.1},"read":"2026-12-12"}}}}`

func TestModelPriceIsTheFetchedOneAndTheReleasesBefore(t *testing.T) {
	list := newPublisher(t, func() string { return priceList(3, 0.3, 12) })
	source := newPrices(list.URL, []byte(pricesRelease))

	before, _ := source.Current().Of("openai", "gpt-6.2-sol")
	if before.Price.InputPerMTok != 2 || before.Read != "2026-12-12" {
		t.Errorf("before a fetch = %+v, want the release's 2 read 2026-12-12", before)
	}

	if err := source.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := source.Current().Of("openai", "gpt-6.2-sol")
	if got.Price.InputPerMTok != 3 || got.Price.CachedInputPerMTok != 0.3 || got.Price.OutputPerMTok != 12 {
		t.Errorf("fetched = %+v, want the base price 3, 0.3, 12", got.Price)
	}
	if got.Read != source.today() {
		t.Errorf("read %s, want the day of the fetch", got.Read)
	}
	// The engine prices by the model table with the prices on it.
	if facts := source.Current().On("openai", listedTables["openai"])["gpt-6.2-sol"]; facts.Price != got.Price || facts.Source != PricesURL || facts.Read != got.Read {
		t.Errorf("the model table's gpt-6.2-sol = %+v, want the fetched price", facts)
	}
	// The model table's id differs from the price list's.
	if got, ok := source.Current().Of("mistral", "mistral-large-4-0"); !ok || got.Price.InputPerMTok != 3 {
		t.Errorf("mistral-large-4-0 = %+v, %v, want the price of mistral-large-4", got, ok)
	}
}

func TestModelPriceFarOffTheReleasesIsDropped(t *testing.T) {
	list := newPublisher(t, func() string { return priceList(2, 0.1, 101) })
	source := newPrices(list.URL, []byte(pricesRelease))

	if err := source.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := source.Current().Of("openai", "gpt-6.2-sol")
	if got.Price.OutputPerMTok != 10 || got.Read != "2026-12-12" {
		t.Errorf("gpt-6.2-sol = %+v, want the release's price and date", got)
	}
}

func TestCommandWritesTheFilesWithTheSitesFetch(t *testing.T) {
	bank := newPublisher(t, func() string { return ecbCSV("2026-12-01=1.09", "2026-12-02=1.08", "2027-01-04=1.10") })
	rates, err := newRates(bank.URL, []byte(`{}`)).Fresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bank.query, "startPeriod="+ratesStart+"-01") {
		t.Errorf("asked the bank %q, want from the history's start", bank.query)
	}
	if got := newRates(bank.URL, rates).Current().Months; len(got) != 2 || got[0].USDPerEUR != 1.09 || got[1].Month != "2027-01" {
		t.Errorf("the written file holds %+v, want 2026-12 at 1.09 and 2027-01", got)
	}

	list := newPublisher(t, func() string { return priceList(3, 0.3, 12) })
	prices, err := newPrices(list.URL, []byte(`{}`)).Fresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := newPrices(list.URL, prices).Current().Of("openai", "gpt-6.2-sol"); !ok || got.Price.OutputPerMTok != 12 {
		t.Errorf("the written file holds %+v, %v for gpt-6.2-sol, want 12 out", got, ok)
	}
}

func TestCheckFailsOnADifferentPriceOnly(t *testing.T) {
	ctx := context.Background()
	list := newPublisher(t, func() string { return priceList(3, 0.3, 12) })
	same, _ := newPrices(list.URL, []byte(`{}`)).Fresh(ctx)

	if diff, err := newPrices(list.URL, same).Check(ctx); err != nil || len(diff) != 0 {
		t.Errorf("a file that holds the source's prices: %v, %v, want no difference", diff, err)
	}
	list.body = func() string { return priceList(3, 0.3, 13) }
	if diff, err := newPrices(list.URL, same).Check(ctx); err != nil || len(diff) == 0 {
		t.Errorf("a file with another price: %v, %v, want a difference", diff, err)
	}
	// A listed model the price list lost fails the check too; a running site
	// keeps its price and takes the others'.
	list.body = func() string { return priceList(4, 0.4, 14, "gpt-6.2-sol") }
	if diff, err := newPrices(list.URL, same).Check(ctx); err != nil || len(diff) == 0 {
		t.Errorf("a price list without a listed model: %v, %v, want a difference", diff, err)
	}
	site := newPrices(list.URL, same)
	if err := site.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	if lost, _ := site.Current().Of("openai", "gpt-6.2-sol"); lost.Price.InputPerMTok != 3 {
		t.Errorf("the model the price list lost = %+v, want the release's 3", lost.Price)
	}
	if other, _ := site.Current().Of("openai", "gpt-6-luna"); other.Price.InputPerMTok != 4 {
		t.Errorf("another model = %+v, want the fetched 4", other.Price)
	}
	list.down = true
	if _, err := newPrices(list.URL, same).Check(ctx); !errors.Is(err, ErrUnreachable) {
		t.Errorf("a price list that does not answer: %v, want ErrUnreachable", err)
	}

	// The bank publishes a month the file lacks: no difference.
	bank := newPublisher(t, func() string { return ecbCSV("2026-12-01=1.09", "2027-01-04=1.10", "2027-02-01=1.12") })
	if diff, err := newRates(bank.URL, []byte(ratesRelease)).Check(ctx); err != nil || len(diff) != 0 {
		t.Errorf("a file lacking the newest month: %v, %v, want no difference", diff, err)
	}
	bank.down = true
	if _, err := newRates(bank.URL, []byte(ratesRelease)).Check(ctx); !errors.Is(err, ErrUnreachable) {
		t.Errorf("a bank that does not answer: %v, want ErrUnreachable", err)
	}
}

// The release's files hold a rate, and a price for every model a model table
// lists in the price list.
func TestReleaseHoldsEveryListedModel(t *testing.T) {
	if len(ExchangeRates.Current().Months) == 0 {
		t.Error("the release's rates.json holds no month")
	}
	for platform, table := range listedTables {
		for model, facts := range table {
			if facts.PriceListID == "" {
				continue
			}
			if _, ok := ModelPrices.Current().Of(platform, model); !ok {
				t.Errorf("the release's prices.json lacks %s/%s; run cmd/published", platform, model)
			}
		}
	}
}
