import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { WorkshopView } from "@/api/types";
import { useSetting } from "@/common/hooks/useSettings";
import { isValidPublicSlug, normalizePublicSlug, publicWorkshopPath } from "@/common/lib/publicWorkshop";
import { buildShareUrl } from "@/common/lib/url";
import type { WorkshopSettingsChange } from "./useWorkshopSettings";

/** The texts of a workshop's public page: its address, saved after a confirmation, and its description. */
export function usePublicPage(workshop: WorkshopView, onSave: (change: WorkshopSettingsChange) => Promise<unknown>) {
  const { t } = useTranslation("common");
  const [confirming, setConfirming] = useState(false);

  const address = useSetting({
    stored: workshop.publicSlug ?? "",
    onSave: (publicSlug) => onSave({ publicSlug }),
    savesOn: "button",
    normalize: normalizePublicSlug,
    check: (slug) => (isValidPublicSlug(slug) ? undefined : t("myOrganization.publicPage.slugInvalid")),
  });
  const description = useSetting({
    stored: workshop.publicDescription ?? "",
    onSave: (publicDescription) => onSave({ publicDescription }),
    savesOn: "leave",
    normalize: (text) => text.trim(),
  });

  return {
    address,
    description,
    /** Changing the address breaks printed links, so Save asks first. */
    confirmation: {
      opened: confirming,
      request: () => {
        if (address.validate()) setConfirming(true);
      },
      close: () => setConfirming(false),
      confirm: () => {
        setConfirming(false);
        void address.save();
      },
      url: buildShareUrl(publicWorkshopPath(normalizePublicSlug(address.value))),
    },
  };
}
