import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import LanguageDetector from "i18next-browser-languagedetector";

import { loadLocale, localeLoader } from "./localeLoader";
import { DEFAULT_LANGUAGE, NAMESPACES } from "./config";

/** Settles once the starting language and the fallback are loaded; the app renders after it. */
export const i18nReady = i18n
  .use(localeLoader)
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    fallbackLng: DEFAULT_LANGUAGE,
    load: "languageOnly", // Strip region code (en-US → en)
    debug: false,

    // All loaded with the language, so a switch waits for every text.
    ns: NAMESPACES,
    defaultNS: "common",

    // Language detection configuration
    detection: {
      order: ["localStorage", "navigator", "htmlTag"],
      caches: ["localStorage"],
    },

    interpolation: {
      escapeValue: false, // React already escapes
    },

    // React specific options
    react: {
      useSuspense: false, // Disable suspense mode for better control
    },
  });

let wanted: string | undefined;

/**
 * Switches the language once its texts are there, so the page never shows it
 * half translated. "failed" keeps the language shown; "overtaken" means a
 * later switch came first.
 */
export async function switchLanguage(
  language: string,
): Promise<"switched" | "overtaken" | "failed"> {
  wanted = language;
  let failed = false;
  try {
    await loadLocale(language);
  } catch {
    failed = true;
  }
  if (wanted !== language) return "overtaken";
  if (failed) return "failed";
  await i18n.changeLanguage(language);
  return wanted === language ? "switched" : "overtaken";
}

export default i18n;
