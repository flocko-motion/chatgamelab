import { useSessionFeedback } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { useFeedbackDraft } from "./useFeedbackDraft";
import { useFeedbackPrompt } from "./useFeedbackPrompt";
import { useFeedbackTextDefaults } from "./useFeedbackTextDefaults";

/** Giving feedback in a session: the form that applies, when it is open, and what is written in it. */
export function usePlayerFeedback(sessionId: string) {
  const { isLoading } = useAuth();
  const { data: feedback } = useSessionFeedback(sessionId, !isLoading);
  const prompt = useFeedbackPrompt(sessionId, feedback);
  const draft = useFeedbackDraft(sessionId, feedback);
  const defaults = useFeedbackTextDefaults();

  return {
    form: feedback?.form,
    privacyNote: feedback?.privacyNote || defaults.privacyNote,
    consentText: feedback?.consentText || defaults.consentText,
    prompt,
    draft,
    /** Closes the form without saving what was written. */
    dismiss: () => {
      draft.discard();
      prompt.close();
    },
  };
}

export type PlayerFeedback = ReturnType<typeof usePlayerFeedback>;
