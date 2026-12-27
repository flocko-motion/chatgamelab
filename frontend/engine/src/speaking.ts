/**
 * Whether the game is speaking to the player, for the page around it, which
 * keeps its feedback form back until the narrator is done. Headless; the page
 * tells it through ui/embed.ts.
 */
import { narration, type PlaybackEngineState } from "./state.js";

/** How long a game has to be silent to count as done: speech arrives in pieces, with gaps. */
const QUIET_MS = 1000;

/**
 * Whether a reply is on its way to being spoken or can be heard now. Only a
 * game played in turns that reads its replies aloud has such an end to wait
 * for; a live conversation has none.
 */
export function speaks(state: PlaybackEngineState, sounding: boolean): boolean {
  if (narration(state) !== true) return false;
  return sounding || Object.values(state.phases).includes("working");
}

/** Reports each change: speaking at once, silence once it has lasted. */
export class Speaking {
  #told = false;
  #quiet: ReturnType<typeof setTimeout> | null = null;

  constructor(private readonly report: (speaking: boolean) => void) {}

  set(speaking: boolean): void {
    if (speaking) {
      if (this.#quiet !== null) clearTimeout(this.#quiet);
      this.#quiet = null;
      this.#tell(true);
    } else if (this.#told) {
      this.#quiet ??= setTimeout(() => {
        this.#quiet = null;
        this.#tell(false);
      }, QUIET_MS);
    }
  }

  #tell(speaking: boolean): void {
    if (speaking === this.#told) return;
    this.#told = speaking;
    this.report(speaking);
  }
}
