import { useState } from "react";
import { useAvatarHead, useCreateAvatar, useUpdateAvatar, type Avatar } from "@/api/hooks";
import { useHeadPreview } from "@/common/hooks/useHeadPreview";
import { useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import { translateErrorCode } from "@/common/lib/errorHelpers";
import { ErrorCodes, errorCodeOf } from "@/common/types/errorCodes";

/** The longest name the server takes, in characters. */
export const HEAD_NAME_MAX = 100;

/** A name from a file's: troll.ply is "Troll". */
function nameOf(file: File): string {
  const name = file.name.replace(/\.ply$/i, "").trim();
  return (name.charAt(0).toUpperCase() + name.slice(1)).slice(0, HEAD_NAME_MAX);
}

/**
 * An admin's form for a head, a new one or `avatar`: its name, its file with
 * a preview, and saving both. The head's picture is taken from the preview,
 * so a file that cannot be shown here cannot be saved here.
 */
export function useHeadForm(avatar: Avatar | null, onSaved: () => void) {
  const [name, setName] = useState(avatar?.name ?? "");
  const [chosen, setChosen] = useState<ArrayBuffer | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const stored = useAvatarHead(avatar ?? undefined);
  const create = useCreateAvatar();
  const update = useUpdateAvatar();

  const head = chosen ?? stored.data ?? null;
  const preview = useHeadPreview(head);
  const refused = !!chosen && preview.state === "refused";
  const renamed = name.trim() !== (avatar?.name ?? "");
  useUnsavedChanges(!!chosen || renamed);

  const choose = async (file: File | null) => {
    if (!file) return;
    setFailure(null);
    try {
      setChosen(await file.arrayBuffer());
      // A head without a name yet is called what its file is.
      setName((now) => (now.trim() ? now : nameOf(file)));
    } catch {
      setFailure(ErrorCodes.GENERIC);
    }
  };

  const save = async () => {
    setFailure(null);
    setSaving(true);
    try {
      const files = chosen ? { head: chosen, picture: await preview.picture() } : undefined;
      if (avatar) await update.mutateAsync({ id: avatar.id, name: name.trim(), files });
      else if (files) await create.mutateAsync({ name: name.trim(), ...files });
      onSaved();
    } catch (error) {
      setFailure(errorCodeOf(error));
    } finally {
      setSaving(false);
    }
  };

  const errorCode = refused ? ErrorCodes.NOT_A_HEAD : (failure ?? (stored.error ? errorCodeOf(stored.error) : null));
  return {
    name,
    setName: (next: string) => setName(next.slice(0, HEAD_NAME_MAX)),
    choose,
    hasHead: !!head,
    preview,
    /** The head is there but cannot be shown in this browser. */
    unseen: !!head && preview.state === "unavailable",
    maySave: !!name.trim() && (chosen ? preview.state === "ready" : !!avatar && renamed),
    save,
    saving,
    /** Why something failed, translated. */
    error: errorCode === null ? null : translateErrorCode(errorCode).message,
  };
}
