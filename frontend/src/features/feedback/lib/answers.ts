import type { FeedbackQuestionView, SessionFeedbackView } from "@/api/types";

/** The longest a text answer may be, as the server takes it. */
export const MAX_ANSWER = 10000;

/** The answers by question: the text written, or the options chosen. */
export type Answers = Record<string, string[]>;

type PlayerForm = NonNullable<SessionFeedbackView["form"]>;

/** Of these answers, those that still fit the questions. */
export function fitting(questions: FeedbackQuestionView[], answers: Answers): Answers {
  const fit: Answers = {};
  for (const q of questions) {
    const values = (answers[q.id] ?? []).filter(
      (value) => value.trim() !== "" && (q.kind === "text" || q.options.includes(value)),
    );
    if (values.length > 0) fit[q.id] = q.kind === "multiple" ? values : values.slice(0, 1);
  }
  return fit;
}

/** What the form opens with: what was saved in this session, else what the browser remembers. */
export function startingAnswers(
  form: PlayerForm,
  given: SessionFeedbackView["response"],
  remembered: Answers,
): Answers {
  if (!given) return fitting(form.questions, remembered);
  return fitting(form.questions, Object.fromEntries(given.answers.map((a) => [a.questionId, a.values])));
}

/** Of these answers, those the browser keeps for the form's next session. */
export function toRemember(questions: FeedbackQuestionView[], answers: Answers): Answers {
  return fitting(questions.filter((q) => q.remember), answers);
}
