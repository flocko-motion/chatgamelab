import { useEffect } from "react";
import { usePlayerFeedback } from "../hooks/usePlayerFeedback";
import { PlayerFeedbackForm } from "./PlayerFeedbackForm";

/** What the page around a session needs of its feedback: whether the form lies over the game, and how to open it. */
export interface FeedbackDoor {
  opened: boolean;
  open: () => void;
}

interface PlayerFeedbackProps {
  sessionId: string;
  /** Hears the door to the form; null where no form applies. */
  onChange: (door: FeedbackDoor | null) => void;
}

/**
 * Giving feedback in one session: the form, and all that is written in it.
 * Mount it anew for another session, and outside the top bar, which comes and
 * goes while a game runs; the bar only gets a button for the door.
 */
export function PlayerFeedback({ sessionId, onChange }: PlayerFeedbackProps) {
  const feedback = usePlayerFeedback(sessionId);
  const applies = !!feedback.writing.form;
  const opened = applies && feedback.prompt.trigger !== null;
  const { open } = feedback.prompt;

  useEffect(() => {
    onChange(applies ? { opened, open } : null);
  }, [applies, opened, open, onChange]);
  useEffect(() => () => onChange(null), [onChange]);

  return <PlayerFeedbackForm feedback={feedback} opened={opened} />;
}
