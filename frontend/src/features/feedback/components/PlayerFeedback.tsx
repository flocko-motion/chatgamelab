import { useEffect } from "react";
import { usePlayerFeedback } from "../hooks/usePlayerFeedback";
import { LeaveQuestion } from "./LeaveQuestion";
import { PlayerFeedbackForm } from "./PlayerFeedbackForm";
import { TimerQuestion } from "./TimerQuestion";

/** What the page around a session needs of its feedback: whether the form, or the question before it, lies over the game, and how to open it. */
export interface FeedbackDoor {
  opened: boolean;
  open: () => void;
}

interface PlayerFeedbackProps {
  sessionId: string;
  /** The narrator is speaking: the timer does not ask meanwhile. */
  speaking: boolean;
  /** Hears the door to the form; null where no form applies. */
  onChange: (door: FeedbackDoor | null) => void;
}

/**
 * Giving feedback in one session: the questions before the form, the form, and all that is written in it.
 * Mount it anew for another session. The button for the door is the game's own.
 */
export function PlayerFeedback({ sessionId, speaking, onChange }: PlayerFeedbackProps) {
  const feedback = usePlayerFeedback(sessionId, speaking);
  const applies = !!feedback.writing.form;
  const { open, asksLeaving, asksNow, trigger } = feedback.prompt;
  const askingLeaving = applies && asksLeaving;
  const askingNow = applies && asksNow;
  const formOpened = applies && trigger !== null;
  const opened = askingLeaving || askingNow || formOpened;

  useEffect(() => {
    onChange(applies ? { opened, open } : null);
  }, [applies, opened, open, onChange]);
  useEffect(() => () => onChange(null), [onChange]);

  return (
    <>
      <LeaveQuestion prompt={feedback.prompt} opened={askingLeaving} />
      <TimerQuestion prompt={feedback.prompt} opened={askingNow} />
      <PlayerFeedbackForm feedback={feedback} opened={formOpened} />
    </>
  );
}
