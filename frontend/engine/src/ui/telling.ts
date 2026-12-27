/**
 * The text length and style in the game's Settings during play: two lists
 * that paint the session's state and pass the player's pick on. "Automatic"
 * is no choice, and names what holds then.
 */
import type { TextLength, TextStyle } from "../client.js";
import type { TextChoice } from "../playback-engine.js";
import type { PlaybackEngineState } from "../state.js";
import { filled, text, type TextKey } from "../texts.js";

const LENGTHS: Record<TextLength, TextKey> = {
  short: "telling.lengthShort",
  normal: "telling.lengthNormal",
  long: "telling.lengthLong",
};
const STYLES: Record<TextStyle, TextKey> = {
  simple: "telling.styleSimple",
  normal: "telling.styleNormal",
  literary: "telling.styleLiterary",
};

export class TellingLists {
  /** Picks the engine has not answered yet. */
  #asked = 0;
  #shown: PlaybackEngineState | null = null;

  constructor(
    private readonly length: HTMLSelectElement,
    private readonly style: HTMLSelectElement,
    private readonly onPick: (choice: TextChoice) => Promise<unknown>,
  ) {
    length.addEventListener("change", () => void this.#pick({ length: length.value as TextLength | "" }));
    style.addEventListener("change", () => void this.#pick({ style: style.value as TextStyle | "" }));
  }

  /** The lists stay as picked until the engine answers; refused, they go back. */
  async #pick(choice: TextChoice): Promise<void> {
    this.#asked++;
    await this.onPick(choice);
    this.#asked--;
    if (this.#shown) this.render(this.#shown);
  }

  render(state: PlaybackEngineState): void {
    this.#shown = state;
    if (this.#asked > 0) return;
    const telling = state.text;
    paint(this.length, LENGTHS, telling?.own.length, telling?.default.length);
    paint(this.style, STYLES, telling?.own.style, telling?.default.style);
  }
}

/** Fills a list with its options in the current language and selects what holds; hidden until that is known. */
function paint<T extends string>(list: HTMLSelectElement, names: Record<T, TextKey>, own: T | undefined, fallback: T | undefined): void {
  const row = list.closest("label");
  if (row) row.hidden = !fallback;
  if (!fallback) return;
  const words = [
    ["", filled("telling.automatic", { value: text(names[fallback]) })],
    ...(Object.keys(names) as T[]).map((name) => [name, text(names[name])]),
  ] as const;
  // Painted anew only when the words change, so an unfolded list stays as it is.
  const painted = JSON.stringify(words);
  if (list.dataset["painted"] !== painted) {
    list.dataset["painted"] = painted;
    list.replaceChildren(...words.map(([value, label]) => new Option(label, value)));
  }
  if (list.value !== (own ?? "")) list.value = own ?? "";
}
