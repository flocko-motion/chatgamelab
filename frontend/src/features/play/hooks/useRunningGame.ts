import { useCallback } from "react";
import { useGame, useSessionGame } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { useGameViewer } from "@/features/games/hooks/useGameViewer";

/** The game a signed-in player's session plays, and the editor to open it in. */
export function useRunningGame(sessionId: string) {
  const { backendUser } = useAuth();
  const gameId = useSessionGame(sessionId);
  const { data: game } = useGame(gameId);
  const viewer = useGameViewer({ workshopId: backendUser?.role?.workshop?.id });
  const { open: view } = viewer;

  const open = useCallback(() => {
    if (gameId) view(gameId);
  }, [gameId, view]);
  const mayEdit = game && (game.mayEditCard || game.mayEditContent || game.mayEditSettings);
  const entry: "edit" | "view" | null = !game ? null : mayEdit ? "edit" : "view";

  return {
    viewer,
    entry,
    opened: viewer.viewModal.opened || viewer.copyModal.opened || viewer.sponsorModal.opened,
    open,
  };
}
