import assert from "node:assert/strict";
import { test } from "node:test";
import type { Topology } from "./client.js";
import { Speaking, speaks } from "./speaking.js";
import { emptyState, type PlaybackEngineState } from "./state.js";

function game(inputs: string[], narrates: boolean): PlaybackEngineState {
  const state = emptyState();
  state.topology = {
    name: "g",
    nodes: [],
    edges: [],
    inputs,
    switches: ["audio-out"],
  } as unknown as Topology;
  const toggles = {
    images: false,
    "audio-out": narrates,
    "audio-in": false,
    "audio-live": false,
  };
  state.settled = {
    offer: "key",
    choice: { tier: "low", toggles },
  } as PlaybackEngineState["settled"];
  return state;
}

test("a narrated game speaks from the turn's first work until its sound ends", () => {
  const state = game(["text"], true);
  assert.equal(speaks(state, false), false);
  state.phases = { outline: "working" };
  assert.equal(speaks(state, false), true, "the reply is on its way");
  state.phases = { outline: "ready" };
  assert.equal(speaks(state, true), true, "the reply is still heard");
});

test("a silent game and a live conversation have no narrator to wait for", () => {
  for (const state of [
    game(["text"], false),
    game(["audio-full-duplex"], true),
  ]) {
    state.phases = { outline: "working" };
    assert.equal(speaks(state, true), false);
  }
});

test("a gap in the speech is no end", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const told: boolean[] = [];
  const speaking = new Speaking((now) => told.push(now));
  speaking.set(false);
  speaking.set(true);
  speaking.set(false);
  t.mock.timers.tick(500);
  speaking.set(true);
  t.mock.timers.tick(5000);
  assert.deepEqual(told, [true]);
  speaking.set(false);
  t.mock.timers.tick(1000);
  assert.deepEqual(told, [true, false]);
});
