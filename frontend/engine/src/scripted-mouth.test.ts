import assert from "node:assert/strict";
import { test } from "node:test";
import { ScriptedMouth } from "./scripted-mouth.js";

test("the mouth rests until it talks, moves for about three seconds, and rests again", () => {
  let now = 0;
  const mouth = new ScriptedMouth(() => now);
  assert.equal(mouth.read().speaking, false);
  assert.equal(mouth.read().visemes[0], 1);

  mouth.talk();
  let spoke = 0;
  const seen = new Set<number>();
  for (; now < 6000; now += 16) {
    const { speaking, visemes } = mouth.read();
    if (speaking) spoke = now;
    seen.add(visemes.indexOf(Math.max(...visemes)));
  }
  assert.ok(spoke > 2500 && spoke < 3500, `it spoke for ${spoke} ms`);
  assert.ok(seen.size > 8, `${seen.size} shapes`);
  const { visemes, energy } = mouth.read();
  assert.ok(visemes[0]! > 0.99 && energy < 0.01);
});
