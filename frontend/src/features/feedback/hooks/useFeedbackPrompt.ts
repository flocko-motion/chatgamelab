import { useCallback, useEffect, useState } from "react";
import { useBlocker } from "@tanstack/react-router";
import type { FeedbackTrigger, SessionFeedbackView } from "@/api/types";
import { decline, hasDeclined, markAskedLeaving, wasAskedLeaving } from "../lib/feedbackMemory";

/** How long "later" puts the timer off, in minutes. */
export const LATER_MINUTES = [1, 3, 5] as const;

const MINUTE = 60_000;
/** The longest a browser's timer waits; a longer one would go off at once. */
const LONGEST_WAIT = 2 ** 31 - 1;

/**
 * When a session's feedback form is open: on the button at any time; by
 * itself after the form's minutes on the page, once the narrator is done
 * speaking. On the way to another page, if the form says so, a question comes first, once per session. By itself it
 * asks only while the player has neither given feedback in the session nor
 * declined to.
 */
export function useFeedbackPrompt(
  sessionId: string,
  feedback: SessionFeedbackView | undefined,
  speaking: boolean,
) {
  const form = feedback?.form;
  const [opened, setOpened] = useState(false);
  const [declined, setDeclined] = useState(() => hasDeclined(sessionId));
  /** Whether the question on the way out is behind the player: answered now, or shown on an earlier visit. */
  const [askedLeaving, setAskedLeaving] = useState(() => wasAskedLeaving(sessionId));
  /** Whether they said yes, and the form stands between them and the next page. */
  const [givingFeedback, setGivingFeedback] = useState(false);
  /** The wait after the first: the minutes "later" asked for, or the form's own again. */
  const [later, setLater] = useState<{ minutes?: number } | null>(null);
  /** Whether the wait that ran last is over. */
  const [waited, setWaited] = useState(false);
  /** Whether the form may open: the wait is over and the narrator has been silent since. It stays open if they speak again. */
  const [due, setDue] = useState(false);
  const asks = !!form && !feedback?.response && !declined;

  const minutes = later?.minutes ?? form?.timerMinutes;
  useEffect(() => {
    if (!asks || minutes === undefined) return;
    const timer = setTimeout(() => setWaited(true), Math.min(minutes * MINUTE, LONGEST_WAIT));
    return () => clearTimeout(timer);
  }, [asks, minutes, later]);
  if (waited && !speaking && !due) setDue(true);

  const { proceed } = useBlocker({
    shouldBlockFn: ({ current, next }) => current.pathname !== next.pathname,
    disabled: !asks || askedLeaving || !form?.leaveTrigger,
    enableBeforeUnload: false,
    withResolver: true,
  });
  // The form went away while it stood in the player's way: they go on.
  useEffect(() => {
    if (!form) proceed?.();
  }, [form, proceed]);

  const wait = (next: { minutes?: number }) => {
    setWaited(false);
    setDue(false);
    setLater(next);
  };

  const close = () => {
    setOpened(false);
    // The timer ran out under a form opened by the button, or under the
    // question: it runs once more, rather than open the form as they close.
    if (waited) wait({});
    proceed?.();
  };
  const leaving = !!proceed;
  // Shown counts as asked, so a reload does not bring the question back.
  useEffect(() => {
    if (leaving) markAskedLeaving(sessionId);
  }, [leaving, sessionId]);

  return {
    /** The player is on the way out and has not said yet whether to give feedback. */
    asksLeaving: leaving && !askedLeaving,
    /** Yes to the question: the form opens, and closing it leads on. */
    giveFeedback: () => {
      setAskedLeaving(true);
      setGivingFeedback(true);
    },
    /** No to the question: the player goes on at once. */
    leaveNow: () => {
      setAskedLeaving(true);
      close();
    },
    trigger: promptTrigger(leaving, givingFeedback, opened, asks && due),
    open: useCallback(() => setOpened(true), []),
    /** Closes the form; on the way to another page, the player goes on there. */
    close,
    askLater: (inMinutes: number) => wait({ minutes: inMinutes }),
    decline: () => {
      decline(sessionId);
      setDeclined(true);
    },
  };
}

export type FeedbackPrompt = ReturnType<typeof useFeedbackPrompt>;

function promptTrigger(
  leaving: boolean,
  givingFeedback: boolean,
  opened: boolean,
  due: boolean,
): FeedbackTrigger | null {
  // On the way out the form opens only on a yes to the question.
  if (leaving) return givingFeedback ? "leaving" : null;
  if (opened) return "button";
  return due ? "timer" : null;
}
