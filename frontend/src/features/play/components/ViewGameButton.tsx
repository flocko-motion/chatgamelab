import { IconEye } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useSessionGame } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { TopBarButton } from "@components/buttons";
import { GameViewerModals } from "@/features/games/components";
import { useGameViewer } from "@/features/games/hooks/useGameViewer";

/**
 * "View game" in the top bar above a running session: opens the session's
 * game in the editor over the game, which plays on underneath. The editor
 * behaves as from the games list (editable where the player may, otherwise
 * to look at with "Make my copy"); where it can save, it says that changes
 * only reach new sessions. Closing it returns to the game.
 */
export function ViewGameButton({ sessionId }: { sessionId: string }) {
  const { t } = useTranslation("common");
  const { backendUser } = useAuth();
  const gameId = useSessionGame(sessionId);
  const viewer = useGameViewer({ workshopId: backendUser?.role?.workshop?.id });
  if (!gameId) return null;
  const open = () => viewer.open(gameId);

  return (
    <>
      <TopBarButton icon={(size) => <IconEye size={size} />} label={t("viewGame")} onClick={open} />
      <GameViewerModals viewer={viewer} fromSession />
    </>
  );
}
