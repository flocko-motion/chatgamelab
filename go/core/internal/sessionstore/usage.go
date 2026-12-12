// package: core/internal/sessionstore / sessions on the platform's tables
// type:    logic
// job:     keeps what a session spent beside its state: the usage rows that stay when the session is deleted
// limits:  prices nothing: the engine reports each model's total, priced and classed
package sessionstore

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"cgl/core/internal/store"
	"cgl/db"
	"cgl/log"

	"engine"

	"github.com/google/uuid"
)

// saveUsage keeps the session's running totals, one row per model, for the
// share that pays now. The engine's state holds them per block; a save that
// fails is logged and the session goes on: the next save holds the totals
// again.
func saveUsage(ctx context.Context, session uuid.UUID, records []engine.UsageRecord) {
	for _, r := range byModel(records) {
		if err := store.Queries().V2SaveSessionUsage(ctx, db.V2SaveSessionUsageParams{
			SessionID: session, Model: r.Model, ModelClass: string(classOf(r)),
			Priced: r.Priced, PriceRead: PriceRead(r.PriceRead),
			InputTokens: r.InputTokens, CachedInputTokens: r.CachedInputTokens, OutputTokens: r.OutputTokens,
			AudioInputTokens: r.AudioInputTokens, CachedAudioInputTokens: r.CachedAudioInputTokens,
			AudioOutputTokens: r.AudioOutputTokens, AudioSeconds: r.AudioSeconds, Images: r.Images,
			CostUsd: r.Cost,
		}); err != nil {
			log.Warn("failed to store a session's usage", "session_id", session, "model", r.Model, "error", err)
		}
	}
}

// byModel sums per-block records into one per model, ordered by model.
func byModel(records []engine.UsageRecord) []engine.UsageRecord {
	totals := map[string]*engine.UsageRecord{}
	for _, r := range records {
		t, seen := totals[r.Model]
		if !seen {
			t = &engine.UsageRecord{Model: r.Model, Priced: true}
			totals[r.Model] = t
		}
		t.InputTokens += r.InputTokens
		t.CachedInputTokens += r.CachedInputTokens
		t.OutputTokens += r.OutputTokens
		t.AudioInputTokens += r.AudioInputTokens
		t.CachedAudioInputTokens += r.CachedAudioInputTokens
		t.AudioOutputTokens += r.AudioOutputTokens
		t.AudioSeconds += r.AudioSeconds
		t.Images += r.Images
		t.Cost += r.Cost
		t.Priced = t.Priced && r.Priced
		t.Class, t.PriceRead = r.Class, r.PriceRead
	}
	out := make([]engine.UsageRecord, 0, len(totals))
	for _, t := range totals {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Model < out[j].Model })
	return out
}

// classOf is a record's model class, unknown where the engine named none.
func classOf(r engine.UsageRecord) engine.ModelClass {
	if r.Class == "" {
		return engine.ModelClassUnknown
	}
	return r.Class
}

// ClassOf is a usage record's model class as a usage row holds it.
func ClassOf(r engine.UsageRecord) string { return string(classOf(r)) }

// PriceRead is the date a price was read (YYYY-MM-DD) as a usage row holds
// it; none for an unpriced model.
func PriceRead(day string) sql.NullTime {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}
