import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigate } from "@tanstack/react-router";
import {
  useCreateSession,
  useFetchGame,
  useFetchGameSession,
  useFetchPlayOptions,
  useFetchShareInfo,
  useOpenSession,
  type NewSession,
  type PlayTarget,
  type StartWishes,
} from "@/api/hooks";
import type { PlayOptionsResp } from "@/api/types";
import {
  blocksContinue,
  problemFromError,
  unplayable,
  type Problem,
} from "@/common/lib/playability";
import { openGameSound } from "../lib/gameSound";
import { rememberLinkChoices } from "../lib/remembered";
import { shareSessions } from "../lib/shareSessions";
import type { PlaybackTarget } from "../playback";

/** What a play route shows while the platform comes to a session, and once it has one. */
export type LaunchView =
  | { readonly kind: "working"; readonly text: "starting" | "opening" }
  /** The starter adapts the game's prompts before the session starts. */
  | { readonly kind: "advanced"; readonly game: string }
  /**
   * A new game is ready to start: Play starts it with the defaults, the
   * details adjust them. The keys that can pay come first to last, the
   * default first.
   */
  | {
      readonly kind: "ready";
      readonly what: PlayTarget;
      readonly options: PlayOptionsResp;
    }
  | {
      readonly kind: "refused";
      readonly problem: Problem | "offline";
      readonly when: "start" | "open";
    }
  | {
      readonly kind: "resumable";
      readonly id: string;
      /** The session was opened to offer it; continuing does not open it again. */
      readonly opened: boolean;
      /** Whether a new session can start: a share link may have no plays left. */
      readonly startAnew: boolean;
      /** Whether starting anew counts against the link's plays. */
      readonly usesPlay: boolean;
    }
  | { readonly kind: "playing"; readonly id: string };

/** Refusals trying again may get past: the server or the provider was away. */
export const RETRYABLE: ReadonlyArray<Problem | "offline"> = ["offline", "unreachable", "failed"];

/** Refusals that say a remembered session is gone for good, so a share link forgets it. */
const GONE: ReadonlyArray<Problem> = ["unknown", "denied", "stale"];

/**
 * Comes to a session for a play route, on the platform: a game or a share
 * link gets the start panel, then a new session, which the address then
 * names; a session is opened before the playback-engine shows it, so a
 * refusal is the platform's to say. A game the player has a session of
 * offers to continue it or start anew; where it cannot start anew, it goes
 * straight on. A share link's guest is offered to continue the
 * session this browser played through the link: continuing takes no play,
 * so it works without plays left; starting anew is offered only while there
 * are. Waits while auth is loading.
 */
export function usePlaybackLaunch(
  target: PlaybackTarget,
  language: string,
  ready: boolean,
) {
  const navigate = useNavigate();
  // A link's own choices (`?ptt=`) are kept once, before the start panel reads them.
  useState(() => rememberLinkChoices(window.location.search));
  // A game started with advanced settings waits for its prompts.
  const advanced = target.kind === "game" && !!target.advanced;
  const { mutateAsync: create } = useCreateSession();
  const { mutateAsync: open } = useOpenSession();
  const fetchShareInfo = useFetchShareInfo();
  const fetchPlayOptions = useFetchPlayOptions();
  const fetchGameSession = useFetchGameSession();
  const fetchGame = useFetchGame();
  // Bumped to run the launch again, as Try again does.
  const [attempt, setAttempt] = useState(0);
  // What the launch came to, for the target and attempt it ran for; until
  // then the panel says it is under way.
  const key = `${target.kind}:${target.id}:${advanced}:${attempt}`;
  const [shown, setShown] = useState<{ key: string; view: LaunchView } | null>(
    null,
  );
  const view: LaunchView =
    shown?.key === key
      ? shown.view
      : {
          kind: "working",
          text: target.kind === "game" ? "starting" : "opening",
        };
  // An answer that comes once the page shows another target is dropped.
  const current = useRef(key);
  useEffect(() => {
    current.current = key;
  }, [key]);
  const setView = useCallback(
    (next: LaunchView) => {
      if (current.current === key) setShown({ key, view: next });
    },
    [key],
  );

  /**
   * Goes to a session: the address names it, so a reload reopens it. One the
   * web app already has open (created or opened just now) is not opened again.
   */
  const toSession = useCallback(
    (id: string, opened: boolean) => {
      if (opened) justOpened.add(id);
      navigate({
        to: "/sessions/$sessionId",
        params: { sessionId: id },
        replace: true,
      });
    },
    [navigate],
  );

  /**
   * Creates a session and goes to it; for a share link it is remembered for
   * its token. Answers the refusal to show, or null once on the way.
   */
  const start = useCallback(
    async (what: NewSession): Promise<LaunchView | null> => {
      try {
        const id = await create({ what, language });
        if ("share" in what) shareSessions.remember(what.share, id);
        toSession(id, true);
        return null;
      } catch (thrown) {
        return { kind: "refused", problem: await problemFromError(thrown), when: "start" };
      }
    },
    [create, language, toSession],
  );

  /** The start panel for a new game, with the keys that can pay; or why it cannot start. */
  const toStart = useCallback(
    async (what: PlayTarget): Promise<LaunchView> => {
      try {
        return { kind: "ready", what, options: await fetchPlayOptions(what) };
      } catch (thrown) {
        return { kind: "refused", problem: await problemFromError(thrown), when: "start" };
      }
    },
    [fetchPlayOptions],
  );

  useEffect(() => {
    if (!ready) return;
    let cancelled = false;
    const show = (next: LaunchView | null) => {
      if (next && !cancelled) setView(next);
    };
    /** Opens a session: its id, or why not. */
    const opening = async (id: string): Promise<Problem | "offline" | null> => {
      try {
        await open(id);
        return null;
      } catch (thrown) {
        return problemFromError(thrown);
      }
    };

    async function launchSession(id: string): Promise<void> {
      if (justOpened.delete(id)) {
        show({ kind: "playing", id });
        return;
      }
      const refused = await opening(id);
      show(
        refused
          ? { kind: "refused", problem: refused, when: "open" }
          : { kind: "playing", id },
      );
    }

    async function launchGame(id: string): Promise<void> {
      const [next, session] = await Promise.all([
        toStart({ game: id }),
        fetchGameSession(id).catch(async (thrown): Promise<LaunchView> => ({
          // Not known is not none: a new game would replace a session unasked.
          kind: "refused",
          problem: await problemFromError(thrown),
          when: "start",
        })),
        // The panel shows the game: read by now, it comes up whole.
        fetchGame(id).catch(() => undefined),
      ]);
      if (cancelled) return;
      if (!session) {
        show(next);
      } else if ("kind" in session) {
        show(next.kind === "refused" ? next : session);
      } else if (next.kind !== "refused") {
        show({ kind: "resumable", id: session.id, opened: false, startAnew: true, usesPlay: false });
      } else if (next.problem === "offline" || RETRYABLE.includes(next.problem) || blocksContinue(next.problem)) {
        show(next);
      } else {
        toSession(session.id, false);
      }
    }

    async function launchShare(token: string): Promise<void> {
      let info;
      try {
        info = await fetchShareInfo(token);
      } catch (thrown) {
        // A token that opens nothing is not found: the link is not (any more) playable.
        show({
          kind: "refused",
          problem: thrown instanceof Response ? "denied" : "offline",
          when: "start",
        });
        return;
      }
      if (cancelled) return;
      const startRefused = unplayable(info);
      const remembered = shareSessions.get(token);
      if (remembered) {
        const refused = await opening(remembered);
        if (cancelled) return;
        if (!refused) {
          show({
            kind: "resumable",
            id: remembered,
            opened: true,
            startAnew: !startRefused,
            usesPlay: info.remaining != null,
          });
          return;
        }
        if (!GONE.includes(refused as Problem)) {
          // Away for now (paused, unreachable, …): the session is still theirs.
          show({ kind: "refused", problem: refused, when: "open" });
          return;
        }
        shareSessions.forget(token);
      }
      if (startRefused) {
        show({ kind: "refused", problem: startRefused, when: "start" });
        return;
      }
      show(await toStart({ share: token }));
    }

    switch (target.kind) {
      case "game":
        // With advanced settings, the session starts once the prompts are set.
        if (advanced) show({ kind: "advanced", game: target.id });
        else void launchGame(target.id);
        break;
      case "session":
        void launchSession(target.id);
        break;
      case "share":
        void launchShare(target.id);
        break;
    }
    return () => {
      cancelled = true;
    };
  }, [
    target.kind,
    target.id,
    advanced,
    ready,
    attempt,
    toStart,
    open,
    fetchShareInfo,
    fetchGameSession,
    fetchGame,
    toSession,
    setView,
  ]);

  return {
    view,
    continueSession: (id: string) => {
      openGameSound();
      toSession(id, view.kind === "resumable" && view.opened);
    },
    /** Starting anew goes through the start panel, as every new game does. */
    startAnew: () => {
      setView({ kind: "working", text: "opening" });
      void toStart(target.kind === "share" ? { share: target.id } : { game: target.id }).then(setView);
    },
    tryAgain: () => setAttempt((n) => n + 1),
    /** Starts the game from the start panel, with what the player picked. */
    play: (wishes: StartWishes) => {
      if (view.kind !== "ready") return;
      if (speaksInTurns(wishes)) openGameSound();
      const what: NewSession = { ...view.what, ...wishes };
      setView({ kind: "working", text: "starting" });
      void start(what).then((refused) => refused && setView(refused));
    },
    /** Starts the game with its prompts adapted, from the advanced settings. */
    startWithPrompts: (prompts: Record<string, string>, wishes: StartWishes) => {
      if (speaksInTurns(wishes)) openGameSound();
      setView({ kind: "working", text: "starting" });
      void start({ game: target.id, prompts, ...wishes }).then(
        (refused) => refused && setView(refused),
      );
    },
  };
}

/** Whether the replies may be read aloud: a live conversation brings its own sound. */
function speaksInTurns(wishes: StartWishes): boolean {
  return wishes.mode !== "live" && wishes.wish?.sound !== false;
}

/**
 * Sessions this page just opened or created: going to one, the frame mounts
 * without opening it a second time. Each is used once.
 */
const justOpened = new Set<string>();
