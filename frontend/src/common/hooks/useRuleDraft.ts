import { useState } from "react";

/**
 * A youth-protection rule being edited: the saved one until something
 * changes, then a draft that only save() stores. A save that fails keeps the
 * draft; the app says why.
 */
export function useRuleDraft(saved: string, onSave: (rule: string) => Promise<unknown>) {
  const [draft, setDraft] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const value = draft ?? saved;

  const save = async () => {
    setSaving(true);
    // Trimmed, as the server stores it, so the draft ends once that comes back.
    const rule = value.trim();
    setDraft(rule);
    try {
      await onSave(rule);
    } catch {
      // The draft stays, to try again.
    } finally {
      setSaving(false);
    }
  };

  return { value, change: setDraft, changed: value !== saved, save, discard: () => setDraft(null), saving };
}
