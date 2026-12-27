/**
 * The genre's display options in the game's Settings: one list for each
 * option the topology names, so a genre brings a new one without this page
 * knowing it.
 */
import type { DisplayOption } from "../client.js";
import { displayValue, keepDisplay } from "../display.js";
import type { Memory } from "../launch.js";
import type { PlaybackEngineState } from "../state.js";
import { displayLabel } from "../texts.js";

export class DisplayRows {
  #genre = "";
  #options: readonly DisplayOption[] = [];
  #painted = "";

  constructor(
    private readonly rows: HTMLElement,
    private readonly memory: Memory,
    private readonly onChange: () => void,
  ) {}

  /** What an option is set to; nothing where the genre has no such option. */
  value(name: string): string | undefined {
    const option = this.#options.find((o) => o.name === name);
    return option && displayValue(this.memory, this.#genre, option);
  }

  render(state: PlaybackEngineState): void {
    this.#genre = state.topology?.name ?? "";
    this.#options = state.topology?.display ?? [];
    // Painted anew only when the words change, so an unfolded list stays as it is.
    const words = this.#options.map((o) => [o.name, displayLabel(o.name), o.values.map(displayLabel)]);
    const painted = JSON.stringify([this.#genre, words]);
    if (painted === this.#painted) return;
    this.#painted = painted;
    this.rows.replaceChildren(...this.#options.map((option) => this.#row(option)));
  }

  #row(option: DisplayOption): HTMLElement {
    const row = document.createElement("label");
    row.className = "menu-row";
    const label = document.createElement("span");
    label.className = "menu-label";
    label.textContent = displayLabel(option.name);
    const list = document.createElement("select");
    list.append(...option.values.map((value) => new Option(displayLabel(value), value)));
    list.value = displayValue(this.memory, this.#genre, option);
    list.addEventListener("change", () => {
      keepDisplay(this.memory, this.#genre, option, list.value);
      this.onChange();
    });
    row.append(label, list);
    return row;
  }
}
