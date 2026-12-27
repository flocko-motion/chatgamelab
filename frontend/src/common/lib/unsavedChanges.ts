/**
 * What on the page leaving would lose: changes that need their Save button
 * pressed or could not be saved, and saves still running. Leaving waits for
 * the saves, then asks while changes are left.
 */

/** A save that takes longer is left behind; should it fail, the error dialog says so. */
const WAIT_MS = 5000;

const marks = new Set<symbol>();
const saves = new Set<Promise<boolean>>();
const listeners = new Set<() => void>();
const notify = () => listeners.forEach((listener) => listener());
let holds = 0;

/** Marks unsaved changes; returns what takes the mark back. */
export function markUnsaved(): () => void {
  const mark = Symbol();
  marks.add(mark);
  notify();
  return () => {
    if (marks.delete(mark)) notify();
  };
}

/** Has leaving wait for a save; it resolves with whether it worked. */
export function trackSave(save: Promise<boolean>) {
  saves.add(save);
  notify();
  void save.finally(() => {
    saves.delete(save);
    notify();
  });
}

/** Whether leaving now would lose something, or might. */
export const mayLoseChanges = () => marks.size > 0 || saves.size > 0;

/** Waits for the running saves; whether changes are left that leaving would lose. */
export async function changesLeft(): Promise<boolean> {
  const running = Promise.all(saves).then((worked) => worked.every(Boolean));
  const timeout = new Promise<boolean>((resolve) => setTimeout(() => resolve(true), WAIT_MS));
  const allWorked = await Promise.race([running, timeout]);
  return !allWorked || marks.size > 0;
}

/** The user gave the changes up: leaving asks no second time. */
export function giveUpUnsaved() {
  marks.clear();
  notify();
}

/**
 * While a dialog is open above, what is below stays: one Escape reaches every
 * open dialog, and only the top one means it. Returns the release, which
 * takes effect once that key press is through.
 */
export function holdLeave(): () => void {
  holds++;
  return () => setTimeout(() => holds--, 0);
}

export const isLeaveHeld = () => holds > 0;

export function subscribeUnsaved(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
