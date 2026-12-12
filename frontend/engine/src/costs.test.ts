import assert from "node:assert/strict";
import { test } from "node:test";
import type { UsageReport } from "./client.js";
import { costView, spent } from "./costs.js";

const report = {
  byNode: [],
  byModel: [
    { model: "gpt-image", class: "image", images: 3, cost: 0.23, costEur: 0.21, priced: true, priceRead: "2026-12-12" },
    { model: "gpt-terra", class: "text", inputTokens: 40000, outputTokens: 1200, cost: 0.1, costEur: 0.09, priced: true, priceRead: "2026-12-14" },
    { model: "gpt-mini", class: "text", inputTokens: 100, cost: 0.001, costEur: 0.0009, priced: true, priceRead: "2026-12-14" },
  ],
  byClass: [
    { class: "text", costEur: 0.0909, priced: true },
    { class: "image", costEur: 0.21, priced: true },
  ],
  totalCost: 0.331,
  totalCostEur: 0.3009,
  priceRead: "2026-12-12",
  complete: true,
} as UsageReport;

// The total is an estimate in euros, written the player's way, with the date
// its prices were read; the classes follow in the report's order, each with
// its models.
test("a session's cost reads as an estimate in the player's language", () => {
  const view = costView(report, "de");
  assert.equal(view.total, "~ 0,30 €");
  assert.match(view.note, /^Estimated from prices as of 12\.12\.2026\./);
  assert.deepEqual(view.groups, [
    {
      label: "Text",
      cost: "0,09 €",
      models: [
        { model: "gpt-terra", amount: "41.200 tokens", cost: "0,09 €" },
        { model: "gpt-mini", amount: "100 tokens", cost: "< 0,01 €" },
      ],
    },
    { label: "Image", cost: "0,21 €", models: [{ model: "gpt-image", amount: "3 images", cost: "0,21 €" }] },
  ]);
  assert.equal(costView(report, "en").total, "~ €0.30");
});

// A model without a price makes the total a floor, and costs nothing known.
test("a total with an unpriced model is a floor", () => {
  const partly = {
    ...report,
    complete: false,
    byModel: [...report.byModel, { model: "new-model", class: "unknown", inputTokens: 5, cost: 0, costEur: 0, priced: false }],
    byClass: [...report.byClass, { class: "unknown", costEur: 0, priced: false }],
  } as UsageReport;
  const view = costView(partly, "de");
  assert.equal(view.total, "≥ 0,30 €");
  assert.deepEqual(view.groups[2], {
    label: "Unknown",
    cost: "—",
    models: [{ model: "new-model", amount: "5 tokens", cost: "—" }],
  });
});

// Before any model is priced there is no date to name.
test("an estimate without a price names no date", () => {
  const nothing: UsageReport = { byNode: [], byModel: [], byClass: [], totalCost: 0, totalCostEur: 0, complete: true };
  const view = costView(nothing, "de");
  assert.equal(view.total, "~ 0,00 €");
  assert.doesNotMatch(view.note, /\d/);
});

// A step's cost is its amount and its euros.
test("a step says what it spent in euros", () => {
  assert.equal(spent(report.byModel[1]!, "de"), "41.200 tokens · 0,09 €");
});
