/**
 * Edits to stored settings, as plain data: what the user changed, beside what
 * the server stores. A draft ends once the stored value equals it, so a later
 * change by someone else shows instead of looking like the user's own.
 */

interface DraftEntry<T> {
  value: T;
  /** Saved: the stored value it replaces, shown until the new one arrives. */
  replaces?: { value: T };
}

export type SettingsDraft<F> = { [K in keyof F]?: DraftEntry<F[K]> };

/** Settings are plain values and lists of them. */
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

const keysOf = <F extends object>(o: { [K in keyof F]?: unknown }) => Object.keys(o) as (keyof F)[];

/** The draft without what has ended; the same object if nothing has. */
export function settleDraft<F extends object>(draft: SettingsDraft<F>, stored: F): SettingsDraft<F> {
  const open = keysOf<F>(draft).filter((key) => {
    const entry = draft[key]!;
    if (same(entry.value, stored[key])) return false;
    return !entry.replaces || same(entry.replaces.value, stored[key]);
  });
  if (open.length === keysOf<F>(draft).length) return draft;
  return pick(draft, open);
}

/** The value to show for a setting. */
export function draftValue<F extends object, K extends keyof F>(draft: SettingsDraft<F>, stored: F, key: K): F[K] {
  const entry = draft[key];
  return entry ? entry.value : stored[key];
}

/** The settings with an edit not saved yet. */
export function unsavedKeys<F extends object>(draft: SettingsDraft<F>): (keyof F)[] {
  return keysOf<F>(draft).filter((key) => !draft[key]!.replaces);
}

/** What a save sends: the edited values as the server stores them, where they differ from what it has. */
export function draftChanges<F extends object>(
  draft: SettingsDraft<F>,
  stored: F,
  normalize: <K extends keyof F>(key: K, value: F[K]) => F[K],
): Partial<F> {
  const changes: Partial<F> = {};
  for (const key of unsavedKeys(draft)) {
    const value = normalize(key, draft[key]!.value);
    if (!same(value, stored[key])) changes[key] = value;
  }
  return changes;
}

/** The draft holding `values`. */
export function draftOf<F extends object>(values: Partial<F>): SettingsDraft<F> {
  const draft: SettingsDraft<F> = {};
  for (const key of keysOf<F>(values)) draft[key] = { value: values[key]! };
  return draft;
}

/** The draft after `saved` was stored over `replaced`; what was edited since stays an edit. */
export function markSaved<F extends object>(
  draft: SettingsDraft<F>,
  saved: Partial<F>,
  replaced: F,
): SettingsDraft<F> {
  const next = { ...draft };
  for (const key of keysOf<F>(saved)) {
    const entry = next[key];
    if (entry && same(entry.value, saved[key])) {
      next[key] = { value: entry.value, replaces: { value: replaced[key] } };
    }
  }
  return next;
}

/** The draft without these settings. */
export function dropKeys<F extends object>(draft: SettingsDraft<F>, keys: (keyof F)[]): SettingsDraft<F> {
  return pick(draft, keysOf<F>(draft).filter((key) => !keys.includes(key)));
}

function pick<F extends object>(draft: SettingsDraft<F>, keys: (keyof F)[]): SettingsDraft<F> {
  const next: SettingsDraft<F> = {};
  for (const key of keys) next[key] = draft[key];
  return next;
}
