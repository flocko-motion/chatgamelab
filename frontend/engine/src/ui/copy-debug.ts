/**
 * The Problems tab's button that copies the debug info (debug-info.ts) to
 * paste into a report. A page without clipboard access shows the text
 * instead, selected, to copy by hand.
 */
import { debugInfo } from "../debug-info.js";
import type { SessionRef } from "../client.js";
import type { PlaybackEngineState } from "../state.js";
import { text } from "../texts.js";

/** How long the button says it copied. */
const SAID_MS = 2000;

export class CopyDebug {
  #version: string | undefined;

  constructor(
    private readonly button: HTMLButtonElement,
    private readonly fallback: HTMLTextAreaElement,
    private readonly session: SessionRef,
    private readonly state: () => PlaybackEngineState,
  ) {
    // Asked ahead: a browser copies only right after the press, not after a wait.
    void session.client.getApiVersion().then((answer) => {
      this.#version = answer.data.version;
    }).catch(() => {});
    button.addEventListener("click", () => void this.#copy());
    this.relabel();
  }

  relabel(): void {
    this.button.textContent = text("insights.copyDebug");
    this.fallback.setAttribute("aria-label", text("insights.copyDebug"));
  }

  async #copy(): Promise<void> {
    const info = debugInfo(this.state(), {
      version: this.#version,
      address: new URL(`/sessions/${encodeURIComponent(this.session.id)}`, location.origin).href,
      browser: navigator.userAgent,
      view: `${innerWidth}×${innerHeight} of ${screen.width}×${screen.height}`,
      now: new Date(),
    });
    try {
      await navigator.clipboard.writeText(info);
      this.fallback.hidden = true;
      this.button.textContent = text("insights.debugCopied");
      setTimeout(() => this.relabel(), SAID_MS);
    } catch {
      this.fallback.value = info;
      this.fallback.hidden = false;
      this.fallback.select();
    }
  }
}
