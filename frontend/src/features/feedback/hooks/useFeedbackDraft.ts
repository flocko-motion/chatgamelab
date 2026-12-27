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
  const shared = feedback?.response?.sessionShared ?? false;

  const draft: Draft = written ?? {
    answers: form ? startingAnswers(form, feedback.response, rememberedAnswers(form.id)) : {},
    includeSession: shared,
    consent: shared,
  };
  const set = (change: Partial<Draft>) => setWritten({ ...draft, ...change });

  return {
    draft,
    setAnswer: (questionId: string, values: string[]) =>
      set({ answers: { ...draft.answers, [questionId]: values } }),
    setIncludeSession: (includeSession: boolean) => set({ includeSession }),
    setConsent: (consent: boolean) => set({ consent }),
    /** Forgets what was written and not saved. */
    discard: () => {
      setWritten(null);
      save.reset();
    },
    save: (trigger: FeedbackTrigger, onSaved: () => void) => {
      if (!form) return;
      const answers = fitting(form.questions, draft.answers);
      save.mutate(
        {
          trigger,
          answers: Object.entries(answers).map(([questionId, values]) => ({ questionId, values })),
          shareSession: draft.includeSession && draft.consent,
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
