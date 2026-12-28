import assert from "node:assert/strict";
import { test } from "node:test";
import { playbackEngine } from "../../src/i18n/locales/en.json";
import { PRESETS } from "./ui/theme/presets/index.js";

test("every theme the player can pick has a name, and every name a theme", () => {
  assert.deepEqual(Object.keys(playbackEngine.themes).sort(), Object.keys(PRESETS).sort());
});
