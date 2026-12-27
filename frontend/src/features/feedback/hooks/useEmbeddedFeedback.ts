import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { useFeedbackWriting } from "./useFeedbackWriting";

/** Feedback on a page of its own, in the language of the game it lies over. */
export function useEmbeddedFeedback(sessionId: string, language: string | undefined) {
  const { i18n } = useTranslation();
  const writing = useFeedbackWriting(sessionId);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (language) void i18n.changeLanguage(language);
  }, [i18n, language]);

  return { writing, saved, onSaved: () => setSaved(true) };
}
