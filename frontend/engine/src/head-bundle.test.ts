import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { test } from "node:test";
import { unzipSync } from "fflate";
import { bundleHead } from "./head-bundle.js";
import { previewHead } from "./ui/avatar-preview.js";

// Tests run from frontend/, bundled into engine/.test.
const read = (path: string): Uint8Array => new Uint8Array(readFileSync(path));
const rig = read("engine/avatar/rig.zip");
const HEADS = "../experiments/make-avatar/heads";
const erwin = read(`${HEADS}/Erwin.ply`);

/** A head with its last number changed. */
function changed(number: number): Uint8Array {
  const head = erwin.slice();
  new DataView(head.buffer).setFloat32(head.length - 4, number, true);
  return head;
}

test("a bundled head has its offset.ply beside the rig's files, which stay as they are", () => {
  const files = unzipSync(rig);
  const names = ["", "animation.glb", "iris_occlusion.json", "skin.glb", "vertex_order.json"].map((name) => `rig/${name}`);
  assert.deepEqual(Object.keys(files).sort(), names);
  const bundled = unzipSync(bundleHead(rig, erwin));
  // The renderer finds the folder by its own entry, "rig/".
  assert.ok("rig/" in bundled);
  assert.deepEqual(Object.keys(bundled).sort(), [...names, "rig/offset.ply"].sort());
  for (const name of names) assert.ok(Buffer.from(bundled[name]!).equals(files[name]!), name);
  assert.ok(Buffer.from(bundled["rig/offset.ply"]!).equals(erwin));
});

test("every head of ours is one", () => {
  for (const name of readdirSync(HEADS)) assert.doesNotThrow(() => bundleHead(rig, read(`${HEADS}/${name}`)), name);
});

const NOT_HEADS: readonly (readonly [string, Uint8Array])[] = [
  ["empty", new Uint8Array(0)],
  ["cut short", erwin.slice(0, -1)],
  ["too long", new Uint8Array([...erwin, 0])],
  ["another header", new Uint8Array(erwin.length)],
  ["not a number", changed(NaN)],
  ["infinite", changed(Infinity)],
];

test("bytes that are no head are refused", () => {
  for (const [what, bytes] of NOT_HEADS) assert.throws(() => bundleHead(rig, bytes), { name: "NotAHead" }, what);
});

test("the preview refuses bytes that are no head by name, before it loads or shows anything", async (t) => {
  const fetched = t.mock.method(globalThis, "fetch", () => Promise.reject(new Error("offline")));
  // A place that fails on any use.
  const place = new Proxy({}, { get: () => assert.fail("the place was touched") }) as HTMLElement;
  for (const [what, bytes] of NOT_HEADS) {
    await assert.rejects(previewHead(place, bytes.slice().buffer), { name: "NotAHead" }, what);
  }
  assert.equal(fetched.mock.callCount(), 0);
});

test("a preview that cannot run for another reason says so by another error, and leaves its place empty", async (t) => {
  t.mock.method(globalThis, "fetch", () => Promise.reject(new Error("offline")));
  const children = new Set<object>();
  const place = { append: (child: object) => children.add(child) } as unknown as HTMLElement;
  const browser = globalThis as unknown as Record<string, unknown>;
  browser.document = {
    createElement: () => {
      const layer = { style: {}, remove: () => children.delete(layer) };
      return layer;
    },
  };
  browser.OfflineAudioContext = class {
    createGain(): object {
      return {};
    }
  };
  t.after(() => {
    delete browser.document;
    delete browser.OfflineAudioContext;
  });
  await assert.rejects(previewHead(place, erwin.slice().buffer), { name: "Error", message: "offline" });
  assert.equal(children.size, 0);
});
