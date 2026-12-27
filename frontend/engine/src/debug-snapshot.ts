/**
 * A debug snapshot: the session's transcript and log, stored on the server
 * for the site's operator with the player's consent, and a text on the
 * clipboard that names it (debug-info.ts). Whatever happens to the snapshot,
 * the player gets the text. Headless; ui/debug-snapshot.ts shows it.
 */

/** Longest wait for the server to store a snapshot; it may have to restore the session first. */
export const STORE_MS = 30_000;

/** What came of a press. */
export interface HandedOver {
  readonly text: string;
  /** Whether a snapshot was stored, which the text then names. */
  readonly stored: boolean;
  readonly copied: boolean;
}

/**
 * Stores a snapshot, if the player agreed to one, and copies the text. It
 * asks for the clipboard before it waits for the server: a browser copies
 * only right after a press.
 */
export async function handOver(
  /** Stores the snapshot and answers its id; null: the player agreed to none. */
  store: (() => Promise<string>) | null,
  describe: (snapshot: string | null) => string,
  copy: (text: Promise<string>) => Promise<boolean>,
): Promise<HandedOver> {
  const snapshot = store ? store().catch(() => null) : Promise.resolve(null);
  const text = snapshot.then(describe);
  const copied = await copy(text);
  return { text: await text, stored: (await snapshot) !== null, copied };
}

/** The part of the browser's clipboard it copies with. */
export type ClipboardWriter = Pick<Clipboard, "write" | "writeText">;

/**
 * Copies a text that is still to come, and says whether it did. A page
 * without clipboard access, such as one framed by another website, has none.
 */
export async function copyText(text: Promise<string>, clipboard: ClipboardWriter | undefined): Promise<boolean> {
  if (!clipboard) return false;
  try {
    const blob = text.then((words) => new Blob([words], { type: "text/plain" }));
    await clipboard.write([new ClipboardItem({ "text/plain": blob })]);
    return true;
  } catch {
    // A browser that takes no promise, or knows no ClipboardItem.
  }
  try {
    await clipboard.writeText(await text);
    return true;
  } catch {
    return false;
  }
}
