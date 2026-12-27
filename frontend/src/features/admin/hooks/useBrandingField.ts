import { useTranslation } from "react-i18next";
import { useSite, useUpdateSiteBranding } from "@/api/hooks";
import type { Branding } from "@/api/types";
import { useSetting } from "@/common/hooks/useSettings";

export type BrandingField = keyof Branding;

/** The branding fields the admin edits, in groups as the form shows them. */
export const BRANDING_GROUPS: { id: string; fields: BrandingField[] }[] = [
  { id: "identity", fields: ["siteName", "operatorName", "operatorLegalName", "operatorUrl", "supportEmail"] },
  {
    id: "links",
    fields: [
      "websiteUrl",
      "contactUrl",
      "privacyUrl",
      "termsUrl",
      "educatorInfoUrl",
      "helpUrl",
      "gameTipsUrl",
      "apiKeyFaqUrl",
      "aiInsightsUrl",
      "reportGameUrl",
    ],
  },
  { id: "credit", fields: ["creditName", "creditUrl"] },
];

/** One branding field as the admin edits it, saved on its own; saved as its default, it follows the default. */
export function useBrandingField(field: BrandingField) {
  const { t } = useTranslation("common");
  const { data } = useSite();
  const update = useUpdateSiteBranding();
  const def = data?.defaults[field] ?? "";

  const setting = useSetting({
    stored: data?.branding[field] ?? "",
    onSave: (value) => update.mutateAsync({ [field]: value === def ? null : value }),
    savesOn: "leave",
    normalize: (value) => value.trim(),
    check: (value) => {
      const error = check(field, value);
      return error && t(`serverSettings.branding.errors.${error}`);
    },
  });

  return {
    setting,
    default: def,
    changed: setting.value.trim() !== def,
    reset: () => void setting.pick(def),
  };
}

/** Why a value does not fit its field: the server refuses the same. */
type BrandingError = "nameRequired" | "notEmail" | "notUrl";

function check(field: BrandingField, value: string): BrandingError | undefined {
  if (field === "siteName") return value ? undefined : "nameRequired";
  if (!value) return undefined;
  if (field === "supportEmail") return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value) ? undefined : "notEmail";
  if (field.endsWith("Url")) {
    try {
      const url = new URL(value);
      return (url.protocol === "http:" || url.protocol === "https:") && url.host ? undefined : "notUrl";
    } catch {
      return "notUrl";
    }
  }
  return undefined;
}
