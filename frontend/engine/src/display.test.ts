import assert from "node:assert/strict";
import { test } from "node:test";
import { displayValue, keepDisplay } from "./display.js";
import { transientMemory } from "./launch.js";

const option = { name: "conversation", values: ["subtitles", "dialogue"] };

test("the first value holds until the player picks another, for that genre only", () => {
  const memory = transientMemory();
  assert.equal(displayValue(memory, "npc-live", option), "subtitles");
  keepDisplay(memory, "npc-live", option, "dialogue");
  assert.equal(displayValue(memory, "npc-live", option), "dialogue");
  assert.equal(displayValue(memory, "npc-duo", option), "subtitles");
});

test("a kept value the genre no longer offers gives way to the default", () => {
  const memory = transientMemory();
  keepDisplay(memory, "npc-live", option, "film");
  assert.equal(displayValue(memory, "npc-live", option), "subtitles");
});
