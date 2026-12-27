import assert from "node:assert/strict";
import { test } from "node:test";
import { heldBy } from "./hold.js";

test("the platform's page holds the game and lets it go by message", () => {
  assert.equal(heldBy({ type: "cgl-hold", held: true }), true);
  assert.equal(heldBy({ type: "cgl-hold", held: false }), false);
  assert.equal(heldBy({ type: "cgl-hold" }), null);
  assert.equal(heldBy({ type: "cgl-css", held: true }), null);
  assert.equal(heldBy("cgl-hold"), null);
  assert.equal(heldBy(null), null);
});
