package published

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ratesURL is the European Central Bank's reference rate of the US dollar to
// the euro, one a bank working day.
const ratesURL = "https://data-api.ecb.europa.eu/service/data/EXR/D.USD.EUR.SP00.A"

// ratesStart is the first month the history holds.
const ratesStart = "2026-12"

// Rate is a month's exchange rate: the first reference rate the European
// Central Bank publishes in the month.
type Rate struct {
	// Month is the month as YYYY-MM, Day the day the rate is of, as YYYY-MM-DD.
	Month string `json:"month"`
	Day   string `json:"day"`
	// USDPerEUR is what a euro costs in US dollars.
	USDPerEUR float64 `json:"usdPerEur"`
}

// Euro is an amount of US dollars in euros at the rate.
func (r Rate) Euro(usd float64) float64 {
	if r.USDPerEUR == 0 {
		return 0
	}
	return usd / r.USDPerEUR
}

// Rates is the history of the months' rates, oldest first.
type Rates struct {
	Source string `json:"source"`
	Months []Rate `json:"months"`
}

// For is the rate of a month, as YYYY-MM. A month the history does not hold
// takes the last month before it, a month before the history its first.
func (r Rates) For(month string) Rate {
	var found Rate
	for i, m := range r.Months {
		if m.Month > month && i > 0 {
			break
		}
		found = m
	}
	return found
}

// ExchangeRates is the euro's exchange rate to the US dollar, a rate a month.
var ExchangeRates = newRates(ratesURL, releaseFile("rates.json"))

// EuroRate is the rate that turns a month's US dollars into euros; the month
// as YYYY-MM. A month not known yet, as in its first days, takes the last
// known month's.
func EuroRate(month string) Rate { return ExchangeRates.Current().For(month) }

func newRates(url string, release []byte) *Source[Rates] {
	return newSource(&Source[Rates]{
		name: "exchange rate", file: "rates.json", url: url,
		fetch:       fetchRates,
		vet:         vetRates,
		differences: rateDifferences,
	}, release)
}

// fetchRates reads the months from have's last on, or from the history's
// start, and joins them to have: each month at the rate of its earliest day.
func fetchRates(ctx context.Context, url string, have Rates, _ string) (Rates, error) {
	start := ratesStart
	if n := len(have.Months); n > 0 {
		start = have.Months[n-1].Month
	}
	raw, err := get(ctx, url+"?format=csvdata&startPeriod="+start+"-01")
	if err != nil {
		return Rates{}, err
	}
	rows, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		return Rates{}, fmt.Errorf("no CSV: %v", err)
	}
	if len(rows) == 0 {
		return Rates{}, fmt.Errorf("an empty CSV")
	}
	dayCol, valueCol := slices.Index(rows[0], "TIME_PERIOD"), slices.Index(rows[0], "OBS_VALUE")
	if dayCol < 0 || valueCol < 0 {
		return Rates{}, fmt.Errorf("the CSV lacks TIME_PERIOD or OBS_VALUE")
	}
	first := map[string]Rate{}
	for _, m := range have.Months {
		first[m.Month] = m
	}
	for _, row := range rows[1:] {
		day, err := time.Parse(dayLayout, row[dayCol])
		if err != nil {
			return Rates{}, fmt.Errorf("%q is no day", row[dayCol])
		}
		value, err := strconv.ParseFloat(row[valueCol], 64)
		if err != nil || value <= 0 {
			continue // a day without a rate
		}
		month := day.Format(monthLayout)
		if seen, ok := first[month]; ok && seen.Day <= row[dayCol] {
			continue
		}
		first[month] = Rate{Month: month, Day: row[dayCol], USDPerEUR: value}
	}
	if len(first) == 0 {
		return Rates{}, fmt.Errorf("no rate since %s", start)
	}
	out := Rates{Source: ratesURL}
	for _, m := range first {
		out.Months = append(out.Months, m)
	}
	slices.SortFunc(out.Months, func(a, b Rate) int { return strings.Compare(a.Month, b.Month) })
	return out, nil
}

// vetRates is the release's months and the fetched ones after them that are
// within tenfold of the release's last.
func vetRates(release, fetched Rates) (Rates, []string) {
	if len(release.Months) == 0 {
		return fetched, nil
	}
	last := release.Months[len(release.Months)-1]
	out := Rates{Source: release.Source, Months: slices.Clone(release.Months)}
	var dropped []string
	for _, m := range fetched.Months {
		switch {
		case m.Month <= last.Month:
		case plausible(last.USDPerEUR, m.USDPerEUR):
			out.Months = append(out.Months, m)
		default:
			dropped = append(dropped, fmt.Sprintf("%s: %v US dollars a euro", m.Month, m.USDPerEUR))
		}
	}
	return out, dropped
}

// rateDifferences names the release's months whose rate the publisher gives
// differently. A month the release lacks is none: a site fetches it itself.
func rateDifferences(release, fetched Rates) []string {
	var out []string
	for _, m := range release.Months {
		if got := fetched.For(m.Month); got.Month == m.Month && got != m {
			out = append(out, fmt.Sprintf("%s: the file says %v on %s, the source %v on %s", m.Month, m.USDPerEUR, m.Day, got.USDPerEUR, got.Day))
		}
	}
	return out
}
