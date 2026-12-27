import assert from "node:assert/strict";
import { test } from "node:test";
import { copyText, handOver, type ClipboardWriter } from "./debug-snapshot.js";

const describe = (snapshot: string | null): string => (snapshot ? `Debug snapshot: ${snapshot}` : "basics");

/** A clipboard that keeps what is copied. */
function clipboard() {
  const kept: { text: string | null; copy: (text: Promise<string>) => Promise<boolean> } = {
    text: null,
    copy: async (text) => {
      kept.text = await text;
      return true;
    },
  };
  return kept;
}

test("with consent, the copied text names the stored snapshot", async () => {
  const board = clipboard();
  const handed = await handOver(async () => "s-1", describe, board.copy);
  assert.deepEqual(handed, { text: "Debug snapshot: s-1", stored: true, copied: true });
  assert.equal(board.text, "Debug snapshot: s-1");
});

test("without consent, or when nothing could be stored, the basics are copied", async () => {
  const basics = { text: "basics", stored: false, copied: true };
  assert.deepEqual(await handOver(null, describe, clipboard().copy), basics);
  const unreachable = () => Promise.reject(new TypeError("Failed to fetch"));
  assert.deepEqual(await handOver(unreachable, describe, clipboard().copy), basics);
});

test("the clipboard is asked for at once, before the server answers", async () => {
  let answer: (id: string) => void = () => {};
  let asked = false;
  const handed = handOver(() => new Promise((resolve) => (answer = resolve)), describe, async (text) => {
    asked = true;
    await text;
    return true;
  });
  assert.equal(asked, true);
  answer("s-1");
  assert.equal((await handed).stored, true);
});

test("a snapshot stays stored when the text cannot be copied", async () => {
  const handed = await handOver(async () => "s-1", describe, async () => false);
  assert.deepEqual(handed, { text: "Debug snapshot: s-1", stored: true, copied: false });
});

test("a browser that takes no text to come gets it once it is there", async () => {
  let written = "";
  const old: ClipboardWriter = {
    write: () => Promise.reject(new TypeError("no promises")),
    writeText: async (text) => void (written = text),
  };
  assert.equal(await copyText(Promise.resolve("words"), old), true);
  assert.equal(written, "words");
  const denied: ClipboardWriter = { write: old.write, writeText: () => Promise.reject(new Error("denied")) };
  assert.equal(await copyText(Promise.resolve("words"), denied), false);
  assert.equal(await copyText(Promise.resolve("words"), undefined), false);
});
