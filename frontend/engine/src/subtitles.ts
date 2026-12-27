/** A live conversation's words, cut into subtitles. */
import type { Utterance } from "./state.js";

/** A subtitle ends with a sentence once it is this long, or at a word before it is longer than two lines hold. */
const ENOUGH = 28;
const FULL = 84;

/** Written without spaces between words, and about twice as wide as a Latin letter. */
const WIDE = String.raw`[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}ー]`;
const PIECE = new RegExp(String.raw`(\s*)(${WIDE}[\p{P}]*|(?:(?!${WIDE})\S)+)`, "gu");
const WIDE_LETTER = new RegExp(WIDE, "gu");
const SENTENCE_END = /[.!?…。！？؟।።]["'»“”’)\]」』]*$/u;

function width(text: string): number {
  return text.length + (text.match(WIDE_LETTER)?.length ?? 0);
}

/**
 * One side's words as subtitles, the current one last. All that side said
 * runs on as one text, so an interjection of the other's, which splits the
 * dialogue into fragments, does not split a sentence here. It is cut from the
 * start each time, so words that arrive later never move an earlier cut.
 */
export function subtitles(utterances: readonly Utterance[], speaker: Utterance["speaker"]): string[] {
  const words = utterances
    .filter((u) => u.speaker === speaker)
    .map((u) => u.text.trim())
    .join(" ");
  const cut: string[] = [];
  let line = "";
  for (const [, space, piece = ""] of words.matchAll(PIECE)) {
    const longer = line ? `${line}${space ? " " : ""}${piece}` : piece;
    if (line && width(longer) > FULL) {
      cut.push(line);
      line = piece;
    } else {
      line = longer;
    }
    if (width(line) >= ENOUGH && SENTENCE_END.test(line)) {
      cut.push(line);
      line = "";
    }
  }
  if (line) cut.push(line);
  return cut;
}
