import assert from "node:assert/strict";
import { test } from "node:test";
import { gameEntry } from "./game-entry.js";

test("the platform's page says whether the player edits the game or views it", () => {
  assert.equal(gameEntry({ type: "cgl-game-entry", entry: "edit" }), "edit");
  assert.equal(gameEntry({ type: "cgl-game-entry", entry: "view" }), "view");
  assert.equal(gameEntry({ type: "cgl-game-entry", entry: "delete" }), null);
  assert.equal(gameEntry({ type: "cgl-hold", entry: "edit" }), null);
  assert.equal(gameEntry("edit"), null);
  assert.equal(gameEntry(null), null);
});
