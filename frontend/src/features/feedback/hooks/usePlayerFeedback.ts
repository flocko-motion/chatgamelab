import { useFeedbackPrompt } from "./useFeedbackPrompt";
import { useFeedbackWriting } from "./useFeedbackWriting";

/** Giving feedback on the play page: what is written, and when its form is open. */
export function usePlayerFeedback(sessionId: string, speaking: boolean) {
  const writing = useFeedbackWriting(sessionId);
  const prompt = useFeedbackPrompt(sessionId, writing.feedback, speaking);

  return {
    writing,
    prompt,
    /** Closes the form without saving what was written. */
    dismiss: () => {
      writing.draft.discard();
      prompt.close();
    },
  };
}

export type PlayerFeedback = ReturnType<typeof usePlayerFeedback>;
