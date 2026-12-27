import { useTranslation } from "react-i18next";
import { notifications } from "@mantine/notifications";
import { useSetLanguage } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import { isStaticLanguage, DEFAULT_LANGUAGE } from "../../i18n/config";
import { LANGUAGE_OPTIONS } from "../../i18n/languages";
import { switchLanguage } from "../../i18n";
import { getErrorText } from "../lib/errorHelpers";
import { ErrorCodes } from "../types/errorCodes";

// Hook for language switching with loading states
export const useLanguageSwitcher = () => {
  const { i18n } = useTranslation();
  const { isAuthenticated } = useAuth();
  const setLanguage = useSetLanguage();

  const changeLanguage = async (language: string) => {
    const outcome = await switchLanguage(language);
    if (outcome === "failed") {
      notifications.show({ ...getErrorText(ErrorCodes.NETWORK_ERROR), color: "red" });
    }
    if (outcome !== "switched") return;
    // Persist language preference to backend (best-effort, don't block UI)
    if (!isAuthenticated) return;
    setLanguage.mutate(language);
  };

  const allLanguages = LANGUAGE_OPTIONS.map((lang) => ({
    code: lang.code,
    name: lang.name,
    isStatic: isStaticLanguage(lang.code),
  }));

  // Sort: English, Deutsch first, then separator, then others alphabetically
  const priorityLanguages = allLanguages.filter(
    (lang) => lang.code === "en" || lang.code === "de",
  );
  const otherLanguages = allLanguages
    .filter((lang) => lang.code !== "en" && lang.code !== "de")
    .sort((a, b) => a.name.localeCompare(b.name));

  const availableLanguages = [
    ...priorityLanguages.sort((a) => (a.code === "en" ? -1 : 1)), // en first, then de
    { code: "__separator__", name: "───────────", isStatic: false },
    ...otherLanguages,
  ];

  // Extract base language code (e.g., 'en' from 'en-US')
  const baseLanguageCode = i18n.language.split("-")[0];

  // Find current language by exact match or base code match, fallback to DEFAULT_LANGUAGE
  const currentLanguage =
    allLanguages.find((lang) => lang.code === i18n.language) ||
    allLanguages.find((lang) => lang.code === baseLanguageCode) ||
    allLanguages.find((lang) => lang.code === DEFAULT_LANGUAGE) ||
    allLanguages[0];

  return {
    currentLanguage,
    availableLanguages,
    changeLanguage,
  };
};
