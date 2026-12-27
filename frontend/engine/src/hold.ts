/**
 * The platform's page holds the game while something of its own lies over it,
 * such as a feedback form or the editor: a live conversation is let go meanwhile and picked
 * up afterwards. Headless; ui/hold.ts listens for it. The page's side is
 * frontend/src/features/play/hooks/useTellGame.ts.
 */

/** Whether a message from the page around the game holds it or lets it go; null when it says neither. */
export function heldBy(data: unknown): boolean | null {
  if (typeof data !== "object" || data === null) return null;
  const message = data as { type?: unknown; held?: unknown };
  return message.type === "cgl-hold" && typeof message.held === "boolean" ? message.held : null;
}
