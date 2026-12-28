import assert from "node:assert/strict";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { pathToFileURL } from "node:url";
import { Lips } from "./ui/lips.js";

test("HeadAudio holds and fades the shapes itself, and avatarz gets them in its order", async (t) => {
  // Stand-ins for what only a browser has.
  const folder = mkdtempSync(join(tmpdir(), "lips-"));
  t.after(() => rmSync(folder, { recursive: true }));
  writeFileSync(
    join(folder, "headaudio.min.mjs"),
    `export class HeadAudio {
      constructor(context, options) { this.options = options; globalThis.made = this; }
      async loadModel(url) { this.model = url; }
      start() {} stop() { this.stopped = true; } disconnect() {} update() {} resetAll() {}
    }`,
  );
  const world = globalThis as unknown as Record<string, unknown>;
  world.AnalyserNode = class {
    getFloatTimeDomainData(samples: Float32Array): void {
      samples.fill(0.5);
    }
    disconnect(): void {}
  };
  t.after(() => {
    delete world.AnalyserNode;
    delete world.made;
  });
  const context = { audioWorklet: { addModule: async () => {} } } as unknown as BaseAudioContext;
  const lips = new Lips(pathToFileURL(`${folder}/`));
  await lips.start({ connect: () => {} } as unknown as AudioNode, context);

  const node = world.made as {
    options: { visemeMinMs: number; visemeRampMs: number };
    onvalue(name: string, value: number): void;
    onstarted(): void;
    onended(): void;
    stopped?: boolean;
  };
  assert.deepEqual([node.options.visemeMinMs, node.options.visemeRampMs], [120, 100]);
  node.onstarted();
  node.onvalue("viseme_aa", 0.75);
  node.onvalue("viseme_unknown", 1);
  const frame = lips.read();
  assert.equal(frame.speaking, true);
  assert.deepEqual([...frame.visemes], [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0.75, 0, 0, 0, 0]);
  assert.ok(frame.energy > 0);
  node.onended();
  assert.equal(lips.read().speaking, false);
  lips.stop();
  assert.equal(node.stopped, true);
});
