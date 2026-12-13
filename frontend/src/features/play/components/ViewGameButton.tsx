import { Box } from "@mantine/core";
import { IconEye } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useSessionGame } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { GenericButtonWithText, GenericIconButton } from "@components/buttons";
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
      {/* Text and icon from a tablet up; on a phone, where the bar is narrow, the icon. */}
      <Box visibleFrom="sm">
        <GenericButtonWithText icon={<IconEye size={16} />} variant="default" size="sm" onClick={open}>
          {t("viewGame")}
        </GenericButtonWithText>
      </Box>
      <Box hiddenFrom="sm">
        <GenericIconButton icon={<IconEye size={20} />} variant="default" onClick={open} aria-label={t("viewGame")} />
      </Box>

      <GameViewerModals viewer={viewer} fromSession />
    </>
  );
}
