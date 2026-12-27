import { useUpdateSystemSettings } from "@/api/hooks";
import { useFeedbackTextDefaults } from "@/features/feedback";
import type { ServerSettingsState } from "./useServerSettings";

/** The texts beside every feedback form that the admin may change. */
export const FEEDBACK_TEXTS = ["privacyNote", "consentText"] as const;
export type FeedbackText = (typeof FEEDBACK_TEXTS)[number];

/** The site's feedback: the active site form and the texts beside every form. */
export function useFeedbackSettings({ settings }: ServerSettingsState) {
  // Its own, so another tab's failed save does not show here.
  const update = useUpdateSystemSettings();
  const defaults = useFeedbackTextDefaults();
  const feedback = settings?.feedback;
  const text = (key: FeedbackText) => feedback?.[key] ?? "";
  return {
    activeFormId: feedback?.formId,
    setActiveForm: (id: string | null) => update.mutate({ feedback: { formId: id ?? "" } }),
    text,
    /** What applies while the admin has set no text. */
    defaultText: (key: FeedbackText) => defaults[key],
    setText: (key: FeedbackText, value: string) => {
      if (value.trim() !== text(key)) update.mutate({ feedback: { [key]: value.trim() } });
    },
    saving: update.isPending,
    failed: update.isError,
  };
}
