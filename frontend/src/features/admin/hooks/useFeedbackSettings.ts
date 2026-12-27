import { useUpdateSystemSettings } from "@/api/hooks";
import { useSetting } from "@/common/hooks/useSettings";
import { useFeedbackTextDefaults } from "@/features/feedback";
import type { ServerSettingsState } from "./useServerSettings";

/** The texts beside every feedback form that the admin may change. */
export const FEEDBACK_TEXTS = ["privacyNote", "consentText"] as const;
export type FeedbackText = (typeof FEEDBACK_TEXTS)[number];

/** The form the site's feedback uses. */
export function useActiveFeedbackForm({ settings, update }: ServerSettingsState) {
  return {
    formId: settings?.feedback?.formId ?? null,
    save: (id: string | null) => update.mutateAsync({ feedback: { formId: id ?? "" } }),
  };
}

/** One text beside every form, saved on its own; without one, the default applies. */
export function useFeedbackText(key: FeedbackText, stored: string) {
  const update = useUpdateSystemSettings();
  const defaults = useFeedbackTextDefaults();
  const setting = useSetting({
    stored,
    onSave: (text) => update.mutateAsync({ feedback: { [key]: text } }),
    savesOn: "leave",
    normalize: (text) => text.trim(),
  });
  return { setting, defaultText: defaults[key] };
}
