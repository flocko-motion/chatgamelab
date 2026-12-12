package engine

import (
	"testing"

	"engine/internal/ports"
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
