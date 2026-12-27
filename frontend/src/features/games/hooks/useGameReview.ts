import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useReviewGame } from "@/api/hooks";
import { genreWording, pageOfField, type EditorPage, type FieldProblem } from "../lib/editorPages";
import type { GameEditor } from "./useGameEditor";

/** The coach's answer: one point, the section it is about (none: nothing to fix). */
export interface ReviewNote {
  page: EditorPage | null;
  text: string;
  /** The review could not be made: no key, a timeout, an error. */
  failed?: boolean;
}

/**
 * The editor's coach. A required field that will not do yet is named at
 * once, in the editor's own words, by a review and by a save it stands in
 * the way of. Past that, a review has a fast model look at the form as it is
 * and answer with the one point most worth fixing, in the caller's language;
 * one that cannot be made says so quietly and never stands in the way of
 * saving.
 */
export function useGameReview(editor: GameEditor) {
  const { values } = editor;
  const { t } = useTranslation("common");
  const review = useReviewGame();
  const [note, setNote] = useState<ReviewNote | null>(null);

  /** Names the first of the problems; false when there is none. */
  const name = (problems: FieldProblem[]): boolean => {
    if (problems.length === 0) return false;
    editor.markProblems();
    setNote({ page: problems[0].page, text: t(problems[0].textKey) });
    return true;
  };

  /** Saves the game, unless a field stands in the way. */
  const save = () => {
    if (!name(editor.blocking)) void editor.save();
  };

  const ask = async () => {
    if (name(editor.problems)) return;
    setNote(null);
    try {
      const point = await review.mutateAsync({
        genre: values.genre,
        name: values.name,
        description: values.description,
        systemMessageScenario: values.systemMessageScenario,
        systemMessageGameStart: values.systemMessageGameStart,
        imageStyle: values.imageStyle,
        voiceStyle: values.voiceStyle,
        statusFields: values.statusFields,
      });
      const page = pageOfField(point.field);
      if (point.missing) {
        const wording = genreWording(values.genre);
        setNote({ page, text: t(`games.editor.review.missing.${wording}.${point.field}`) });
      } else {
        setNote({ page, text: point.text || t("games.editor.review.looksGood") });
      }
    } catch {
      setNote({ page: null, text: t("games.editor.review.failed"), failed: true });
    }
  };

  return {
    save,
    ask,
    asking: review.isPending,
    note,
    dismiss: () => setNote(null),
  };
}
