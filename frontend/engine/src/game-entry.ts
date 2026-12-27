/**
 * The button for the game itself in its bar: the platform's page says whether the
 * player may edit the running game or only view it, and opens its editor when
 * asked. Without word from it, as in an embed or for a player who is not
 * signed in, there is no such button. Headless; ui/main.ts shows it. The
 * page's side is frontend/src/features/play/components/RunningGame.tsx.
 */
export type GameEntry = "edit" | "view";

/** What a message from the page around the game names; null when it names none. */
export function gameEntry(data: unknown): GameEntry | null {
  if (typeof data !== "object" || data === null) return null;
  const message = data as { type?: unknown; entry?: unknown };
  if (message.type !== "cgl-game-entry") return null;
  return message.entry === "edit" || message.entry === "view" ? message.entry : null;
}
