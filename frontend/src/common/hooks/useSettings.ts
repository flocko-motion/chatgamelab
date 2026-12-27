import { useEffect, useRef, useState } from "react";
import { handleApiError } from "@/api/client";
import { translateError } from "@/common/lib/errorHelpers";
import {
  draftChanges,
  draftOf,
  draftValue,
  dropKeys,
  markSaved,
  settleDraft,
  unsavedKeys,
  type SettingsDraft,
} from "@/common/lib/settingsDraft";
import { trackSave } from "@/common/lib/unsavedChanges";
import { useUnsavedChanges } from "./useUnsavedChanges";

/** How long "Saved" shows; its animation in SettingField.module.css runs as long. */
const SAVED_MS = 900;

/**
 * When a setting is stored (docs/rules/settings-save.md): a text on leaving
 * the field, a switch or select at once, one where a slip has consequences
 * with its own Save button.
 */
export type SavesOn = "leave" | "pick" | "button";

export type SettingState = "stored" | "unsaved" | "saving" | "saved" | "failed";

interface SettingsOptions<F> {
  /** The values as the server has them. */
  stored: F;
  /**
   * Sends what changed. Rejecting shows the reason at the field; resolving
   * with false says that nothing was saved after all.
   */
  onSave: (changes: Partial<F>) => Promise<unknown>;
  savesOn: SavesOn;
  /** A value as the server stores it (trimmed, …). */
  normalize?: <K extends keyof F>(key: K, value: F[K]) => F[K];
  /** Why a value cannot be saved, if so. */
  check?: (key: keyof F, value: F[keyof F]) => string | undefined;
}

/**
 * Settings being edited, saved together: what is unsaved, being saved, saved
 * and failed, per setting. A failed text is kept, to try again; a failed pick
 * goes back to what is stored.
 */
export function useSettings<F extends object>({
  stored,
  onSave,
  savesOn,
  normalize = (_, value) => value,
  check,
}: SettingsOptions<F>) {
  const [ownDraft, setDraft] = useState<SettingsDraft<F>>({});
  const [errors, setErrors] = useState<{ [K in keyof F]?: string }>({});
  const [phase, setPhase] = useState<{ at: "saving" | "saved"; keys: (keyof F)[] } | null>(null);
  const mounted = useRef(true);
  /** Picked while a save runs: sent after it. */
  const nextPick = useRef<Partial<F> | null>(null);

  // Ended for good, not just hidden: see settleDraft. A pick made during a
  // save may equal the value that save is replacing, so it waits for the end.
  const draft = phase?.at === "saving" ? ownDraft : settleDraft(ownDraft, stored);
  if (draft !== ownDraft) setDraft(draft);

  const changes = draftChanges(draft, stored, normalize);
  const changedKeys = Object.keys(changes) as (keyof F)[];
  const unsaved = changedKeys.length > 0;
  const saving = phase?.at === "saving";

  const problemsIn = (values: Partial<F>) => {
    const problems: { [K in keyof F]?: string } = {};
    for (const key of Object.keys(values) as (keyof F)[]) {
      const problem = check?.(key, values[key]!);
      if (problem) problems[key] = problem;
    }
    return problems;
  };
  const isEmpty = (problems: object) => !Object.values(problems).some(Boolean);

  /** Whether the changes can be saved; says at the fields what is wrong. */
  const validate = () => {
    const problems = problemsIn(changes);
    setErrors(problems);
    return isEmpty(problems);
  };

  /** Sends the values, then picks made meanwhile; whether the last one worked. */
  const send = async (first: Partial<F>): Promise<boolean> => {
    let values = first;
    for (;;) {
      const keys = Object.keys(values) as (keyof F)[];
      const sent = values;
      let worked = true;
      let saved = true;
      try {
        saved = (await onSave(values)) !== false;
      } catch (error) {
        worked = false;
        if (mounted.current) {
          const reason = translateError(error).message;
          setErrors(Object.fromEntries(keys.map((key) => [key, reason])) as { [K in keyof F]?: string });
        } else {
          // Left meanwhile: no field is there to say it.
          handleApiError(error as Error);
        }
      }
      if (nextPick.current) {
        values = nextPick.current;
        nextPick.current = null;
        setErrors({});
        continue;
      }
      if (worked && saved) setDraft((now) => markSaved(now, sent, stored));
      else if (worked || savesOn === "pick") setDraft((now) => dropKeys(now, keys));
      setPhase(worked && saved ? { at: "saved", keys } : null);
      return worked;
    }
  };

  const store = async (from: SettingsDraft<F>) => {
    if (saving) return;
    const values = draftChanges(from, stored, normalize);
    const keys = Object.keys(values) as (keyof F)[];
    setDraft((now) => ({ ...dropKeys(now, unsavedKeys(from)), ...draftOf(values) }));
    const problems = problemsIn(values);
    setErrors(problems);
    if (keys.length === 0 || !isEmpty(problems)) return;

    setPhase({ at: "saving", keys });
    const save = send(values);
    // A failed pick loses no text; a text would be lost with its field.
    if (savesOn !== "pick") trackSave(save);
    await save;
  };

  useEffect(() => {
    if (phase?.at !== "saved") return;
    const timer = setTimeout(() => setPhase(null), SAVED_MS);
    return () => clearTimeout(timer);
  }, [phase]);

  // A text that saves itself needs the user only when it cannot be saved.
  const stuck = !isEmpty(errors) || !isEmpty(problemsIn(changes));
  useUnsavedChanges(unsaved && !saving && (savesOn === "button" || (savesOn === "leave" && stuck)));

  // Leaving without leaving the field first (the browser's Back) saves it too.
  const saveOnUnmount = useRef(() => {});
  useEffect(() => {
    saveOnUnmount.current = () => {
      if (savesOn === "leave" && unsaved && !stuck) void store(draft);
    };
  });
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      saveOnUnmount.current();
    };
  }, []);

  const stateOf = (key: keyof F): SettingState => {
    if (errors[key]) return "failed";
    if (phase?.at === "saving" && phase.keys.includes(key)) return "saving";
    if (changedKeys.includes(key)) return "unsaved";
    if (phase?.at === "saved" && phase.keys.includes(key)) return "saved";
    return "stored";
  };

  /** One setting, for a SettingField or a SettingChoice. */
  const field = <K extends keyof F>(key: K) => ({
    value: draftValue(draft, stored, key),
    state: stateOf(key),
    error: errors[key],
    unsaved: changedKeys.includes(key),
    saving,
    savesOn,
    change: (value: F[K]) => {
      setDraft((now) => ({ ...now, [key]: { value } }));
      setErrors((now) => ({ ...now, [key]: undefined }));
    },
    /** Sets a value and saves it at once; during a save, right after it. */
    pick: async (value: F[K]) => {
      if (saving) {
        nextPick.current = { [key]: value } as unknown as Partial<F>;
        setDraft((now) => ({ ...now, [key]: { value } }));
        return;
      }
      await store({ ...draft, [key]: { value } });
    },
    save: () => store(draft),
    /** The user left the field: a text that saves itself is saved, an edit that changes nothing ends. */
    leave: () => {
      if (savesOn === "leave") void store(draft);
      else if (!saving && !changedKeys.includes(key)) setDraft((now) => dropKeys(now, [key]));
    },
    discard: () => {
      setDraft((now) => dropKeys(now, [key]));
      setErrors((now) => ({ ...now, [key]: undefined }));
    },
    validate,
  });

  return {
    field,
    unsaved,
    saving,
    save: () => store(draft),
    discard: () => {
      setDraft((now) => dropKeys(now, unsavedKeys(now)));
      setErrors({});
    },
  };
}

export interface Setting<T> {
  value: T;
  state: SettingState;
  error: string | undefined;
  unsaved: boolean;
  saving: boolean;
  savesOn: SavesOn;
  change: (value: T) => void;
  pick: (value: T) => Promise<void>;
  save: () => Promise<void>;
  leave: () => void;
  discard: () => void;
  validate: () => boolean;
}

interface SettingOptions<T> {
  stored: T;
  onSave: (value: T) => Promise<unknown>;
  savesOn: SavesOn;
  normalize?: (value: T) => T;
  check?: (value: T) => string | undefined;
}

/** One setting being edited, saved on its own. */
export function useSetting<T>({ stored, onSave, savesOn, normalize, check }: SettingOptions<T>): Setting<T> {
  const settings = useSettings<{ value: T }>({
    stored: { value: stored },
    onSave: (changes) => onSave(changes.value as T),
    savesOn,
    normalize: normalize && ((_, value) => normalize(value)),
    check: check && ((_, value) => check(value)),
  });
  return settings.field("value");
}
