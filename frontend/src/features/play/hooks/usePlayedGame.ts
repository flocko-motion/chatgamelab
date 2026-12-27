import { gameCoverUrl, shareCoverUrl, useGame, useShareInfo } from "@/api/hooks";
import type { MadeBy } from "@/api/types";
import type { PlaybackTarget } from "../playback";

/** The game a play route is about to play, as its panel shows it. */
export interface PlayedGame {
  readonly id: string;
  readonly name: string;
  readonly description?: string;
  readonly genre: string;
  readonly madeBy?: MadeBy;
  /** Where its cover is; null while it has none. */
  readonly cover: string | null;
  /** The player may adapt its prompts before it starts; never through a share link. */
  readonly mayPresetPrompts: boolean;
}

/**
 * The game behind a play route, for every way into it: by its id, or by a
 * share link, which needs no sign-in. Null while it loads, where the player
 * may not see it, and for a session, which opens without a panel. Waits
 * while auth is loading.
 */
export function usePlayedGame(target: PlaybackTarget, ready: boolean): PlayedGame | null {
  const token = target.kind === "share" ? target.id : undefined;
  const { data: game } = useGame(ready && target.kind === "game" ? target.id : undefined);
  const { data: info } = useShareInfo(ready ? token : undefined);
  if (game) {
    const { id, name, description, genre, madeBy, mayPresetPrompts } = game;
    return { id, name, description, genre, madeBy, mayPresetPrompts, cover: gameCoverUrl(game) };
  }
  if (token && info) {
    const { gameId: id, name, description, genre, madeBy } = info;
    return { id, name, description, genre, madeBy, mayPresetPrompts: false, cover: shareCoverUrl(token, info) };
  }
  return null;
}
