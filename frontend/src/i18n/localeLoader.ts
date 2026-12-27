import type { BackendModule, ResourceKey } from "i18next";
import { apiLogger } from "../config/logger";

type Locale = Record<string, ResourceKey>;

// One chunk per language, fetched when the language is first used.
const localeFiles = import.meta.glob<Locale>(
  ["./locales/*.json", "!./locales/*.hash.json", "!./locales/languages.json"],
  { import: "default" },
);

const RETRY_WAITS_MS = [300, 1000];

const loading = new Map<string, Promise<Locale>>();

async function fetchLocale(load: () => Promise<Locale>, language: string): Promise<Locale> {
  for (const wait of RETRY_WAITS_MS) {
    try {
      return await load();
    } catch (error) {
      apiLogger.debug("Retrying to load translations", { language, error });
      await new Promise((resolve) => setTimeout(resolve, wait));
    }
  }
  return load();
}

/**
 * A language's texts, by its tag (en-US → en); empty for a language we have
 * none for. Rejects when they cannot be fetched; the next call tries again.
 */
export function loadLocale(tag: string): Promise<Locale> {
  const language = tag.split("-")[0];
  const load = localeFiles[`./locales/${language}.json`];
  if (!load) return Promise.resolve({});

  let texts = loading.get(language);
  if (!texts) {
    texts = fetchLocale(load, language).catch((error) => {
      loading.delete(language);
      apiLogger.warning("Failed to load translations", { language, error });
      throw error;
    });
    loading.set(language, texts);
  }
  return texts;
}

/** Hands i18next the texts of the languages it needs. */
export const localeLoader: BackendModule = {
  type: "backend",
  init: () => {},
  read: async (language: string, namespace: string) => (await loadLocale(language))[namespace] ?? {},
};
