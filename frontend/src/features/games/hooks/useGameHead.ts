import { useState } from "react";
import { useGameAvatar, useRemoveGameAvatar, useSetGameAvatar } from "@/api/hooks";
import { useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import { translateErrorCode } from "@/common/lib/errorHelpers";
import { ErrorCodes, errorCodeOf } from "@/common/types/errorCodes";
import { useHeadPreview } from "./useHeadPreview";

/** The character whose head the editor sets: the voice slot of an Encounter's character. */
export const HEAD_CHARACTER = "character";

/**
 * The editor's head of a game's live character: the one the game has, a file
 * chosen to become it, the preview of either, and why something failed. A
 * chosen file stays in the browser until it is confirmed.
 */
export function useGameHead(gameId: string) {
  const stored = useGameAvatar(gameId, HEAD_CHARACTER);
  const upload = useSetGameAvatar(gameId, HEAD_CHARACTER);
  const removal = useRemoveGameAvatar(gameId, HEAD_CHARACTER);
  const [chosen, setChosen] = useState<ArrayBuffer | null>(null);
  const [unreadable, setUnreadable] = useState(false);

  const head = chosen ?? stored.data ?? null;
  const preview = useHeadPreview(head);

  const cannotShow = preview.state === "refused" || preview.state === "unavailable";
  // What the preview or the server found the chosen file to be.
  const uploadCode = upload.error && errorCodeOf(upload.error);
  const noHead = !!chosen && (preview.state === "refused" || uploadCode === ErrorCodes.NOT_A_HEAD);
  useUnsavedChanges(!!chosen && !noHead);

  const forget = () => {
    setChosen(null);
    setUnreadable(false);
    upload.reset();
    removal.reset();
  };

  const choose = async (file: File | null) => {
    if (!file) return;
    forget();
    try {
      setChosen(await file.arrayBuffer());
    } catch {
      setUnreadable(true);
    }
  };

  let errorCode: string | null = null;
  if (noHead) errorCode = ErrorCodes.NOT_A_HEAD;
  else if (unreadable) errorCode = ErrorCodes.GENERIC;
  else if (upload.error || removal.error) errorCode = errorCodeOf(upload.error ?? removal.error);
  else if (stored.error && !chosen) errorCode = errorCodeOf(stored.error);

  return {
    loading: stored.isPending && !chosen,
    /** The game has a head; when it could not be read, it may have one. */
    hasHead: !!stored.data || stored.isError,
    /** Whether the game has a head could not be found out. */
    unknown: stored.isError && !stored.data,
    /** There is a head for the preview, the chosen or the game's: its place stays, shown or not. */
    present: !!head,
    showing: !!head && !noHead && !cannotShow,
    /** There is one, but it cannot be shown here. */
    unseen: !!head && !noHead && cannotShow,
    setPlace: preview.setPlace,
    previewReady: preview.state === "ready",
    talk: preview.talk,
    /** A file is chosen and not yet the game's head. */
    choosing: !!chosen,
    mayUse: !!chosen && !noHead && preview.state !== "loading",
    choose,
    cancel: forget,
    use: () => {
      if (chosen) upload.mutate(chosen, { onSuccess: () => setChosen(null) });
    },
    using: upload.isPending,
    remove: () => {
      forget();
      removal.mutate();
    },
    removing: removal.isPending,
    /** Why something failed, translated. */
    error: errorCode === null ? null : translateErrorCode(errorCode).message,
  };
}
