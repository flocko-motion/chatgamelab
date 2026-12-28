import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type AvatarResp } from "../generated/api.gen";
import { clientFetch, type ApiError } from "../generated/connection.gen";
import { queryKeys } from "../queryKeys";

/** One of the site's heads. */
export type Avatar = AvatarResp;

/** Where a head's picture is; the URL names its version, so a new one is never served from the cache. */
export function avatarPictureUrl(avatar: Pick<Avatar, "id" | "modifiedAt">): string {
  return `/api/avatars/${avatar.id}/picture?v=${encodeURIComponent(avatar.modifiedAt)}`;
}

/** The site's heads, by name. Its errors are the caller's to show. */
export function useAvatars() {
  return useQuery<Avatar[], ApiError>({
    queryKey: queryKeys.avatars,
    queryFn: () => api.getApiAvatars().then((r) => r.data.avatars),
  });
}

/** A head's file; nothing is fetched without a head. Its errors are the caller's to show. */
export function useAvatarHead(avatar: Pick<Avatar, "id" | "modifiedAt"> | undefined) {
  return useQuery<ArrayBuffer, ApiError>({
    queryKey: queryKeys.avatarHead(avatar?.id ?? "", avatar?.modifiedAt ?? ""),
    queryFn: async ({ signal }) => {
      const version = encodeURIComponent(avatar!.modifiedAt);
      return (await clientFetch(`/api/avatars/${avatar!.id}/head?v=${version}`, { signal })).arrayBuffer();
    },
    enabled: !!avatar,
    staleTime: Infinity, // a version never changes
  });
}

/** A head's file and its picture, as they are uploaded. */
export interface AvatarFiles {
  head: ArrayBuffer;
  picture: Blob;
}

/** The files as JSON carries them, in base64; the generated type calls that a Blob. */
async function encoded({ head, picture }: AvatarFiles): Promise<{ head: Blob; picture: Blob }> {
  const [h, p] = await Promise.all([base64(new Blob([head])), base64(picture)]);
  return { head: h as unknown as Blob, picture: p as unknown as Blob };
}

function base64(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve((reader.result as string).split(",")[1] ?? "");
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
}

/** Gives the site a head. The server refuses a file that is none (not_a_head). Its errors are the caller's to show. */
export function useCreateAvatar() {
  const queryClient = useQueryClient();
  return useMutation<Avatar, ApiError, AvatarFiles & { name: string }>({
    mutationFn: async ({ name, ...files }) =>
      api.postApiAvatars({ name, ...(await encoded(files)) }).then((r) => r.data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.avatars }),
  });
}

/** Renames a head, or replaces it in every game that uses it. Its errors are the caller's to show. */
export function useUpdateAvatar() {
  const queryClient = useQueryClient();
  return useMutation<Avatar, ApiError, { id: string; name: string; files?: AvatarFiles }>({
    mutationFn: async ({ id, name, files }) =>
      api.patchApiAvatarsId(id, { name, ...(files && (await encoded(files))) }).then((r) => r.data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.avatars }),
  });
}

/** Deletes a head; the games that used it have none afterwards. Its errors are the caller's to show. */
export function useDeleteAvatar() {
  const queryClient = useQueryClient();
  return useMutation<void, ApiError, string>({
    mutationFn: async (id) => {
      await api.deleteApiAvatarsId(id);
    },
    onSuccess: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.avatars }),
        queryClient.invalidateQueries({ queryKey: queryKeys.gameAvatars }),
      ]),
  });
}

/** Which head each character of a game uses, by the head's ID. Its errors are the caller's to show. */
export function useGameAvatars(gameId: string) {
  return useQuery<Record<string, string>, ApiError>({
    queryKey: queryKeys.gameAvatarsOf(gameId),
    queryFn: () => api.getApiGamesIdAvatars(gameId).then((r) => r.data.avatars),
  });
}

/** Gives a game's character one of the site's heads, or none with null. Its errors are the caller's to show. */
export function usePickGameAvatar(gameId: string, character: string) {
  const queryClient = useQueryClient();
  return useMutation<Record<string, string>, ApiError, string | null>({
    mutationFn: (avatarId) =>
      (avatarId === null
        ? api.deleteApiGamesIdAvatarsCharacter(gameId, character)
        : api.putApiGamesIdAvatarsCharacter(gameId, character, { avatarId })
      ).then((r) => r.data.avatars),
    onSuccess: (avatars) => {
      queryClient.setQueryData(queryKeys.gameAvatarsOf(gameId), avatars);
      return queryClient.invalidateQueries({ queryKey: queryKeys.avatars }); // how many games use each
    },
  });
}
