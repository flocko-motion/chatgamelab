import { useState } from "react";
import { useSaveSessionFeedback } from "@/api/hooks";
import type { FeedbackTrigger, SessionFeedbackView } from "@/api/types";
import { ErrorCodes, extractErrorCode, type ErrorCode } from "@/common/types/errorCodes";
import { fitting, startingAnswers, toRemember, type Answers } from "../lib/answers";
import { rememberAnswers, rememberedAnswers } from "../lib/feedbackMemory";

interface Draft {
  answers: Answers;
  includeSession: boolean;
  consent: boolean;
}

/**
 * The feedback a player is writing in a session. It starts from what they
 * saved, or what the browser remembers, and stays while the form is put off.
 */
export function useFeedbackDraft(sessionId: string, feedback: SessionFeedbackView | undefined) {
  const save = useSaveSessionFeedback(sessionId);
  const [written, setWritten] = useState<Draft | null>(null);
  const form = feedback?.form;
  const [consentMissing, setConsentMissing] = useState(false);

  const draft: Draft = written ?? {
    answers: form ? startingAnswers(form, feedback.response, rememberedAnswers(form.id)) : {},
    // Sharing is suggested, agreeing to it never is.
    includeSession: true,
    consent: feedback?.response?.sessionShared ?? false,
  };
  const set = (change: Partial<Draft>) => setWritten({ ...draft, ...change });
  const setSharing = (change: Partial<Draft>) => {
    setConsentMissing(false);
    set(change);
  };

  return {
    draft,
    setAnswer: (questionId: string, values: string[]) =>
      set({ answers: { ...draft.answers, [questionId]: values } }),
    setIncludeSession: (includeSession: boolean) => setSharing({ includeSession, consent: false }),
    setConsent: (consent: boolean) => setSharing({ consent }),
    /** Saving was held back: the session is included, but the player has not agreed to it. */
    consentMissing,
    /** Forgets what was written and not saved. */
    discard: () => {
      setWritten(null);
      setConsentMissing(false);
      save.reset();
    },
    save: (trigger: FeedbackTrigger, onSaved: () => void) => {
      if (!form) return;
      if (draft.includeSession && !draft.consent) {
        setConsentMissing(true);
        return;
      }
      const answers = fitting(form.questions, draft.answers);
      save.mutate(
        {
          trigger,
          answers: Object.entries(answers).map(([questionId, values]) => ({ questionId, values })),
          shareSession: draft.includeSession,
        },
        {
          onSuccess: () => {
            rememberAnswers(form.id, toRemember(form.questions, answers));
            setWritten(null);
            onSaved();
          },
        },
      );
    },
    saving: save.isPending,
    problem: save.isError ? problemOf(save.error) : undefined,
  };
}

export type FeedbackDraft = ReturnType<typeof useFeedbackDraft>;

/** Why the last save failed: what the player can do something about, by its code; else just that it did. */
function problemOf(error: unknown): ErrorCode | "failed" {
  const code = extractErrorCode(error);
  return code === ErrorCodes.FEEDBACK_FORM_CHANGED || code === ErrorCodes.SESSION_NOT_SHAREABLE ? code : "failed";
}
