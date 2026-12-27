import { Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { PlayGameButton } from "@components/buttons";
import { UnplayableNote } from "@components/UnplayableNote";
import type { GameView } from "@/api/types";
import { heldBack, unplayable } from "@/common/lib/playability";

interface GamePlayButtonProps {
  game: Pick<GameView, "playability">;
  /** The caller has a session of the game: the button says Continue. */
  hasSession: boolean;
  onPlay: () => void;
}

/**
 * A game list's one way to play: Play, or Continue for a game in progress. A
 * game the caller cannot start says why; the button is off unless their
 * session can still go on.
 */
export function GamePlayButton({ game, hasSession, onPlay }: GamePlayButtonProps) {
  const { t } = useTranslation("common");
  const problem = unplayable(game);
  return (
    <Stack gap={4}>
      <PlayGameButton disabled={!!heldBack(game, hasSession)} onClick={onPlay} size="xs" style={{ width: "100%" }}>
        {hasSession ? t("play.launch.continue") : t("allGames.play")}
      </PlayGameButton>
      {problem && <UnplayableNote problem={problem} />}
    </Stack>
  );
}
