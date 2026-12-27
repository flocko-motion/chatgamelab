import { useCallback } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../generated/api.gen";
import { ApiError } from "../generated/connection.gen";
import { queryKeys } from "../queryKeys";
import type {
  CreateRequest,
  GuestGameInfoResp,
  Mode,
  PlayOptionsResp,
  TextChange,
  TextLength,
  TextStyle,
  Wish,
} from "../generated/api.gen";

/** What the player wishes for a new session, each part optional: the server fits it to the limits. */
export interface StartWishes {
  /** Live or rounds, for a game that plays both. */
  readonly mode?: Mode;
  /** The key share to pay, by its offer's ID. */
  readonly offer?: string;
  /** The tier, images and sound. */
  readonly wish?: Wish;
  /** The text length and style the player changed; kept for their next games. */
  readonly text?: TextChoice;
}

/** A change of text length and style: "" ends the player's choice, a missing one leaves it as it is. */
export interface TextChoice {
  readonly length?: TextLength | "";
  readonly style?: TextStyle | "";
}

/** What a new session plays: a game, or a share link by its token. */
export type PlayTarget = { readonly game: string } | { readonly share: string };

/** A session to create: a game's, its prompts adapted where prompts says, or a share link's. */
export type NewSession = StartWishes &
  ({ readonly game: string; readonly prompts?: Record<string, string> } | { readonly share: string });

/** The query for what may be picked before a new session of a target starts, fresh each time. */
function playOptionsQuery(target: PlayTarget) {
  return {
    queryKey: queryKeys.playOptions(target),
    queryFn: () =>
      ("game" in target ? api.getApiGamesIdPlayOptions(target.game) : api.getApiPlayTokenOptions(target.share)).then(
        (r) => r.data,
      ),
    staleTime: 0,
  };
}

/** The query for what a share link offers. */
function shareInfoQuery(token: string) {
  return {
    queryKey: queryKeys.shareInfo(token),
    queryFn: () => api.getApiPlayTokenInfo(token).then((r) => r.data),
  };
}

const ONCE_PREFIX = "cgl.once.";

/**
 * Creates an engine session, which replaces the player's earlier sessions
 * of the game. Its one-time key is kept for this tab until the session
 * exists, so a reload while creating answers the same session rather than
 * starting a second; a refusal lets the key go, so trying again is a new
 * intent. Throws as the generated client does.
 */
export function useCreateSession() {
  const queryClient = useQueryClient();
  return useMutation<string, unknown, { what: NewSession; language: string }>({
    mutationFn: async ({ what, language }) => {
      const slot =
        ONCE_PREFIX +
        ("game" in what ? `game:${what.game}` : `share:${what.share}`);
      const once = tabStorage.get(slot) ?? randomKey();
      tabStorage.set(slot, once);
      try {
        const wishes = { mode: what.mode, offer: what.offer, wish: what.wish, text: what.text as TextChange };
        const request: CreateRequest =
          "game" in what
            ? { game: what.game, promptOverride: what.prompts, language, once, ...wishes }
            : { share: what.share, language, once, ...wishes };
        const { data } = await api.postApiEngineSessions(request);
        tabStorage.remove(slot);
        return data.id;
      } catch (thrown) {
        // Answered with a refusal: the next try is a new intent.
        if (thrown instanceof ApiError) tabStorage.remove(slot);
        throw thrown;
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.userSessions });
      queryClient.invalidateQueries({ queryKey: queryKeys.gameSessions });
      queryClient.invalidateQueries({ queryKey: queryKeys.games });
    },
  });
}

/**
 * Opens an engine session: the engine restores it if it is not running,
 * and refuses if the caller may not play it now. Throws as the generated
 * client does.
 */
export function useOpenSession() {
  return useMutation<string, unknown, string>({
    mutationFn: async (id) => {
      await api.getApiEngineSessionsIdTopology(id);
      return id;
    },
  });
}

/**
 * Reads what a share link offers now (its game, plays left, whether a new
 * session can start), fresh on every call: plays are used up by others.
 */
export function useFetchShareInfo() {
  const queryClient = useQueryClient();
  return useCallback(
    (token: string) =>
      queryClient.fetchQuery<GuestGameInfoResp>({ ...shareInfoQuery(token), staleTime: 0 }),
    [queryClient],
  );
}

/** What a share link offers, as a query, for showing the game it plays. */
export function useShareInfo(token: string | undefined) {
  return useQuery<GuestGameInfoResp>({ ...shareInfoQuery(token ?? ""), enabled: !!token });
}

/**
 * Where the cover of a share link's game is, or null while it has none: the
 * link opens it, without signing in.
 */
export function shareCoverUrl(token: string, info: Pick<GuestGameInfoResp, "coverAt">): string | null {
  if (!info.coverAt) return null;
  return `/api/play/${encodeURIComponent(token)}/cover?v=${encodeURIComponent(info.coverAt)}`;
}

/**
 * Reads what the player may pick before a new session of a game or a share
 * link starts: the keys that can pay, the default first, and the text length
 * and style, their own and what holds without. Fresh on every
 * call, as keys and limits change. Throws as the generated client does,
 * with the refusal a start would answer.
 */
export function useFetchPlayOptions() {
  const queryClient = useQueryClient();
  return useCallback((target: PlayTarget) => queryClient.fetchQuery<PlayOptionsResp>(playOptionsQuery(target)), [queryClient]);
}

/** What the caller may pick before starting a game, as a query, for the advanced settings. */
export function useGamePlayOptions(game: string) {
  return useQuery<PlayOptionsResp>(playOptionsQuery({ game }));
}

function randomKey(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

/** This tab's storage, which a private window or a blocked site may refuse: then nothing is kept. */
const tabStorage = {
  get(key: string): string | null {
    try {
      return sessionStorage.getItem(key);
    } catch {
      return null;
    }
  },
  set(key: string, value: string): void {
    try {
      sessionStorage.setItem(key, value);
    } catch {
      // Kept nowhere: a reload mid-creation may start a second session.
    }
  },
  remove(key: string): void {
    try {
      sessionStorage.removeItem(key);
    } catch {
      // Nothing kept, nothing to remove.
    }
  },
};
