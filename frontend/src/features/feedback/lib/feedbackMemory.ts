/**
 * What this browser keeps of a player's feedback: the answers to questions
 * marked "remember", by form, and the sessions they do not want to be asked
 * in again. A browser that keeps nothing just forgets them.
 */
import type { Answers } from "./answers";

const REMEMBERED = "cgl.feedback.remembered.";
const DECLINED = "cgl.feedback.declined";
/** The oldest declined sessions fall off the list. */
const DECLINED_KEPT = 100;

/** The answers kept for a form's next session, by question. */
export function rememberedAnswers(formId: string): Answers {
  const kept = read(REMEMBERED + formId);
  if (typeof kept !== "object" || kept === null) return {};
  return Object.fromEntries(
    Object.entries(kept).filter((entry): entry is [string, string[]] => isTexts(entry[1])),
  );
}

export function rememberAnswers(formId: string, answers: Answers): void {
  write(REMEMBERED + formId, answers);
}

export function hasDeclined(sessionId: string): boolean {
  return declined().includes(sessionId);
}

export function decline(sessionId: string): void {
  write(DECLINED, [...declined().filter((id) => id !== sessionId), sessionId].slice(-DECLINED_KEPT));
}

function declined(): string[] {
  const kept = read(DECLINED);
  return isTexts(kept) ? kept : [];
}

const isTexts = (value: unknown): value is string[] =>
  Array.isArray(value) && value.every((v) => typeof v === "string");

function read(key: string): unknown {
  try {
    return JSON.parse(localStorage.getItem(key) ?? "null");
  } catch {
    return null;
  }
}

function write(key: string, value: unknown): void {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // Kept nowhere: the next session starts without it.
  }
}
