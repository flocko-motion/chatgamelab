import { GameEditor } from "./editor/GameEditor";
import { SponsorGameModal } from "./SponsorGameModal";
import type { GameViewer } from "../hooks/useGameViewer";

/**
 * A viewed game's modals (useGameViewer): its editor, the editor of the copy
 * made from it, and sponsoring. fromSession: opened over a running session
 * of the game, so where the editor can save it says that changes only reach
 * new sessions.
 */
export function GameViewerModals({ viewer, fromSession }: { viewer: GameViewer; fromSession?: boolean }) {
  return (
    <>
      <GameEditor
        gameId={viewer.viewModal.gameId}
        opened={viewer.viewModal.opened}
        onClose={viewer.viewModal.close}
        isOwner={viewer.viewModal.isOwner}
        isOthersWorkshopGame={viewer.viewModal.isOthersWorkshopGame}
        onSponsor={viewer.viewModal.onSponsor}
        onCopy={viewer.viewModal.copy}
        showShareSection
        workshopId={viewer.viewModal.workshopId}
        fromSession={fromSession}
      />
      <GameEditor
        opened={viewer.copyModal.opened}
        onClose={viewer.copyModal.close}
        onCreate={viewer.copyModal.submit}
        createLoading={viewer.copyModal.loading}
        initialData={viewer.copyModal.initialData}
        saveAsOwn
        fromSession={fromSession}
      />
      <SponsorGameModal
        game={viewer.sponsorModal.game}
        opened={viewer.sponsorModal.opened}
        onClose={viewer.sponsorModal.close}
      />
    </>
  );
}
