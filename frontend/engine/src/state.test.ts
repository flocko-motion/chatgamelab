import assert from "node:assert/strict";
import { test } from "node:test";
import type { Topology } from "./client.js";
import { emptyState, preparing, type PlaybackEngineState } from "./state.js";

const topology = {
  name: "adventure",
  nodes: [
    { name: "cast", role: "block" },
    { name: "condense-scenario", role: "block" },
    { name: "image-style", role: "block" },
    { name: "start-game", role: "gate" },
  ],
  edges: [],
} as unknown as Topology;

// While the game prepares, the steps still running are shown, in the
// wiring's order, without the start itself; each drops out as it finishes,
// and none show once the game has begun.
test("preparing lists the blocks still running before the start", () => {
  const state = emptyState();
  state.topology = topology;
  state.phases = { cast: "working", "condense-scenario": "ready", "image-style": "working", "start-game": "working" };
  assert.deepEqual(preparing(state), ["cast", "image-style"]);

  state.phases.cast = "ready";
  assert.deepEqual(preparing(state), ["image-style"]);

  state.started = true;
  state.phases.cast = "working";
  assert.deepEqual(preparing(state), []);
});

// The sound switch sits beside the microphone in a game played in turns
// that speaks its replies. It is not there in a live conversation, nor where
// narration is off and the key may not turn it back on.
test("narration says whether a game in turns speaks, where it may be switched", async () => {
  const { narration } = await import("./state.js");
  const toggles = { images: false, "audio-out": true, "audio-in": true, "audio-live": false };
  const state = emptyState();
  state.topology = { ...topology, inputs: ["text", "audio-push-to-talk"], switches: ["audio-out", "audio-in"] } as Topology;
  assert.equal(narration(state), null, "nothing before the session settles");

  state.settled = { offer: "key", choice: { tier: "low", toggles: { ...toggles } } } as PlaybackEngineState["settled"];
  state.options = {
    offers: [{ offer: "key", tiers: [{ tier: "low", toggles: { ...toggles } }] }],
  } as unknown as PlaybackEngineState["options"];
  assert.equal(narration(state), true);

  state.settled!.choice.toggles["audio-out"] = false;
  assert.equal(narration(state), false, "off, and the key allows it back on");

  state.options!.offers[0]!.tiers[0]!.toggles["audio-out"] = false;
  assert.equal(narration(state), null, "off for good: nothing to switch");

  state.settled!.choice.toggles["audio-out"] = true;
  state.topology = { ...state.topology, inputs: ["audio-full-duplex"] } as Topology;
  assert.equal(narration(state), null, "a live conversation has its own controls");

  state.topology = { ...state.topology, inputs: ["text"], switches: ["images"] } as Topology;
  assert.equal(narration(state), null, "a wiring without narration");
});
