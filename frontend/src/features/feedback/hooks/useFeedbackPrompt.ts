import { useCallback, useEffect, useState } from "react";
import { useBlocker } from "@tanstack/react-router";
import type { FeedbackTrigger, SessionFeedbackView } from "@/api/types";
import { decline, hasDeclined } from "../lib/feedbackMemory";

/** How long "later" puts the timer off, in minutes. */
export const LATER_MINUTES = [1, 3, 5] as const;

const MINUTE = 60_000;
/** The longest a browser's timer waits; a longer one would go off at once. */
const LONGEST_WAIT = 2 ** 31 - 1;

/**
 * When a session's feedback form is open: on the button at any time; by
 * itself after the form's minutes on the page, and on the way to another
 * page if the form says so. By itself it asks only while the player has
 * neither given feedback in the session nor declined to.
 */
export function useFeedbackPrompt(sessionId: string, feedback: SessionFeedbackView | undefined) {
  const form = feedback?.form;
  const [opened, setOpened] = useState(false);
  const [declined, setDeclined] = useState(() => hasDeclined(sessionId));
  /** The wait after the first: the minutes "later" asked for, or the form's own again. */
  const [later, setLater] = useState<{ minutes?: number } | null>(null);
  /** Whether the wait that ran last is over. */
  const [due, setDue] = useState(false);
  const asks = !!form && !feedback?.response && !declined;

  const minutes = later?.minutes ?? form?.timerMinutes;
  useEffect(() => {
    if (!asks || minutes === undefined) return;
    const timer = setTimeout(() => setDue(true), Math.min(minutes * MINUTE, LONGEST_WAIT));
    return () => clearTimeout(timer);
  }, [asks, minutes, later]);

  const { proceed } = useBlocker({
    shouldBlockFn: ({ current, next }) => current.pathname !== next.pathname,
    disabled: !asks || !form?.leaveTrigger,
    enableBeforeUnload: false,
    withResolver: true,
  });
  // The form went away while it stood in the player's way: they go on.
  useEffect(() => {
    if (!form) proceed?.();
  }, [form, proceed]);

  const wait = (next: { minutes?: number }) => {
    setDue(false);
    setLater(next);
  };

  return {
    trigger: promptTrigger(!!proceed, opened, asks && due),
    open: useCallback(() => setOpened(true), []),
    /** Closes the form; on the way to another page, the player goes on there. */
    close: () => {
      setOpened(false);
      // The timer ran out under a form opened by the button: it runs once
      // more, rather than open the form again as it closes.
      if (due) wait({});
      proceed?.();
    },
    askLater: (inMinutes: number) => wait({ minutes: inMinutes }),
    decline: () => {
      decline(sessionId);
      setDeclined(true);
    },
  };
}

function promptTrigger(leaving: boolean, opened: boolean, due: boolean): FeedbackTrigger | null {
  if (leaving) return "leaving";
  if (opened) return "button";
  return due ? "timer" : null;
}
