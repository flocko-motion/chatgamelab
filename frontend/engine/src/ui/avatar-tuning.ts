/**
 * The experimental avatar's panel (#745), over the scene while it is up: whose
 * head it is, and sliders for how it moves its lips. Both take effect while it
 * speaks, and this browser keeps them.
 */
import type { Memory } from "../launch.js";
import { text, type TextKey } from "../texts.js";
import { keepSpace } from "./talk.js";

/**
 * HeadAudio changes its mind about the lips' shape some 30 times a second,
 * twice as often as speech has sounds; at avatarz's own pace the mouth flaps.
 * So by default the lips follow slowly, the jaw opens wider to make up for
 * it, and the voice waits a little longer for them.
 */
const DEFAULTS = { openRate: 4.5, closeRate: 4, softness: 0.7, scale: 1, jawMax: 0.6, jawGain: 3.5, leadMs: 110 };

export type Tuning = Record<keyof typeof DEFAULTS, number>;

const SLIDERS: Readonly<Record<keyof Tuning, { label: TextKey; min: number; max: number; step: number }>> = {
  openRate: { label: "avatar.openRate", min: 1, max: 20, step: 0.5 },
  closeRate: { label: "avatar.closeRate", min: 1, max: 20, step: 0.5 },
  softness: { label: "avatar.softness", min: 0.1, max: 3, step: 0.1 },
  scale: { label: "avatar.scale", min: 0.2, max: 1.5, step: 0.05 },
  jawMax: { label: "avatar.jawMax", min: 0.1, max: 0.6, step: 0.02 },
  jawGain: { label: "avatar.jawGain", min: 0.5, max: 8, step: 0.5 },
  leadMs: { label: "avatar.leadMs", min: 40, max: 400, step: 10 },
};
/** The heads in avatar/, the first being the default. */
const HEADS = ["Jane", "Jack", "John", "Sasha"] as const;
export type HeadName = (typeof HEADS)[number];

const NAMES = Object.keys(SLIDERS) as (keyof Tuning)[];
const KEPT = "cgl.avatarTuning";
const KEPT_HEAD = "cgl.avatarHead";

export class AvatarTuning {
  readonly values: Tuning;
  head: HeadName;
  readonly #rows = new Map<keyof Tuning, () => void>();

  constructor(
    panel: HTMLElement,
    private readonly memory: Memory,
    private readonly onChange: () => void,
    private readonly onHead: () => void,
  ) {
    this.values = { ...DEFAULTS, ...kept(memory) };
    this.head = HEADS.find((name) => name === memory.get(KEPT_HEAD)) ?? HEADS[0];
    const title = document.createElement("summary");
    title.textContent = text("avatar.title");
    const reset = document.createElement("button");
    reset.type = "button";
    reset.textContent = text("avatar.reset");
    reset.addEventListener("click", () => {
      Object.assign(this.values, DEFAULTS);
      this.#changed();
    });
    panel.replaceChildren(title, this.#heads(), ...NAMES.map((name) => this.#row(name)), reset);
    keepSpace(panel);
    for (const show of this.#rows.values()) show();
  }

  #heads(): HTMLElement {
    const row = document.createElement("label");
    const words = document.createElement("span");
    words.textContent = text("avatar.head");
    const select = document.createElement("select");
    select.append(...HEADS.map((name) => new Option(name, name, false, name === this.head)));
    select.addEventListener("change", () => {
      this.head = HEADS.find((name) => name === select.value) ?? HEADS[0];
      this.memory.set(KEPT_HEAD, this.head);
      this.onHead();
    });
    row.append(words, select);
    return row;
  }

  #row(name: keyof Tuning): HTMLElement {
    const { label, min, max, step } = SLIDERS[name];
    const row = document.createElement("label");
    const words = document.createElement("span");
    words.textContent = text(label);
    const value = document.createElement("output");
    const slider = document.createElement("input");
    slider.type = "range";
    // The range before the value, which would be cut to the range it finds.
    Object.assign(slider, { min: String(min), max: String(max), step: String(step) });
    slider.addEventListener("input", () => {
      this.values[name] = Number(slider.value);
      this.#changed();
    });
    this.#rows.set(name, () => {
      slider.value = String(this.values[name]);
      value.textContent = String(this.values[name]);
    });
    row.append(words, value, slider);
    return row;
  }

  #changed(): void {
    for (const show of this.#rows.values()) show();
    this.memory.set(KEPT, JSON.stringify(this.values));
    this.onChange();
  }
}

/** What this browser kept, each value only within its slider's range. */
function kept(memory: Memory): Partial<Tuning> {
  try {
    const stored = JSON.parse(memory.get(KEPT) ?? "{}") as Partial<Record<string, unknown>> | null;
    const fits = (name: keyof Tuning): boolean => {
      const value = stored?.[name];
      return typeof value === "number" && value >= SLIDERS[name].min && value <= SLIDERS[name].max;
    };
    return Object.fromEntries(NAMES.filter(fits).map((name) => [name, stored?.[name]])) as Partial<Tuning>;
  } catch {
    return {};
  }
}
