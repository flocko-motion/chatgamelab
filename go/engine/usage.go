package engine

import (
	"sort"
	"sync"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/ports"
	"engine/published"
)

// euroRate is a month's exchange rate, the month as YYYY-MM.
var euroRate = published.EuroRate

// UsageRecord is what one block spent on one model, cumulatively. Units differ
// because providers bill differently: text per token, a speaking model's audio
// per token at its own rate, live audio per minute, and pictures per picture.
type UsageRecord struct {
	Node              string `json:"node,omitempty"`
	Model             string `json:"model"`
	InputTokens       int64  `json:"inputTokens,omitempty"`
	CachedInputTokens int64  `json:"cachedInputTokens,omitempty"`
	OutputTokens      int64  `json:"outputTokens,omitempty"`
	// The audio tokens are a speaking model's audio, in and out.
	AudioInputTokens       int64   `json:"audioInputTokens,omitempty"`
	CachedAudioInputTokens int64   `json:"cachedAudioInputTokens,omitempty"`
	AudioOutputTokens      int64   `json:"audioOutputTokens,omitempty"`
	AudioSeconds           float64 `json:"audioSeconds,omitempty"`
	Images                 int64   `json:"images,omitempty"`
	// Cost is an estimate from the platform's model table, whose prices are
	// read from a price list or kept by hand, because providers do not
	// publish prices through their APIs. Zero when the model is unpriced,
	// which Priced distinguishes from genuinely free.
	Cost   float64 `json:"cost"`
	Priced bool    `json:"priced"`
	// CostEUR is Cost in euros, at the exchange rate of the month the session
	// started in.
	CostEUR float64 `json:"costEur"`
	// Class is the model's class from the model table, unknown for a model
	// the table lacks. PriceRead is the date the price was read, as
	// YYYY-MM-DD; empty when the model is unpriced.
	Class     ModelClass `json:"class,omitempty"`
	PriceRead string     `json:"priceRead,omitempty"`
}

// UsageReport is the whole session's spending, both ways round: per block for a
// graph view's labels, and per model because that is what prices attach to.
type UsageReport struct {
	ByNode  []UsageRecord `json:"byNode"`
	ByModel []UsageRecord `json:"byModel"`
	// ByClass is the cost per model class, for the classes the session's
	// models are of, in the classes' order: text, image, text-and-audio, live,
	// unknown.
	ByClass   []ClassCost `json:"byClass"`
	TotalCost float64     `json:"totalCost"`
	// TotalCostEUR is TotalCost in euros, at the rate the records take.
	TotalCostEUR float64 `json:"totalCostEur"`
	// PriceRead is the oldest date a price of the session's models was read,
	// as YYYY-MM-DD: the date the estimate stands on. Empty while no model is
	// priced.
	PriceRead string `json:"priceRead,omitempty"`
	// Complete is false when any model in the session has no price, so a reader
	// knows the total is a floor rather than a figure.
	Complete bool `json:"complete"`
}

// ClassCost is what a session's models of one class cost, in euros. Priced
// says a model of the class has a price; without one the class has no cost
// to name.
type ClassCost struct {
	Class   ModelClass `json:"class"`
	CostEUR float64    `json:"costEur"`
	Priced  bool       `json:"priced"`
}

// classOrder is the order a report names the classes in.
var classOrder = []ModelClass{ModelClassText, ModelClassImage, ModelClassTextAndAudio, ModelClassLive, ModelClassUnknown}

// usageLedger keeps the latest total per block and model. Blocks report
// cumulative totals, so a report is a replacement rather than an addition and a
// dropped event costs accuracy for an instant rather than permanently. A
// block counts from the moment it starts: what a stored session had spent
// before it was resumed is carried beside the blocks' totals, and a report is
// both together.
//
// Dollars turn into euros at the exchange rate of the month the ledger's
// session started in, the month in UTC: the month the platform's usage query
// converts the session at, so both say the same amount.
type usageLedger struct {
	mu      sync.Mutex
	latest  map[usageKey]ports.Usage
	carried map[usageKey]ports.Usage
	prices  adapters.ModelTable
	month   string
}

type usageKey struct{ node, model string }

// newUsageLedger prices from the mock's table until the session settles on a platform.
func newUsageLedger() *usageLedger {
	ledger := &usageLedger{latest: map[usageKey]ports.Usage{}, carried: map[usageKey]ports.Usage{}, prices: mock.Models}
	ledger.startedIn(time.Now())
	return ledger
}

// startedIn sets the month whose exchange rate the ledger converts at, for a
// session that started earlier than its ledger.
func (l *usageLedger) startedIn(start time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.month = start.UTC().Format("2006-01")
}

// price switches to the settled platform's model table.
func (l *usageLedger) price(platform Platform) {
	lookup := mock.Models
	if entry, known := catalogueEntry(platform); known {
		lookup = entry.Facts
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prices = lookup
}

// window is a model's context window from the settled platform's model
// table, zero when the table does not know it.
func (l *usageLedger) window(model string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.prices.Window(model)
}

// restore takes back what a stored session had spent.
func (l *usageLedger) restore(records []UsageRecord) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, r := range records {
		l.carried[usageKey{node: r.Node, model: r.Model}] = ports.Usage{
			Node:                   r.Node,
			Model:                  r.Model,
			InputTokens:            r.InputTokens,
			CachedInputTokens:      r.CachedInputTokens,
			OutputTokens:           r.OutputTokens,
			AudioInputTokens:       r.AudioInputTokens,
			CachedAudioInputTokens: r.CachedAudioInputTokens,
			AudioOutputTokens:      r.AudioOutputTokens,
			AudioSeconds:           r.AudioSeconds,
			Images:                 r.Images,
		}
	}
}

func (l *usageLedger) record(u ports.Usage) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.latest[usageKey{node: u.Node, model: u.Model}] = u
}

// spent is each block's total per model: what the session carried in and
// what its blocks have reported since. The caller holds the lock.
func (l *usageLedger) spent() map[usageKey]ports.Usage {
	spent := make(map[usageKey]ports.Usage, len(l.latest)+len(l.carried))
	for key, used := range l.carried {
		spent[key] = used
	}
	for key, used := range l.latest {
		total := spent[key]
		total.Node, total.Model = used.Node, used.Model
		total.InputTokens += used.InputTokens
		total.CachedInputTokens += used.CachedInputTokens
		total.OutputTokens += used.OutputTokens
		total.AudioInputTokens += used.AudioInputTokens
		total.CachedAudioInputTokens += used.CachedAudioInputTokens
		total.AudioOutputTokens += used.AudioOutputTokens
		total.AudioSeconds += used.AudioSeconds
		total.Images += used.Images
		spent[key] = total
	}
	return spent
}

func (l *usageLedger) report() UsageReport {
	l.mu.Lock()
	defer l.mu.Unlock()

	report := UsageReport{Complete: true}
	byModel := map[string]*UsageRecord{}
	rate := euroRate(l.month)

	for key, used := range l.spent() {
		record := l.priced(key.node, key.model, used)
		record.CostEUR = rate.Euro(record.Cost)
		report.ByNode = append(report.ByNode, record)

		total, seen := byModel[key.model]
		if !seen {
			total = &UsageRecord{Model: key.model}
			byModel[key.model] = total
		}
		total.InputTokens += record.InputTokens
		total.CachedInputTokens += record.CachedInputTokens
		total.OutputTokens += record.OutputTokens
		total.AudioInputTokens += record.AudioInputTokens
		total.CachedAudioInputTokens += record.CachedAudioInputTokens
		total.AudioOutputTokens += record.AudioOutputTokens
		total.AudioSeconds += record.AudioSeconds
		total.Images += record.Images
		total.Cost += record.Cost
		total.Priced = record.Priced
		total.Class, total.PriceRead = record.Class, record.PriceRead

		report.TotalCost += record.Cost
		if !record.Priced {
			report.Complete = false
		}
	}

	byClass := map[ModelClass]*ClassCost{}
	for _, total := range byModel {
		total.CostEUR = rate.Euro(total.Cost)
		report.ByModel = append(report.ByModel, *total)
		class, seen := byClass[total.Class]
		if !seen {
			class = &ClassCost{Class: total.Class}
			byClass[total.Class] = class
		}
		class.CostEUR += total.CostEUR
		class.Priced = class.Priced || total.Priced
		if total.PriceRead != "" && (report.PriceRead == "" || total.PriceRead < report.PriceRead) {
			report.PriceRead = total.PriceRead
		}
	}
	for _, class := range classOrder {
		if cost, spent := byClass[class]; spent {
			report.ByClass = append(report.ByClass, *cost)
		}
	}
	report.TotalCostEUR = rate.Euro(report.TotalCost)

	sort.Slice(report.ByNode, func(i, j int) bool { return report.ByNode[i].Node < report.ByNode[j].Node })
	sort.Slice(report.ByModel, func(i, j int) bool { return report.ByModel[i].Model < report.ByModel[j].Model })
	return report
}

func (l *usageLedger) priced(node, model string, used ports.Usage) UsageRecord {
	record := UsageRecord{
		Node:                   node,
		Model:                  model,
		InputTokens:            used.InputTokens,
		CachedInputTokens:      used.CachedInputTokens,
		OutputTokens:           used.OutputTokens,
		AudioInputTokens:       used.AudioInputTokens,
		CachedAudioInputTokens: used.CachedAudioInputTokens,
		AudioOutputTokens:      used.AudioOutputTokens,
		AudioSeconds:           used.AudioSeconds,
		Images:                 used.Images,
	}

	record.Class = l.prices.Class(model)
	price, known := l.prices.Price(model)
	if !known {
		return record
	}
	record.Priced = true
	record.PriceRead = l.prices[model].Read
	record.Cost = price.Cost(adapters.Usage{
		Model:                  model,
		InputTokens:            used.InputTokens,
		CachedInputTokens:      used.CachedInputTokens,
		OutputTokens:           used.OutputTokens,
		AudioInputTokens:       used.AudioInputTokens,
		CachedAudioInputTokens: used.CachedAudioInputTokens,
		AudioOutputTokens:      used.AudioOutputTokens,
		AudioSeconds:           used.AudioSeconds,
		Images:                 used.Images,
	})
	return record
}
