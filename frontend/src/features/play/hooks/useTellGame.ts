import { useEffect, type RefObject } from "react";

/**
 * Tells the game in the playback-engine's frame something, and again whenever
 * it changes or the frame says that it can hear (`cgl-ready`), as the game may
 * still load; null says nothing. Keep the message's identity while it stays
 * the same.
 */
function useTellGame(frame: RefObject<HTMLIFrameElement | null>, message: object | null): void {
  useEffect(() => {
    if (!message) return;
    const tell = () => frame.current?.contentWindow?.postMessage(message, window.location.origin);
    tell();
    const onMessage = (event: MessageEvent) => {
      if (event.origin !== window.location.origin || event.source !== frame.current?.contentWindow) return;
      if ((event.data as { type?: unknown } | null)?.type === "cgl-ready") tell();
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, [frame, message]);
}

const HOLD = { type: "cgl-hold", held: true };
const LET_GO = { type: "cgl-hold", held: false };

/**
 * Holds the game while something of the page lies over it: a live
 * conversation is let go meanwhile and picked up after. The game's side is
 * frontend/engine/src/hold.ts.
 */
export function useGameHold(frame: RefObject<HTMLIFrameElement | null>, held: boolean): void {
  useTellGame(frame, held ? HOLD : LET_GO);
}

const ENTRIES = {
  edit: { type: "cgl-game-entry", entry: "edit" },
  view: { type: "cgl-game-entry", entry: "view" },
};

/**
 * Gives the game's own bar its button to edit or view the game. The game's
 * side is frontend/engine/src/game-entry.ts.
 */
export function useGameEntry(frame: RefObject<HTMLIFrameElement | null>, entry: "edit" | "view" | null): void {
  useTellGame(frame, entry && ENTRIES[entry]);
}
