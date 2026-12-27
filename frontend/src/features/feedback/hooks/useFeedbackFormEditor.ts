import { useState } from "react";
import { useSaveFeedbackForm } from "@/api/hooks";
import type { FeedbackFormView } from "@/api/types";
import {
  draftOf,
  isComplete,
  moved,
  newOption,
  newQuestion,
  requestOf,
  type FormDraft,
  type QuestionDraft,
} from "../lib/formDraft";

/** A feedback form being written: a new one, or a change to `form`. */
export function useFeedbackFormEditor(form: FeedbackFormView | undefined, onSaved: () => void) {
  const [draft, setDraft] = useState<FormDraft>(() => draftOf(form));
  const save = useSaveFeedbackForm();

  const set = (change: Partial<FormDraft>) => setDraft((d) => ({ ...d, ...change }));
  const setQuestions = (change: (questions: QuestionDraft[]) => QuestionDraft[]) =>
    setDraft((d) => ({ ...d, questions: change(d.questions) }));
  const setQuestion = (key: string, change: (q: QuestionDraft) => Partial<QuestionDraft>) =>
    setQuestions((qs) => qs.map((q) => (q.key === key ? { ...q, ...change(q) } : q)));

  return {
    draft,
    set,
    addQuestion: () => setQuestions((qs) => [...qs, newQuestion()]),
    /** What can be done with the question at `index`. */
    question: (index: number) => {
      const { key } = draft.questions[index];
      return {
        set: (change: Partial<QuestionDraft>) => setQuestion(key, () => change),
        remove: () => setQuestions((qs) => qs.filter((q) => q.key !== key)),
        moveUp: index > 0 ? () => setQuestions((qs) => moved(qs, index, -1)) : undefined,
        moveDown:
          index < draft.questions.length - 1 ? () => setQuestions((qs) => moved(qs, index, 1)) : undefined,
        addOption: () => setQuestion(key, (q) => ({ options: [...q.options, newOption()] })),
        setOption: (option: string, text: string) =>
          setQuestion(key, (q) => ({
            options: q.options.map((o) => (o.key === option ? { ...o, text } : o)),
          })),
        removeOption: (option: string) =>
          setQuestion(key, (q) => ({ options: q.options.filter((o) => o.key !== option) })),
      };
    },
    complete: isComplete(draft),
    save: () => save.mutate({ id: form?.id, ...requestOf(draft) }, { onSuccess: onSaved }),
    saving: save.isPending,
  };
}

export type QuestionActions = ReturnType<ReturnType<typeof useFeedbackFormEditor>["question"]>;
