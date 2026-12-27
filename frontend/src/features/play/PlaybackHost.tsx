import { useRef } from "react";
import { useNavigate } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useAuth } from "@/providers/AuthProvider";
import { useBranding } from "@/providers/branding";
import { AdvancedLaunchPanel } from "./components/AdvancedLaunchPanel";
import { LaunchPanel } from "./components/LaunchPanel";
import { useLeaveGame } from "./hooks/useGameFrame";
import { usePlaybackLaunch } from "./hooks/usePlaybackLaunch";
import { usePlayedGame } from "./hooks/usePlayedGame";
import { useGameEntry, useGameHold } from "./hooks/useTellGame";
import { playbackURL, type PlaybackTarget } from "./playback";

interface PlaybackHostProps {
  target: PlaybackTarget;
  /** Something of the page lies over the game: it takes no input, and a live conversation waits. */
  held: boolean;
  /** What the player may do with the game itself, for its own bar; null for nothing. */
  entry: "edit" | "view" | null;
}

/**
 * Every play route: the platform's launch panel until the session is had
 * (usePlaybackLaunch), then the playback-engine playing it in an iframe.
 */
export function PlaybackHost({ target, held, entry }: PlaybackHostProps) {
  const { i18n } = useTranslation();
  const branding = useBranding();
  const navigate = useNavigate();
  const { isLoading, isAuthenticated } = useAuth();
  const launch = usePlaybackLaunch(target, i18n.language, !isLoading);
  const game = usePlayedGame(target, !isLoading);
  const { view } = launch;
  const leave = () => navigate({ to: "/games" });
  useLeaveGame(leave);
  const frame = useRef<HTMLIFrameElement>(null);
  useGameHold(frame, held);
  useGameEntry(frame, entry);

  if (view.kind === "playing") {
    return (
      <iframe
        key={view.id}
        ref={frame}
        inert={held}
        src={playbackURL(view.id, i18n.language, isAuthenticated)}
        title={branding.siteName}
        allow="microphone; autoplay; clipboard-write; fullscreen"
        style={{ flex: 1, width: "100%", border: 0, display: "block" }}
      />
    );
  }

  const back = isAuthenticated ? leave : undefined;
  if (view.kind === "advanced") {
    return <AdvancedLaunchPanel game={view.game} onStart={launch.startWithPrompts} onBack={back} />;
  }

  return (
    <LaunchPanel
      view={view}
      game={game}
      onContinue={launch.continueSession}
      onStartAnew={launch.startAnew}
      onTryAgain={launch.tryAgain}
      onPlay={launch.play}
      onChangePrompts={() => navigate({ to: "/games/$gameId/play/advanced", params: { gameId: target.id } })}
      onBack={back}
    />
  );
}
