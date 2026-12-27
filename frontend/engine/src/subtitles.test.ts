import assert from "node:assert/strict";
import { test } from "node:test";
import type { Utterance } from "./state.js";
import { subtitles } from "./subtitles.js";

let id = 0;
const line = (speaker: Utterance["speaker"], text: string): Utterance => ({ id: id++, speaker, text, complete: true });

test("the character's words run on through an interjection of the player's", () => {
  const talk = [line("npc", "Are you telling me this so I'll"), line("player", "I would"), line("npc", "confirm it?")];
  assert.deepEqual(subtitles(talk, "npc"), ["Are you telling me this so I'll confirm it?"]);
  assert.deepEqual(subtitles(talk, "player"), ["I would"]);
});

test("a subtitle ends with a sentence, and short ones share it", () => {
  assert.deepEqual(subtitles([line("npc", "Well. Yes. That is the truth of it, then. Coffee?")], "npc"), [
    "Well. Yes. That is the truth of it, then.",
    "Coffee?",
  ]);
});

test("words arriving later never move an earlier cut", () => {
  const words = "I came over the bridge at night and nobody asked me anything, which I found strange. ".repeat(6).trim().split(" ");
  let before: string[] = [];
  for (let n = 1; n <= words.length; n++) {
    const now = subtitles([line("npc", words.slice(0, n).join(" "))], "npc");
    assert.deepEqual(now.slice(0, before.length - 1), before.slice(0, -1));
    assert.ok(now.every((cut) => cut.length <= 84));
    before = now;
  }
});

test("a language without spaces is cut too, never before its punctuation", () => {
  const cut = subtitles([line("npc", "我昨天晚上走过那座桥，没有人问我任何问题。".repeat(5))], "npc");
  assert.ok(cut.length > 3);
  assert.ok(cut.every((c) => c.length <= 42 && !/^[，。]/.test(c)), cut.join("|"));
  assert.equal(cut.join(""), "我昨天晚上走过那座桥，没有人问我任何问题。".repeat(5));
});

test("nobody spoke yet: no subtitle", () => {
  assert.deepEqual(subtitles([], "npc"), []);
});
