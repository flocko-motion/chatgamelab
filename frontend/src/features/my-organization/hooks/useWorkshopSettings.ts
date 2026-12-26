import { useTranslation } from "react-i18next";
import {
  useOrganisation,
  useSetWorkshopApiKey,
  useSetWorkshopFeedbackForm,
  useUpdateWorkshop,
  useWorkshop,
} from "@/api/hooks";
import { handleApiError } from "@/api/client";
import { AI_QUALITY_TIERS, getAiQualityTierLabel, getAiQualityTierOptions } from "@/common/lib/aiQualityTier";
import { useAuth } from "@/providers/AuthProvider";
import { useOrgKeyChoice } from "./useOrgKeyChoice";
import { useWorkshopInvites } from "./useWorkshopInvites";

export interface WorkshopSettingsChange {
  showPublicGames?: boolean;
  showOtherParticipantsGames?: boolean;
  aiQualityTier?: string;
  promptConstraints?: string;
  isPaused?: boolean;
  allowGameSharing?: boolean;
  /** The tiers the workshop allows, on whichever key pays; empty: every tier. */
  allowedTiers?: string[];
  allowsImages?: boolean;
  allowsAudio?: boolean;
}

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
  const setFeedbackForm = useSetWorkshopFeedbackForm();

  const keyChoice = useOrgKeyChoice({
    institutionId,
    apply: (apiKeyShareId) => setWorkshopApiKey.mutateAsync({ workshopId, apiKeyShareId }),
    applying: setWorkshopApiKey.isPending,
    emptyLabel: t("myOrganization.workshops.noDefaultApiKey"),
  });
  const invites = useWorkshopInvites();

  const update = async (change: WorkshopSettingsChange) => {
    if (!workshop) return;
    await updateWorkshop.mutateAsync({
      id: workshop.id,
      name: workshop.name || "",
      active: workshop.active || false,
      public: workshop.public || false,
      showPublicGames: change.showPublicGames ?? workshop.showPublicGames ?? false,
      showOtherParticipantsGames:
        change.showOtherParticipantsGames ?? workshop.showOtherParticipantsGames ?? true,
      aiQualityTier: change.aiQualityTier ?? workshop.aiQualityTier ?? undefined,
      promptConstraints: change.promptConstraints ?? workshop.promptConstraints ?? undefined,
      isPaused: change.isPaused ?? workshop.isPaused ?? false,
      allowGameSharing: change.allowGameSharing ?? workshop.allowGameSharing ?? false,
      allowedTiers: change.allowedTiers,
      allowsImages: change.allowsImages,
      allowsAudio: change.allowsAudio,
    });
    // The workshop's settings also sit in the caller's role (role.workshop).
    retryBackendFetch();
  };

  /** Saves the workshop's own youth-protection rule; empty for the organisation's. */
  const savePromptConstraints = async (value: string) => {
    try {
      await update({ promptConstraints: value });
    } catch (error) {
      handleApiError(error as Error);
      throw error;
    }
  };

  return {
    workshop,
    isLoading,
    isError,
    update,
    savePromptConstraints,
    updating: updateWorkshop.isPending,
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
      // At least one tier stays allowed.
      setTiers: (tiers: string[]) => {
        if (tiers.length > 0) void update({ allowedTiers: tiers });
      },
      images: workshop?.allowsImages ?? true,
      setImages: (on: boolean) => void update({ allowsImages: on }),
      audio: workshop?.allowsAudio ?? true,
      setAudio: (on: boolean) => void update({ allowsAudio: on }),
    },
    keyChoice,
    settingKey: setWorkshopApiKey.isPending,
    setFeedbackForm: (formId: string | null) => setFeedbackForm.mutate({ workshopId, formId }),
    settingFeedbackForm: setFeedbackForm.isPending,
    invites,
    /** The public page was saved: its settings also sit in the caller's role. */
    onPublicPageSaved: retryBackendFetch,
  };
}
