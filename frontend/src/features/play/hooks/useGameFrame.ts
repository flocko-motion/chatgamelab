import { useEffect, useState } from "react";
import { useMediaQuery } from "@mantine/hooks";

/**
 * A phone held sideways: a low, wide touch screen. The playback-engine slims
 * its own bars by the same condition (frontend/engine/src/ui/low.css).
 */
const LOW_SCREEN = "(min-width: 35rem) and (max-height: 30rem) and (pointer: coarse)";

/** What a game's page says to the web app around it (its ui/embed.ts). */
type GameMessage = { type: "cgl-picture"; open: boolean } | { type: "cgl-leave" };

/** Hears the game's page, on this origin and in a frame of this window. */
function useGameMessages(onMessage: (message: GameMessage) => void): void {
  useEffect(() => {
    const listen = (event: MessageEvent) => {
      if (event.origin !== window.location.origin) return;
      const from = event.source as Window | null;
      if (!from || from === window || from.parent !== window) return;
      const type = (event.data as { type?: unknown } | null)?.type;
      if (type === "cgl-picture" || type === "cgl-leave") onMessage(event.data as GameMessage);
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
  // The session whose picture is open, so another one starts with the bar.
  const [enlarged, setEnlarged] = useState<string | null>(null);
  useGameMessages((message) => {
    if (message.type === "cgl-picture") setEnlarged(message.open ? sessionId : null);
  });
  return sessionId !== null && (low || enlarged === sessionId);
}

/** Leaves the game when its own back arrow is pressed. */
export function useLeaveGame(leave: () => void): void {
  useGameMessages((message) => {
    if (message.type === "cgl-leave") leave();
  });
}
