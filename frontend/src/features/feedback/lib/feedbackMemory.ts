/**
 * What this browser keeps of a player's feedback: the answers to questions
 * marked "remember", by form, the sessions they do not want to be asked in
 * again, and those they were asked in on the way out. A browser that keeps nothing just forgets them.
 */
import type { Answers } from "./answers";

const REMEMBERED = "cgl.feedback.remembered.";
const DECLINED = "cgl.feedback.declined";
const ASKED_LEAVING = "cgl.feedback.askedLeaving";
/** The oldest sessions fall off their list. */
const SESSIONS_KEPT = 100;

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
  return sessions(DECLINED).includes(sessionId);
}

export function decline(sessionId: string): void {
  addSession(DECLINED, sessionId);
}

export function wasAskedLeaving(sessionId: string): boolean {
  return sessions(ASKED_LEAVING).includes(sessionId);
}

export function markAskedLeaving(sessionId: string): void {
  addSession(ASKED_LEAVING, sessionId);
}

function sessions(key: string): string[] {
  const kept = read(key);
  return isTexts(kept) ? kept : [];
}

function addSession(key: string, sessionId: string): void {
  write(key, [...sessions(key).filter((id) => id !== sessionId), sessionId].slice(-SESSIONS_KEPT));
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
