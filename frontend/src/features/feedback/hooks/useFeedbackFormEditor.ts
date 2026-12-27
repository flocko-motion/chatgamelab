import { useState } from "react";
import { useSaveFeedbackForm } from "@/api/hooks";
import type { FeedbackFormView } from "@/api/types";
import { useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import {
  draftOf,
  isComplete,
  moved,
  newOption,
  newQuestion,
  requestOf,
  type FormDraft,
  type OptionDraft,
  type QuestionDraft,
} from "../lib/formDraft";

/** A feedback form being written: a new one, or a change to `form`. */
export function useFeedbackFormEditor(form: FeedbackFormView | undefined, onSaved: () => void) {
  // What the form started from: the draft's changes are against it.
  const [start] = useState<FormDraft>(() => draftOf(form));
  const [draft, setDraft] = useState<FormDraft>(start);
  const save = useSaveFeedbackForm();
  useUnsavedChanges(JSON.stringify(draft) !== JSON.stringify(start) && !save.isPending);

  /** Whether a part of a saved form was changed; a new form has nothing to compare with. */
  const changed = (field: "name" | "timerMinutes" | "leaveTrigger") => !!form && draft[field] !== start[field];

  const set = (change: Partial<FormDraft>) => setDraft((d) => ({ ...d, ...change }));
  const setQuestions = (change: (questions: QuestionDraft[]) => QuestionDraft[]) =>
    setDraft((d) => ({ ...d, questions: change(d.questions) }));
  const setQuestion = (key: string, change: (q: QuestionDraft) => Partial<QuestionDraft>) =>
    setQuestions((qs) => qs.map((q) => (q.key === key ? { ...q, ...change(q) } : q)));

  return {
    draft,
    set,
    changed,
    addQuestion: () => setQuestions((qs) => [...qs, newQuestion()]),
    /** What can be done with the question at `index`. */
    question: (index: number) => {
      const { key } = draft.questions[index];
      const before = start.questions.find((q) => q.key === key);
      return {
        changed: (field: "text" | "kind" | "remember") => !!form && draft.questions[index][field] !== before?.[field],
        optionChanged: (option: OptionDraft) =>
          !!form && option.text !== before?.options.find((o) => o.key === option.key)?.text,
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
