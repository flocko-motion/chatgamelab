import type { CreateFeedbackFormReq, FeedbackFormView, FeedbackQuestionKind } from "@/api/types";

/** The longest texts the server takes. */
export const MAX_FORM_NAME = 150;
export const MAX_QUESTION = 1000;
export const MAX_OPTION = 300;

export const QUESTION_KINDS: readonly FeedbackQuestionKind[] = ["text", "single", "multiple"];

const DEFAULT_TIMER_MINUTES = 3;
const MIN_OPTIONS = 2;

/** An option as it is typed; its key holds while options come and go. */
export interface OptionDraft {
  key: string;
  text: string;
}

/** A question as it is typed. */
export interface QuestionDraft {
  key: string;
  /** The question the form has already; none for a new one. */
  id?: string;
  text: string;
  kind: FeedbackQuestionKind;
  /** Kept while the kind is text, so switching back loses nothing. */
  options: OptionDraft[];
  remember: boolean;
}

/** A form as it is typed; the timer is undefined while its field is empty. */
export interface FormDraft {
  name: string;
  questions: QuestionDraft[];
  timerMinutes: number | undefined;
  leaveTrigger: boolean;
}

let lastKey = 0;
const newKey = () => `new-${++lastKey}`;

export const newOption = (text = ""): OptionDraft => ({ key: newKey(), text });

export const newQuestion = (): QuestionDraft => ({
  key: newKey(),
  text: "",
  kind: "text",
  options: [newOption(), newOption()],
  remember: false,
});

/** The draft of a form, or of a new one: one empty question. */
export function draftOf(form?: FeedbackFormView): FormDraft {
  if (!form) {
    return { name: "", questions: [newQuestion()], timerMinutes: DEFAULT_TIMER_MINUTES, leaveTrigger: false };
  }
  return {
    name: form.name,
    timerMinutes: form.timerMinutes,
    leaveTrigger: form.leaveTrigger,
    questions: form.questions.map((q) => ({
      key: q.id,
      id: q.id,
      text: q.text,
      kind: q.kind,
      options: q.options.length > 0 ? q.options.map(newOption) : [newOption(), newOption()],
      remember: q.remember,
    })),
  };
}

const filled = (q: QuestionDraft) => q.options.map((o) => o.text.trim()).filter(Boolean);

/** Why a question cannot be saved yet: its options repeat, or are too few. */
export function optionsProblem(q: QuestionDraft): "tooFew" | "repeated" | undefined {
  if (q.kind === "text") return undefined;
  const options = filled(q);
  if (new Set(options).size < options.length) return "repeated";
  return options.length < MIN_OPTIONS ? "tooFew" : undefined;
}

export function isComplete(draft: FormDraft): boolean {
  return (
    !!draft.name.trim() &&
    draft.timerMinutes !== undefined &&
    draft.questions.every((q) => !!q.text.trim() && !optionsProblem(q))
  );
}

/** The draft as the server takes it: trimmed, without empty options. */
export function requestOf(draft: FormDraft): CreateFeedbackFormReq {
  return {
    name: draft.name.trim(),
    timerMinutes: draft.timerMinutes,
    leaveTrigger: draft.leaveTrigger,
    questions: draft.questions.map((q) => ({
      id: q.id,
      text: q.text.trim(),
      kind: q.kind,
      options: q.kind === "text" ? undefined : filled(q),
      remember: q.remember,
    })),
  };
}

/** The list with the item at `index` moved by `by` places. */
export function moved<T>(list: readonly T[], index: number, by: -1 | 1): T[] {
  const next = [...list];
  const [item] = next.splice(index, 1);
  next.splice(index + by, 0, item);
  return next;
}
