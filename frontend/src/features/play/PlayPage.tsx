import { useState } from "react";
import { useMantineTheme } from "@mantine/core";
import { AppLayout, type AppLayoutProps } from "@/common/components/Layout";
import { PlayerFeedback, type FeedbackDoor } from "@/features/feedback";
import { RunningGame, type GameDoor } from "./components/RunningGame";
import { useGameAsksForFeedback, useGameAsksForItself, useGameNeedsRoom, useGameSpeaks } from "./hooks/useGameFrame";
import { PlaybackHost } from "./PlaybackHost";
import type { PlaybackTarget } from "./playback";

interface PlayPageProps extends Pick<AppLayoutProps, "navItems"> {
  target: PlaybackTarget;
  /** The signed-in player's header; none for a player who is not. */
  headerProps?: AppLayoutProps["headerProps"];
  signedIn: boolean;
}

/**
 * A play route's page: the game edge to edge under the top bar, which is
 * global navigation: what concerns the running game is in the game's own bar.
 * Guests get the header with logo, Contact and Language. The game fills the
 * screen, so the phone's tab bar stays away: it would cover the controls.
 */
export function PlayPage({ target, navItems, headerProps, signedIn }: PlayPageProps) {
  const theme = useMantineTheme();
  const sessionId = target.kind === "session" ? target.id : null;
  const gameNeedsRoom = useGameNeedsRoom(sessionId);
  const speaking = useGameSpeaks(sessionId);
  const [feedback, setFeedback] = useState<FeedbackDoor | null>(null);
  const [game, setGame] = useState<GameDoor | null>(null);

  useGameAsksForFeedback(feedback?.open);
  useGameAsksForItself(game?.open);

  return (
    <AppLayout
      variant="authenticated"
      background={theme.other.colors.bgPlay}
      darkMode={true}
      withContainer={false}
      hideHeader={gameNeedsRoom}
      navItems={signedIn ? navItems : []}
      headerProps={signedIn ? { ...headerProps, withoutTabBar: true } : { isSignedOut: true }}
    >
      <PlaybackHost target={target} held={!!feedback?.opened || !!game?.opened} entry={game?.entry ?? null} />
      {sessionId && (
        <PlayerFeedback
          key={`feedback-${sessionId}`}
          sessionId={sessionId}
          speaking={speaking}
          onChange={setFeedback}
        />
      )}
      {/* Not for players who are not signed in. */}
      {sessionId && signedIn && <RunningGame key={`game-${sessionId}`} sessionId={sessionId} onChange={setGame} />}
    </AppLayout>
  );
}
