import { useEffect } from "react";
import { GameViewerModals } from "@/features/games/components";
import { useRunningGame } from "../hooks/useRunningGame";

/** What the page around a session needs of its game: what the player may do with it, whether it is open, and how to open it. */
export interface GameDoor {
  entry: "edit" | "view";
  opened: boolean;
  open: () => void;
}

interface RunningGameProps {
  sessionId: string;
  /** Hears the door to the game; null while it is not known. */
  onChange: (door: GameDoor | null) => void;
}

/**
 * A running session's game in the editor over it, opened from the game's own
 * bar. The editor behaves as from the games list (editable where the player
 * may, otherwise to look at with "Make my copy"); where it can save, it says
 * that changes only reach new sessions. Closing it returns to the game.
 */
export function RunningGame({ sessionId, onChange }: RunningGameProps) {
  const { viewer, entry, opened, open } = useRunningGame(sessionId);

  useEffect(() => {
    onChange(entry && { entry, opened, open });
  }, [entry, opened, open, onChange]);
  useEffect(() => () => onChange(null), [onChange]);

  return <GameViewerModals viewer={viewer} fromSession />;
}
