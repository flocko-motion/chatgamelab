import { avatarPictureUrl, useAvatars, useDeleteAvatar, type Avatar } from "@/api/hooks";
import { translateErrorCode } from "@/common/lib/errorHelpers";
import { errorCodeOf } from "@/common/types/errorCodes";

const messageOf = (error: unknown) => (error ? translateErrorCode(errorCodeOf(error)).message : null);

/** The site's heads as an admin keeps them, and deleting one. */
export function useHeads() {
  const avatars = useAvatars();
  const deletion = useDeleteAvatar();
  return {
    loading: avatars.isPending,
    heads: (avatars.data ?? []).map((a) => ({ ...a, picture: avatarPictureUrl(a) })),
    empty: avatars.data?.length === 0,
    error: messageOf(avatars.error),
    remove: (head: Avatar, done: () => void) => deletion.mutate(head.id, { onSuccess: done }),
    removing: deletion.isPending,
    removeError: messageOf(deletion.error),
    forgetRemoval: deletion.reset,
  };
}
