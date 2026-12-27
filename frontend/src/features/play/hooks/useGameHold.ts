import { useCallback, useEffect, useRef } from "react";

/**
 * Holds the game in the playback-engine's frame while something of the page
 * lies over it: a live conversation is let go meanwhile and picked up after.
 * The frame says when it can hear (`cgl-ready`), as a form may open while the
 * game still loads. The game's side is frontend/engine/src/hold.ts.
 */
export function useGameHold(held: boolean) {
  const frame = useRef<HTMLIFrameElement>(null);

  const tell = useCallback(() => {
    frame.current?.contentWindow?.postMessage({ type: "cgl-hold", held }, window.location.origin);
  }, [held]);

  useEffect(() => {
    tell();
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin || event.source !== frame.current?.contentWindow) return;
      if ((event.data as { type?: unknown } | null)?.type === "cgl-ready") tell();
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [tell]);

  return frame;
}
