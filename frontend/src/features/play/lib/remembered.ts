/**
 * The choices this browser keeps between games, so the player doesn't press
 * the same button in every game: whether replies are read aloud, and
 * push-to-talk. Short-term memory, not preferences kept for good. The
 * playback-engine, on the same origin, reads and writes the same keys
 * (`frontend/engine/src/ui/main.ts`).
 */
const KEYS = { sound: "cgl.sound", pushToTalk: "cgl.pushToTalk" } as const;

export type RememberedChoice = keyof typeof KEYS;

/** The kept choice, or undefined where this browser keeps none (or keeps nothing at all). */
export function remembered(choice: RememberedChoice): boolean | undefined {
  try {
    const kept = localStorage.getItem(KEYS[choice]);
    return kept === "1" ? true : kept === "0" ? false : undefined;
  } catch {
    return undefined;
  }
}

/** Keeps a choice; a browser that keeps nothing just forgets it. */
export function remember(choice: RememberedChoice, on: boolean): void {
  try {
    localStorage.setItem(KEYS[choice], on ? "1" : "0");
  } catch {
    // Storage refused: the next game starts from the default.
  }
}

/**
 * `?ptt=1` or `?ptt=0` on the page's address sets push-to-talk, so a room of
 * devices can be prepared by their links; it wins over what was kept.
 */
export function rememberLinkChoices(search: string): void {
  const ptt = new URLSearchParams(search).get("ptt");
  if (ptt === "1" || ptt === "0") remember("pushToTalk", ptt === "1");
}
