import { useTranslation } from "react-i18next";
import {
  useOrganisation,
  useSetWorkshopApiKey,
  useUpdateWorkshop,
  useWorkshop,
} from "@/api/hooks";
import { AI_QUALITY_TIERS, getAiQualityTierLabel, getAiQualityTierOptions } from "@/common/lib/aiQualityTier";
import { useAuth } from "@/providers/AuthProvider";
import { useOrgKeyChoice } from "./useOrgKeyChoice";
import { useWorkshopInvites } from "./useWorkshopInvites";

/** What a save changes of the workshop; the rest stays. */
export type WorkshopSettingsChange = Omit<Parameters<ReturnType<typeof useUpdateWorkshop>["mutateAsync"]>[0], "id">;

/**
 * One workshop's settings, for SingleWorkshopSettings to render: the
 * workshop, its default key (one of the caller's own keys is first given to
 * the organisation), its settings, and the invites.
 */
export function useWorkshopSettings(workshopId: string, institutionId: string) {
  const { t } = useTranslation("common");
  const { retryBackendFetch } = useAuth();
  const { data: workshop, isLoading, isError } = useWorkshop(workshopId);
  const { data: institution } = useOrganisation(institutionId);
  const updateWorkshop = useUpdateWorkshop();
  const setWorkshopApiKey = useSetWorkshopApiKey();

  const keyChoice = useOrgKeyChoice({
    institutionId,
    apply: (apiKeyShareId) => setWorkshopApiKey.mutateAsync({ workshopId, apiKeyShareId }),
    applying: setWorkshopApiKey.isPending,
    emptyLabel: t("myOrganization.workshops.noDefaultApiKey"),
  });
  const invites = useWorkshopInvites();

  /** Saves what changed; rejects when it fails, for the setting to show. */
  const update = async (change: WorkshopSettingsChange) => {
    await updateWorkshop.mutateAsync({ id: workshopId, ...change });
    // The workshop's settings also sit in the caller's role (role.workshop).
    retryBackendFetch();
  };

  return {
    workshop,
    isLoading,
    isError,
    update,
    /** What applies when the workshop sets no constraint of its own. */
    promptPlaceholder: institution?.promptConstraints
      ? t("myOrganization.workshops.promptConstraintsFallbackOrg", {
          constraint: institution.promptConstraints,
        })
      : t("myOrganization.workshops.promptConstraintsFallbackSite"),
    aiQualityTierOptions: getAiQualityTierOptions(t, { includeEmpty: true }),
    /**
     * The workshop's limits on whichever key pays: the tiers it allows (none
     * stored is every tier), and whether it allows images and audio.
     */
    limits: {
      tierOptions: AI_QUALITY_TIERS.map((tier) => ({ value: tier, label: getAiQualityTierLabel(t, tier) })),
      tiers: workshop?.allowedTiers?.length ? workshop.allowedTiers : [...AI_QUALITY_TIERS],
      // As the server stores them, whatever order they were picked in.
      inOrder: (tiers: string[]): string[] => AI_QUALITY_TIERS.filter((tier) => tiers.includes(tier)),
      // At least one tier stays allowed: without any, nothing is saved.
      saveTiers: async (allowedTiers: string[]) => {
        if (allowedTiers.length === 0) return false;
        await update({ allowedTiers });
        return true;
      },
      images: workshop?.allowsImages ?? true,
      audio: workshop?.allowsAudio ?? true,
    },
    keyChoice,
    invites,
  };
}
