import { avatarPictureUrl, useAvatarHead, useAvatars, useGameAvatars, usePickGameAvatar } from "@/api/hooks";
import { useHeadPreview } from "@/common/hooks/useHeadPreview";
import { translateErrorCode } from "@/common/lib/errorHelpers";
import { errorCodeOf } from "@/common/types/errorCodes";

/** The character whose head the editor sets: the voice slot of an Encounter's character. */
export const HEAD_CHARACTER = "character";

/**
 * The editor's head of a game's live character: the site's heads to choose
 * from, the one the game uses with its preview, and why something failed. A
 * choice is saved at once.
 */
export function useGameHead(gameId: string) {
  const avatars = useAvatars();
  const used = useGameAvatars(gameId);
  const pick = usePickGameAvatar(gameId, HEAD_CHARACTER);

  // While a choice is being saved, it already shows.
  const usedId = pick.isPending ? pick.variables : (used.data?.[HEAD_CHARACTER] ?? null);
  const chosen = avatars.data?.find((a) => a.id === usedId);
  const file = useAvatarHead(chosen);
  const preview = useHeadPreview(file.data ?? null);

  const failure = pick.error ?? avatars.error ?? used.error ?? file.error;
  return {
    loading: avatars.isPending || used.isPending,
    /** Which heads there are and which the game uses is known. */
    known: !!avatars.data && !!used.data,
    choices: (avatars.data ?? []).map((a) => ({ id: a.id, name: a.name, picture: avatarPictureUrl(a) })),
    /** The ID of the head the game uses; null for none. */
    chosen: chosen?.id ?? null,
    choose: (id: string | null) => {
      if (id !== (chosen?.id ?? null)) pick.mutate(id);
    },
    saving: pick.isPending,
    preview,
    /** The game's head is there but cannot be shown here. */
    unseen: !!file.data && (preview.state === "refused" || preview.state === "unavailable"),
    /** Why something failed, translated. */
    error: failure ? translateErrorCode(errorCodeOf(failure)).message : null,
  };
}
