import { useEffect, useState } from "react";
import { switchLanguage } from "@/i18n";
import { useFeedbackWriting } from "./useFeedbackWriting";

/** Feedback on a page of its own, in the language of the game it lies over. */
export function useEmbeddedFeedback(sessionId: string, language: string | undefined) {
  const writing = useFeedbackWriting(sessionId);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (language) void switchLanguage(language);
  }, [language]);

  return { writing, saved, onSaved: () => setSaved(true) };
}
