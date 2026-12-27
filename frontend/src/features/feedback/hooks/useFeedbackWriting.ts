import { useSessionFeedback } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { useFeedbackDraft } from "./useFeedbackDraft";
import { useFeedbackTextDefaults } from "./useFeedbackTextDefaults";

/** The form that applies to a session, the texts beside it, and what the player writes in it. */
export function useFeedbackWriting(sessionId: string) {
  const { isLoading } = useAuth();
  const { data: feedback, isError } = useSessionFeedback(sessionId, !isLoading);
  const draft = useFeedbackDraft(sessionId, feedback);
  const defaults = useFeedbackTextDefaults();

  return {
    feedback,
    /** Neither the form nor an answer that there is none could be had. */
    unavailable: isError,
    form: feedback?.form,
    privacyNote: feedback?.privacyNote || defaults.privacyNote,
    consentText: feedback?.consentText || defaults.consentText,
    draft,
  };
}

export type FeedbackWriting = ReturnType<typeof useFeedbackWriting>;
