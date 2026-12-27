/**
 * Push-to-talk: the player holds the button, or Space while not typing, and
 * releases to send what they said as one clip. Sliding off the button cancels.
 * A recording stops and sends at LONGEST_MS; a press shorter than SHORTEST_MS
 * sends nothing, as it holds no words.
 *
 * It owns the button's recording state and its ring; whether the button shows
 * at all is the view's.
 */
import type { AudioIO } from "./audio.js";
import { text } from "../texts.js";

const SAMPLE_RATE = 24_000;
const SHORTEST_MS = 300;
const LONGEST_MS = 30_000;

export interface TalkHandlers {
  /** One clip of PCM16 at 24 kHz mono, the whole utterance. */
  onClip(clip: ArrayBuffer): void;
  /** The microphone was refused, or there is none. */
  onDenied(): void;
}

export class HoldToTalk {
  #frames: ArrayBuffer[] = [];
  /** Set while a press lasts, from its start. */
  #started: number | null = null;
  /** The capture starting, which a release may outrun on the first press. */
  #capturing: Promise<boolean> | null = null;
  #tick = 0;
  /** Stops the recording at the longest, even in a tab the browser stopped painting. */
  #cutoff: ReturnType<typeof setTimeout> | null = null;

  constructor(
    private readonly button: HTMLButtonElement,
    private readonly audio: AudioIO,
    private readonly handlers: TalkHandlers,
    typing: () => boolean,
  ) {
    this.#paint();
    button.addEventListener("pointerdown", (event) => {
      if (event.button !== 0 || button.disabled) return;
      // Kept from becoming a click or a text selection, which a long press is on touch.
      event.preventDefault();
      // A touch holds on to the button it began on; released, sliding off leaves it and cancels.
      if (button.hasPointerCapture(event.pointerId)) button.releasePointerCapture(event.pointerId);
      void this.#start();
    });
    button.addEventListener("pointerup", () => void this.#finish(true));
    button.addEventListener("pointerleave", () => void this.#finish(false));
    button.addEventListener("pointercancel", () => void this.#finish(false));
    button.addEventListener("contextmenu", (event) => event.preventDefault());

    document.addEventListener("keydown", (event) => {
      if (event.code !== "Space" || event.repeat || typing() || button.disabled || !this.#visible()) return;
      event.preventDefault();
      void this.#start();
    });
    document.addEventListener("keyup", (event) => {
      if (event.code !== "Space" || this.#started === null) return;
      event.preventDefault();
      void this.#finish(true);
    });
  }

  /** Drops a recording in progress, as when voice input goes off. */
  cancel(): void {
    void this.#finish(false);
  }

  /** Says the button's words again, as after the language changed. */
  refresh(): void {
    if (this.#started === null) this.#paint();
  }

  #visible(): boolean {
    return this.button.style.display !== "none";
  }

  async #start(): Promise<void> {
    if (this.#started !== null) return;
    this.#started = performance.now();
    this.#frames = [];
    this.#paint();
    this.#tick = requestAnimationFrame(() => this.#progress());
    this.#cutoff = setTimeout(() => void this.#finish(true), LONGEST_MS);

    this.#capturing = this.audio
      .startCapture((frame) => this.#frames.push(frame))
      .then(() => true)
      .catch(() => false);
    const started = await this.#capturing;
    if (!started) {
      // Asked on the first press; refused, the player can still type.
      this.#reset();
      this.handlers.onDenied();
      return;
    }
    // Released while the browser was still asking for the microphone.
    if (this.#started === null) this.audio.stopCapture();
  }

  /** Fills the ring towards the longest recording. */
  #progress(): void {
    if (this.#started === null) return;
    const elapsed = performance.now() - this.#started;
    this.button.style.setProperty("--progress", String(Math.min(elapsed / LONGEST_MS, 1)));
    this.#tick = requestAnimationFrame(() => this.#progress());
  }

  async #finish(send: boolean): Promise<void> {
    if (this.#started === null) return;
    const capturing = this.#capturing;
    const frames = this.#frames;
    this.#reset();
    if (!(await capturing)) return;
    this.audio.stopCapture();

    const bytes = frames.reduce((sum, frame) => sum + frame.byteLength, 0);
    const ms = (bytes / 2 / SAMPLE_RATE) * 1000;
    if (!send || ms < SHORTEST_MS) return;
    const clip = new Uint8Array(bytes);
    let at = 0;
    for (const frame of frames) {
      clip.set(new Uint8Array(frame), at);
      at += frame.byteLength;
    }
    this.handlers.onClip(clip.buffer);
  }

  #reset(): void {
    cancelAnimationFrame(this.#tick);
    if (this.#cutoff !== null) clearTimeout(this.#cutoff);
    this.#cutoff = null;
    this.#started = null;
    this.#capturing = null;
    this.#frames = [];
    this.#paint();
  }

  /** The button says whether it records, in its look and in words. */
  #paint(): void {
    const recording = this.#started !== null;
    this.button.dataset.state = recording ? "recording" : "idle";
    this.button.style.setProperty("--progress", "0");
    const label = text(recording ? "talk.recording" : "talk.hold");
    this.button.setAttribute("aria-label", label);
    this.button.title = label;
    this.button.setAttribute("aria-pressed", String(recording));
  }
}

/** A press shorter than this is a tap: it latches the microphone open until the next one. */
const TAP_MS = 250;

export interface LiveTalkHandlers {
  /** The player is to be heard now, or no longer. */
  onHeld(held: boolean): void;
}

/** Space presses what has the focus within `element`, as everywhere else on the web, rather than talking. */
export function keepSpace(element: HTMLElement): void {
  element.addEventListener("keydown", (event) => {
    if (event.code === "Space") event.stopPropagation();
  });
}

/**
 * Push-to-talk in a live conversation: the connection stays open, and the
 * player is heard only while they hold the button, or Space while not typing.
 * A short tap latches it open, as a voice message does, until the next tap
 * (or Escape). Pressing while the character speaks interrupts it, as speaking
 * up always does.
 *
 * Nothing is recorded here; the voice gates its own microphone. This only
 * says when, and paints the button.
 */
export class LiveHold {
  /** When the press under way began; null while none is. */
  #pressed: number | null = null;
  #latched = false;
  /** A press that ended a latch: its release does nothing more. */
  #closing = false;

  constructor(
    private readonly button: HTMLButtonElement,
    private readonly label: HTMLElement,
    private readonly handlers: LiveTalkHandlers,
    typing: () => boolean,
  ) {
    this.#paint();
    button.addEventListener("pointerdown", (event) => {
      if (event.button !== 0 || button.disabled) return;
      event.preventDefault();
      // Kept on the button, so a finger that drifts while talking does not end the turn.
      button.setPointerCapture(event.pointerId);
      this.#down();
    });
    button.addEventListener("pointerup", () => this.#up());
    button.addEventListener("pointercancel", () => this.#up());
    button.addEventListener("contextmenu", (event) => event.preventDefault());
    // The pointer handles it; a click from the keyboard (Enter) toggles the latch.
    button.addEventListener("click", (event) => {
      if (event.detail !== 0 || button.disabled) return;
      if (this.#latched) this.#stop();
      else this.#latch();
    });

    document.addEventListener("keydown", (event) => {
      if (event.code === "Escape" && this.#latched) {
        this.#stop();
        return;
      }
      if (event.code !== "Space" || event.repeat || typing() || button.disabled || !this.#visible()) return;
      event.preventDefault();
      this.#down();
    });
    document.addEventListener("keyup", (event) => {
      if (event.code !== "Space" || (this.#pressed === null && !this.#closing)) return;
      event.preventDefault();
      this.#up();
    });
  }

  /** Lets go of whatever is held, as when the conversation pauses or push-to-talk goes off. */
  cancel(): void {
    if (this.#pressed === null && !this.#latched) return;
    this.#stop();
  }

  /** Says the button's words again, as after the language changed. */
  refresh(): void {
    this.#paint();
  }

  #visible(): boolean {
    return this.button.style.display !== "none";
  }

  #down(): void {
    if (this.#pressed !== null) return;
    if (this.#latched) {
      // The tap that ends a latch.
      this.#closing = true;
      this.#stop();
      return;
    }
    this.#pressed = performance.now();
    this.handlers.onHeld(true);
    this.#paint();
  }

  #up(): void {
    if (this.#closing) {
      this.#closing = false;
      return;
    }
    if (this.#pressed === null) return;
    // Left set for #stop, which lets go only of what is held.
    if (performance.now() - this.#pressed < TAP_MS) this.#latch();
    else this.#stop();
  }

  #latch(): void {
    this.#pressed = null;
    this.#latched = true;
    this.handlers.onHeld(true);
    this.#paint();
  }

  #stop(): void {
    const was = this.#pressed !== null || this.#latched;
    this.#pressed = null;
    this.#latched = false;
    if (was) this.handlers.onHeld(false);
    this.#paint();
  }

  /** The button says whether the player is heard, in its look and in words. */
  #paint(): void {
    const state = this.#latched ? "latched" : this.#pressed !== null ? "recording" : "idle";
    this.button.dataset.state = state;
    const words = text(state === "latched" ? "talk.latched" : state === "recording" ? "talk.recording" : "talk.hold");
    this.label.textContent = words;
    this.button.title = state === "idle" ? text("talk.holdOrTap") : words;
    this.button.setAttribute("aria-label", state === "idle" ? text("talk.holdOrTap") : words);
    this.button.setAttribute("aria-pressed", String(state !== "idle"));
  }
}
