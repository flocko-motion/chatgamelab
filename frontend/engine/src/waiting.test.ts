import assert from "node:assert/strict";
import { test } from "node:test";
import { waitingKeys } from "./texts.js";
import { shuffled, waitingSet } from "./ui/waiting.js";

test("each genre waits with its own set of lines", () => {
  assert.equal(waitingSet("adventure"), "adventure");
  assert.equal(waitingSet("npc-live"), "npc");
  assert.equal(waitingSet("npc-rounds"), "npc");
  assert.equal(waitingSet("npc-duo"), "discussion");
  assert.equal(waitingSet(undefined), null);
  assert.equal(waitingSet("something-new"), null);
});

test("a shuffle keeps every line once", () => {
  const keys = waitingKeys("adventure");
  let seed = 0.37;
  const random = () => (seed = (seed * 9301 + 0.49297) % 1);
  assert.deepEqual([...shuffled(keys, random)].sort(), [...keys].sort());
});

test("every set has lines to say", () => {
  for (const set of ["adventure", "npc", "discussion"] as const) {
    assert.ok(waitingKeys(set).length >= 8, set);
  }
});
