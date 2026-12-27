import { useCallback } from "react";
import { useGameSessionMap } from "@/api/hooks";
import type { Game } from "@/api/types";

export interface GameSessionState {
  hasSession: boolean;
}

/**
 * Shared hook for looking up a game's active session from the session map.
 * Used by the game lists (GamesTable).
 */
export function useGameSessionState() {
  const { sessionMap, isLoading: sessionsLoading } = useGameSessionMap();

  const getSessionState = useCallback(
    (game: Pick<Game, "id">): GameSessionState => {
      if (!game.id) return { hasSession: false };
      return { hasSession: sessionMap.has(game.id) };
    },
    [sessionMap],
  );

  return { sessionMap, sessionsLoading, getSessionState };
}
