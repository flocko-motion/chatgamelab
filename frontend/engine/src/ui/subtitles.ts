/**
 * A live conversation as subtitles: the session's picture fills the scene
 * and the current words stand over it. The dialogue is kept underneath, whole,
 * so switching back shows all of it.
 */
import type { PlaybackEngineState } from "../state.js";
import { subtitles } from "../subtitles.js";
import { said } from "../texts.js";

/** How long the last words stand before they fade back, and a notice before it goes. */
const LINGER_MS = 5000;
const NOTICE_MS = 10000;

export class Subtitles {
  readonly #lines: HTMLElement;
  readonly #before: HTMLElement;
  readonly #now: HTMLElement;
  readonly #mine: HTMLElement;
  readonly #notice: HTMLElement;
  #shown = "";
  #notices = 0;
  #quiet: ReturnType<typeof setTimeout> | undefined;
  #noticeGone: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private readonly root: HTMLElement,
    private readonly layer: HTMLElement,
  ) {
    const find = (name: string): HTMLElement => {
      const element = layer.querySelector<HTMLElement>(`.subtitle-${name}`);
      if (!element) throw new Error(`missing .subtitle-${name}`);
      return element;
    };
    this.#lines = find("lines");
    this.#before = find("before");
    this.#now = find("now");
    this.#mine = find("mine");
    this.#notice = find("notice");
  }

  /** Once the game is over the dialogue shows, with the line saying why. */
  render(state: PlaybackEngineState, wanted: boolean): void {
    const on = wanted && !state.over;
    this.layer.hidden = !on;
    this.root.classList.toggle("subtitled", on);
    this.#tell(state);
    if (!on) return;

    const theirs = subtitles(state.utterances, "npc");
    const last = state.utterances.at(-1);
    const mine = last?.speaker === "player" ? (subtitles([last], "player").at(-1) ?? "") : "";
    const lines = [theirs.at(-2) ?? "", theirs.at(-1) ?? "", mine] as const;
    const shown = lines.join("\n");
    if (shown === this.#shown) return;
    this.#shown = shown;
    [this.#before.textContent, this.#now.textContent, this.#mine.textContent] = lines;
    this.#lines.classList.remove("quiet");
    clearTimeout(this.#quiet);
    this.#quiet = setTimeout(() => this.#lines.classList.add("quiet"), LINGER_MS);
  }

  /** The newest notice, for a while; the dialogue keeps them all. */
  #tell(state: PlaybackEngineState): void {
    const count = state.notices.length;
    if (count === this.#notices) return;
    const newest = count > this.#notices ? state.notices.at(-1) : undefined;
    this.#notices = count;
    this.#notice.textContent = newest ? said(newest) : "";
    clearTimeout(this.#noticeGone);
    this.#noticeGone = setTimeout(() => (this.#notice.textContent = ""), NOTICE_MS);
  }
}
