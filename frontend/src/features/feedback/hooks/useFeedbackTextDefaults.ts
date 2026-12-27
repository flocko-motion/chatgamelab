import { useTranslation } from "react-i18next";
import { useBranding } from "@/providers/branding";

/**
 * The privacy note above a feedback form's questions and the consent to
 * sharing the session, as they read while the admin has set none. The consent
 * names the site's privacy policy where the site has one.
 */
export function useFeedbackTextDefaults() {
  const { t } = useTranslation("common");
  const { privacyUrl } = useBranding();
  const consent = t("feedback.defaults.consentText");
  return {
    privacyNote: t("feedback.defaults.privacyNote"),
    consentText: privacyUrl
      ? `${consent} ${t("feedback.defaults.privacyPolicy", { url: privacyUrl })}`
      : consent,
  };
}
