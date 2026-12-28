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
  /** As the genre declares them, and as this game offers them. */
  #declared: readonly DisplayOption[] = [];
  #options: readonly DisplayOption[] = [];
  #painted = "";
  /** What suits this game best, by the option's name. */
  readonly #suits = new Map<string, string>();

  constructor(
    private readonly rows: HTMLElement,
    private readonly memory: Memory,
    private readonly onChange: () => void,
    /** Values not every game has what it takes for, by the option's name: offered once suit() says so. */
    private readonly withheld: Readonly<Record<string, string>> = {},
  ) {}

  /** What an option is set to; nothing where the genre has no such option. */
  value(name: string): string | undefined {
    const option = this.#options.find((o) => o.name === name);
    return option && this.#valueOf(option);
  }

  /** Whether the genre has a value for an option, offered or withheld. */
  declares(name: string, value: string): boolean {
    return this.#declared.some((o) => o.name === name && o.values.includes(value));
  }

  /** Offers a value and makes it this game's default; the player's own pick still goes first. */
  suit(name: string, value: string): void {
    this.#suits.set(name, value);
    this.#paint();
    this.onChange();
  }

  #valueOf(option: DisplayOption): string {
    return displayValue(this.memory, this.#genre, option, this.#suits.get(option.name));
  }

  render(state: PlaybackEngineState): void {
    this.#genre = state.topology?.name ?? "";
    this.#declared = state.topology?.display ?? [];
    this.#paint();
  }

  #paint(): void {
    this.#options = this.#declared.map((option) => ({
      ...option,
      values: option.values.filter(
        (value) => value !== this.withheld[option.name] || value === this.#suits.get(option.name),
      ),
    }));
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
    list.value = this.#valueOf(option);
    list.addEventListener("change", () => {
      keepDisplay(this.memory, this.#genre, option, list.value);
      this.onChange();
    });
    row.append(label, list);
    return row;
  }
}
