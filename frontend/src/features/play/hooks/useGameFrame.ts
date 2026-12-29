import { useEffect, useState } from "react";
import { useMediaQuery } from "@mantine/hooks";

/**
 * A phone held sideways: a low, wide touch screen. The playback-engine slims
 * its own bars by the same condition (frontend/engine/src/ui/low.css).
 */
const LOW_SCREEN = "(min-width: 35rem) and (max-height: 30rem) and (pointer: coarse)";

/** What a game's page says to the web app around it (its ui/embed.ts). */
type GameMessage =
  | { type: "cgl-picture"; open: boolean }
  | { type: "cgl-speaking"; speaking: boolean }
  | { type: "cgl-leave" | "cgl-feedback" | "cgl-game" };

const HEARD: readonly GameMessage["type"][] = ["cgl-picture", "cgl-speaking", "cgl-leave", "cgl-feedback", "cgl-game"];

/** Hears the game's page, on this origin and in a frame of this window. */
function useGameMessages(onMessage: (message: GameMessage) => void): void {
  useEffect(() => {
    const listen = (event: MessageEvent) => {
      if (event.origin !== window.location.origin) return;
      const from = event.source as Window | null;
      if (!from || from === window || from.parent !== window) return;
      const type = (event.data as { type?: unknown } | null)?.type;
      if (HEARD.some((heard) => heard === type)) onMessage(event.data as GameMessage);
    };
    window.addEventListener("message", listen);
    return () => window.removeEventListener("message", listen);
  }, [onMessage]);
}

/**
 * Whether the running game needs the room of the web app's top bar: always on
 * a phone held sideways, and on any screen while a picture is enlarged. Null
 * for a page that plays no session.
 */
export function useGameNeedsRoom(sessionId: string | null): boolean {
  const low = useMediaQuery(LOW_SCREEN) ?? false;
  const [enlarged, setEnlarged] = useState(false);
  useGameMessages((message) => {
    if (message.type === "cgl-picture") setEnlarged(message.open);
  });
  // A game's page that goes away takes its picture along without a word, so
  // every session, the same one opened again too, starts with the bar and
  // without the whole screen, which the game asked for this page.
  useEffect(
    () => () => {
      setEnlarged(false);
      if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    },
    [sessionId],
  );
  return sessionId !== null && (low || enlarged);
}

/** Whether the game's narrator is speaking; never in a live conversation. */
export function useGameSpeaks(sessionId: string | null): boolean {
  const [speaking, setSpeaking] = useState(false);
  useGameMessages((message) => {
    if (message.type === "cgl-speaking") setSpeaking(message.speaking);
  });
  // A game's page that goes away falls silent without a word.
  useEffect(() => () => setSpeaking(false), [sessionId]);
  return speaking;
}

/** Leaves the game when its own back arrow is pressed. */
export function useLeaveGame(leave: () => void): void {
  useGameMessages((message) => {
    if (message.type === "cgl-leave") leave();
  });
}

/** Opens the feedback form when the game's own button asks for it. */
export function useGameAsksForFeedback(open: (() => void) | undefined): void {
  useGameMessages((message) => {
    if (message.type === "cgl-feedback") open?.();
  });
}

/** Opens the game in the editor when the game's own button asks for it. */
export function useGameAsksForItself(open: (() => void) | undefined): void {
  useGameMessages((message) => {
    if (message.type === "cgl-game") open?.();
  });
}
