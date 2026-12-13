import { useCallback, useState } from "react";
import { notifications } from "@mantine/notifications";
import { useTranslation } from "react-i18next";
import { useCreateGame, useFetchGame, useGame } from "@/api/hooks";
import type { CreateGameReq, GameView } from "@/api/types";
import { useAuth } from "@/providers/AuthProvider";
import type { CreateGameFormData } from "../types";
import { gameToFormData } from "../lib";

export interface UseGameViewerOptions {
  /** Open this game on mount (a /games/<id> link). */
  initialGameId?: string;
  /** Called whenever the viewed game is closed. */
  onClose?: () => void;
  /**
   * The workshop the game is looked at in, if any: the editor's share
   * section works for it, its games are marked as the workshop's, and
   * sponsoring is not offered there (the workshop's key plays).
   */
  workshopId?: string;
  /**
   * Where a saved copy goes. Without it the editor goes on with the copy as
   * the caller's own game.
   */
  onCopied?: (game: GameView) => void;
}

/**
 * One game in the editor, as the games list and a running session open it:
 * to change where the caller may, to look at otherwise, with a copy of their
 * own a button away. Making the copy opens it in the editor; saving it makes
 * it the caller's. Sponsoring opens from the editor's sharing page. The
 * server's flags on the game say what the caller may do.
 */
export function useGameViewer({ initialGameId, onClose, workshopId, onCopied }: UseGameViewerOptions = {}) {
  const { t } = useTranslation("common");
  const { backendUser } = useAuth();
  const fetchGame = useFetchGame();
  const createGame = useCreateGame();
  const [viewingId, setViewingId] = useState<string | null>(initialGameId ?? null);
  const [copying, setCopying] = useState<Partial<CreateGameFormData> | null>(null);
  const [sponsoring, setSponsoring] = useState<GameView | null>(null);
  const { data: game } = useGame(viewingId ?? undefined);

  // Facts, for presentation (the admin warning, the delete page), never rights.
  const isOwner = !!game && !!backendUser?.id && game.creatorId === backendUser.id;
  const isOthersWorkshopGame = !!game && !isOwner && !!workshopId && game.workshopId === workshopId;

  const open = useCallback((gameId: string) => setViewingId(gameId), []);

  const close = () => {
    setViewingId(null);
    onClose?.();
  };

  /** Copies the game being looked at, loaded with all the caller may read of it. */
  const copy = async () => {
    if (!viewingId) return;
    const full = await fetchGame(viewingId);
    setViewingId(null);
    setCopying(gameToFormData(full));
  };

  const submitCopy = async (request: CreateGameReq) => {
    try {
      const copied = await createGame.mutateAsync(request);
      setCopying(null);
      notifications.show({ message: t("games.editModal.savedAsOwn"), color: "green" });
      if (onCopied) onCopied(copied);
      else if (copied.id) setViewingId(copied.id);
      return copied;
    } catch {
      // shown by the mutation's error handler
      return undefined;
    }
  };

  return {
    open,
    viewModal: {
      gameId: viewingId,
      opened: !!viewingId,
      close,
      isOwner,
      isOthersWorkshopGame,
      copy: () => void copy(),
      // Sponsoring sets the game's key: a settings change.
      onSponsor: game?.mayEditSettings && !workshopId ? () => setSponsoring(game) : undefined,
      workshopId,
    },
    copyModal: {
      opened: !!copying,
      initialData: copying,
      close: () => {
        setCopying(null);
        onClose?.();
      },
      submit: submitCopy,
      loading: createGame.isPending,
    },
    sponsorModal: {
      game: sponsoring,
      opened: !!sponsoring,
      close: () => setSponsoring(null),
    },
  };
}

export type GameViewer = ReturnType<typeof useGameViewer>;
