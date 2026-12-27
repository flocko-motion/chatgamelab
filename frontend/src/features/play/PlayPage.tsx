import { useState } from "react";
import { Group, useMantineTheme } from "@mantine/core";
import { IconMessageCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { AppLayout, type AppLayoutProps } from "@/common/components/Layout";
import { TopBarButton } from "@components/buttons";
import { PlayerFeedback, type FeedbackDoor } from "@/features/feedback";
import { ViewGameButton } from "./components/ViewGameButton";
import { useGameNeedsRoom } from "./hooks/useGameFrame";
import { PlaybackHost } from "./PlaybackHost";
import type { PlaybackTarget } from "./playback";

interface PlayPageProps extends Pick<AppLayoutProps, "navItems"> {
  target: PlaybackTarget;
  /** The signed-in player's header; none for a player who is not. */
  headerProps?: AppLayoutProps["headerProps"];
  signedIn: boolean;
}

/**
 * A play route's page: the game edge to edge under the top bar, which holds a
 * running session's own actions. Guests get the header with logo, Contact and
 * Language. The game fills the screen, so the phone's tab bar stays away: it
 * would cover the controls.
 */
export function PlayPage({ target, navItems, headerProps, signedIn }: PlayPageProps) {
  const { t } = useTranslation("common");
  const theme = useMantineTheme();
  const sessionId = target.kind === "session" ? target.id : null;
  const gameNeedsRoom = useGameNeedsRoom(sessionId);
  const [feedback, setFeedback] = useState<FeedbackDoor | null>(null);

  const actions = sessionId && (
    <Group gap="xs" wrap="nowrap">
      {feedback && (
        <TopBarButton
          icon={(size) => <IconMessageCircle size={size} />}
          label={t("feedback.player.button")}
          onClick={feedback.open}
        />
      )}
      {/* A running session's game, to look at or edit; not for players who are not signed in. */}
      {signedIn && <ViewGameButton sessionId={sessionId} />}
    </Group>
  );

  return (
    <AppLayout
      variant="authenticated"
      background={theme.other.colors.bgPlay}
      darkMode={true}
      withContainer={false}
      hideHeader={gameNeedsRoom}
      navItems={signedIn ? navItems : []}
      headerProps={{
        ...(signedIn ? { ...headerProps, withoutTabBar: true } : { isSignedOut: true }),
        pageAction: actions || undefined,
      }}
    >
      <PlaybackHost target={target} held={!!feedback?.opened} />
      {sessionId && <PlayerFeedback key={sessionId} sessionId={sessionId} onChange={setFeedback} />}
    </AppLayout>
  );
}
