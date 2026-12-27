import assert from "node:assert/strict";
import { test } from "node:test";
import { AudioIO } from "./ui/audio.js";

/** An audio context that sleeps until a touch lets it run, as a browser's does. */
class SleepingContext {
  static touched = false;
  static made: SleepingContext[] = [];
  state = "suspended";
  currentTime = 0;
  destination = {};
  started: { at: number; samples: number; stopped: boolean }[] = [];
  constructor() {
    SleepingContext.made.push(this);
  }
  /** Stays pending while no touch has come, as WebKit's does. */
  resume(): Promise<void> {
    if (!SleepingContext.touched) return new Promise(() => {});
    this.state = "running";
    return Promise.resolve();
  }
  close(): Promise<void> {
    this.state = "closed";
    return Promise.resolve();
  }
  createBuffer(_channels: number, length: number, rate: number) {
    return { duration: length / rate, length, getChannelData: () => new Float32Array(length) };
  }
  createBufferSource() {
    const started = this.started;
    let mine: (typeof started)[number] | undefined;
    return {
      buffer: null as { length: number } | null,
      onended: null,
      connect() {},
      start(at: number) {
        mine = { at, samples: this.buffer?.length ?? 0, stopped: false };
        started.push(mine);
      },
      stop() {
        if (mine) mine.stopped = true;
      },
    };
  }
}

function fresh(touched: boolean): void {
  SleepingContext.touched = touched;
  SleepingContext.made = [];
  (globalThis as unknown as { AudioContext: unknown }).AudioContext = SleepingContext;
}

const HALF_SECOND = new Int16Array(12_000).fill(1).buffer;

test("speech before any touch waits in order, and plays from its start once touched", () => {
  fresh(false);
  const audio = new AudioIO("");
  audio.play(HALF_SECOND);
  audio.play(HALF_SECOND);
  const [context] = SleepingContext.made;
  assert.equal(context?.state, "suspended");
  assert.deepEqual(context?.started.map((s) => s.at), [0, 0.5]);

  SleepingContext.touched = true;
  audio.wake();
  assert.equal(context?.state, "running");
  assert.equal(SleepingContext.made.length, 1);
});

test("the context the Play button opened carries the speech, and closes with the page", () => {
  fresh(true);
  const handed = new SleepingContext();
  const audio = new AudioIO("", handed as unknown as AudioContext);
  audio.play(HALF_SECOND);
  assert.equal(handed.started.length, 1);
  assert.equal(SleepingContext.made.length, 1, "no second context for playing");

  audio.release();
  assert.equal(handed.started[0]?.stopped, true);
  assert.equal(handed.state, "closed");
});

test("a discard stops what plays, and the next reply starts at once", () => {
  fresh(true);
  const audio = new AudioIO("");
  audio.play(HALF_SECOND);
  audio.play(HALF_SECOND);
  audio.discard();
  audio.play(HALF_SECOND);
  const started = SleepingContext.made[0]?.started ?? [];
  assert.deepEqual(started.map((s) => s.stopped), [true, true, false]);
  assert.equal(started[2]?.at, 0);
});
