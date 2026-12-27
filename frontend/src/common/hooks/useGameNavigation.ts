import { useCallback } from "react";
import { useNavigate } from "@tanstack/react-router";
import type { Game } from "@/api/types";

/**
 * Playing a game from a list or tile: always to its play page, whose panel
 * asks what there is to ask (start, continue or start anew).
 */
export function useGameNavigation() {
  const navigate = useNavigate();
  const playGame = useCallback(
    (game: Pick<Game, "id">) => {
      if (game.id) navigate({ to: "/games/$gameId/play", params: { gameId: game.id } });
    },
    [navigate],
  );
  return { playGame };
}
