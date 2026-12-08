/**
 * The lines that pass while a game gets ready, so the wait looks like work
 * being done. Each genre has its own set: a world being built, a character
 * getting ready to talk, two getting ready to argue.
 */
import { waitingKeys, waitingLine, type WaitingSet } from "../texts.js";

/** How long a line stays, in milliseconds. */
export const LINE_MS = 2800;

/** The set for a genre, by the name its wiring has; none for a genre without one. */
export function waitingSet(genre: string | undefined): WaitingSet | null {
  if (!genre) return null;
  if (genre === "npc-duo" || genre.startsWith("discussion")) return "discussion";
  if (genre.startsWith("npc")) return "npc";
  if (genre.startsWith("adventure")) return "adventure";
  return null;
}

/** The keys in an order of chance; `random` is replaceable for tests. */
export function shuffled(keys: readonly string[], random: () => number = Math.random): string[] {
  const out = [...keys];
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [out[i], out[j]] = [out[j]!, out[i]!];
  }
  return out;
}

/**
 * Says one line of a set at a time and moves on to the next after a while,
 * through all of them in shuffled order before any comes again. It asks for a
 * redraw on each move; it runs only while somebody asks for a line.
 */
export class WaitingLines {
  #set: WaitingSet | null = null;
  #order: string[] = [];
  #index = 0;
  #timer: ReturnType<typeof setInterval> | null = null;

  constructor(private readonly onMove: () => void) {}

  /** The line to show now; asking keeps the lines passing. */
  current(set: WaitingSet): string {
    if (set !== this.#set) {
      this.#set = set;
      this.#order = shuffled(waitingKeys(set));
      this.#index = 0;
    }
    this.#timer ??= setInterval(() => this.#move(), LINE_MS);
    // Looked up each time, so a language that arrives mid-wait is used at once.
    return waitingLine(set, this.#order[this.#index] ?? "");
  }

  /** Stops passing; the next ask starts over with a fresh order. */
  stop(): void {
    if (this.#timer !== null) clearInterval(this.#timer);
    this.#timer = null;
    this.#set = null;
  }

  #move(): void {
    this.#index++;
    if (this.#index >= this.#order.length && this.#set) {
      // A new round, not starting with the line just shown.
      const last = this.#order.at(-1);
      this.#order = shuffled(waitingKeys(this.#set));
      if (this.#order[0] === last) this.#order.push(this.#order.shift()!);
      this.#index = 0;
    }
    this.onMove();
  }
}
