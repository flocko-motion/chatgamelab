import assert from "node:assert/strict";
import { test } from "node:test";
import type { JournalEntry, Settled, Topology } from "./client.js";
import { debugInfo } from "./debug-info.js";
import { emptyState } from "./state.js";

const context = {
  snapshot: null,
  version: "2.0.0-dev.26",
  browser: "Test/1.0",
  view: "844×339",
  now: new Date("2026-12-26T12:00:00Z"),
};
const entry = (source: string, level: string, kind: string, detail: string): JournalEntry =>
  ({ time: "2026-12-26T11:59:00Z", source, level, kind, detail }) as JournalEntry;

test("the debug info names the version, the game, the choices and the problems", () => {
  const state = emptyState();
  state.topology = { name: "adventure", title: "The Lake", language: "de", nodes: [], edges: [] } as unknown as Topology;
  state.settled = {
    platform: "openai",
    choice: { tier: "medium", toggles: { images: true, "audio-out": true, "audio-in": false } },
  } as unknown as Settled;
  state.journal = [
    entry("outline", "info", "phase", "ready"),
    entry("outline", "error", "call-failed", "bad_reply: status is not in the schema"),
  ];
  const info = debugInfo(state, context);
  assert.match(info, /^Version: 2\.0\.0-dev\.26$/m);
  assert.match(info, /^Game: The Lake$/m);
  assert.match(info, /^AI: openai, tier medium$/m);
  assert.match(info, /^On: images, audio-out$/m);
  assert.match(info, /outline call-failed: bad_reply: status is not in the schema$/m);
  assert.doesNotMatch(info, /phase/);
});

test("a stored snapshot is named beside the problems", () => {
  const state = emptyState();
  state.journal = [entry("outline", "error", "call-failed", "timeout")];
  const info = debugInfo(state, { ...context, snapshot: "0b7c" });
  assert.match(info, /^Debug snapshot: 0b7c$/m);
  assert.match(info, /outline call-failed: timeout$/m);
  assert.doesNotMatch(debugInfo(state, context), /snapshot/i);
});

test("what the player said stays out of the debug info", () => {
  const state = emptyState();
  state.utterances = [{ id: 1, speaker: "player", text: "my secret line", complete: true }];
  state.journal = [
    entry("session", "warning", "error", JSON.stringify({ code: "turn_failed", text: "my secret line" })),
    entry("session", "warning", "said", "my secret line"),
    entry("rephrase", "error", "call-failed", JSON.stringify({ text: "my secret line" })),
  ];
  const info = debugInfo(state, context);
  assert.doesNotMatch(info, /secret/);
  assert.match(info, /session error: turn_failed$/m);
});

test("a session nothing is known of yet still makes a report", () => {
  const info = debugInfo(emptyState(), { ...context, version: undefined });
  assert.match(info, /^Version: unknown$/m);
  assert.match(info, /^Problems: none$/m);
});
