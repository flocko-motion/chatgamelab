import { api } from "../generated/api.gen";
import { useCallback, useMemo } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { handleApiError } from "@/config/queryClient";
import { queryKeys } from "../queryKeys";
import type {
  SessionDeletedResp,
  SessionView,
} from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";

// User Sessions hooks (last played)
export interface UseUserSessionsParams {
  search?: string;
  sortBy?: "game" | "model" | "lastPlayed";
}

function userSessionsQuery(params?: UseUserSessionsParams) {
  const { search, sortBy } = params || {};
  return {
    queryKey: [...queryKeys.userSessions, { search, sortBy }],
    queryFn: () =>
      api.getApiSessions({ search, sortBy })
        .then((response) => response.data),
  };
}

export function useUserSessions(params?: UseUserSessionsParams) {
  return useQuery<SessionView[], ApiError>(userSessionsQuery(params));
}

/**
 * The game one of the caller's sessions plays: from their sessions, read
 * afresh on mount and listed newest activity first, so the session played
 * now is among them. Undefined while they load, and for a session that is
 * not theirs.
 */
export function useSessionGame(sessionId: string): string | undefined {
  const { data: sessions } = useQuery<SessionView[], ApiError>({
    ...userSessionsQuery(),
    refetchOnMount: "always",
  });
  return sessions?.find((session) => session.id === sessionId)?.gameId;
}

/**
 * Reads the caller's latest session of a game, if they have one, fresh on
 * every call: starting anew replaces it. It asks for the game's own sessions,
 * as the caller's list holds only their most recent. Throws as the generated
 * client does.
 */
export function useFetchGameSession() {
  const queryClient = useQueryClient();
  return useCallback(
    async (gameId: string): Promise<SessionView | undefined> => {
      const sessions = await queryClient.fetchQuery<SessionView[]>({
        queryKey: queryKeys.gameSessionsForGame(gameId),
        queryFn: () => api.getApiGamesIdSessions(gameId).then((response) => response.data),
        staleTime: 0,
      });
      return sessions[0];
    },
    [queryClient],
  );
}

// Hook to get a map of gameId -> session for quick lookup
export function useGameSessionMap() {
  const { data: sessions, isLoading, error } = useUserSessions();

  const sessionMap = useMemo(() => {
    if (!sessions) return new Map<string, SessionView>();
    const map = new Map<string, SessionView>();
    for (const session of sessions) {
      if (session.gameId) {
        map.set(session.gameId, session);
      }
    }
    return map;
  }, [sessions]);

  return { sessionMap, isLoading, error };
}

export function useDeleteSession() {
  const queryClient = useQueryClient();

  return useMutation<SessionDeletedResp, ApiError, string>({
    mutationFn: (id) =>
      api.deleteApiSessionsId(id).then((response) => response.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.userSessions });
      queryClient.invalidateQueries({ queryKey: queryKeys.gameSessions });
    },
    onError: handleApiError,
  });
}
