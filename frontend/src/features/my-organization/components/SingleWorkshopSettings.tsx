import { Alert, Badge, Card, Center, Chip, Group, Loader, Select, Stack, Tooltip } from "@mantine/core";
import { IconAlertCircle, IconKey, IconLink, IconMail, IconUser } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { GenericIconButton } from "@components/buttons";
import { FieldSize } from "@components/FieldSize";
import { TextLengthSelect, TextStyleSelect } from "@components/TextSettings";
import { SettingChoice, SettingSwitch } from "@components/SettingField";
import { CardTitle, HelperText, Label } from "@components/typography";
import { FeedbackFormSelect } from "@/features/feedback";
import { RuleEditor } from "@components/YouthProtectionRule";
import { normalizeAiQualityTier } from "@/common/lib/aiQualityTier";
import { useWorkshopSettings } from "../hooks/useWorkshopSettings";
import { AutoShareConfirmModal } from "./AutoShareConfirmModal";
import { ParticipantsList } from "./ParticipantsList";
import { PublicPageSettings } from "./PublicPageSettings";
import { WorkshopInviteModals } from "./WorkshopInviteModals";

interface SingleWorkshopSettingsProps {
  workshopId: string;
  institutionId: string;
  institutionName?: string;
  /** Shown inside another frame (a modal): no card of its own. */
  embedded?: boolean;
}

/** One workshop's settings: default key, AI tier, constraints, switches, feedback form, public page, participants. */
export function SingleWorkshopSettings({
  workshopId,
  institutionId,
  institutionName,
  embedded = false,
}: SingleWorkshopSettingsProps) {
  const { t } = useTranslation("common");
  const state = useWorkshopSettings(workshopId, institutionId);
  const { workshop, invites, keyChoice } = state;

  if (state.isLoading) {
    return (
      <Center py="xl">
        <Loader />
      </Center>
    );
  }

  if (state.isError || !workshop) {
    return (
      <Alert color="red" icon={<IconAlertCircle size={16} />} title={t("error")}>
        {t("myOrganization.workshops.loadError")}
      </Alert>
    );
  }

  const hasInvite = invites.hasUsableInvite(workshop);
  const linkLabel = hasInvite
    ? t("myOrganization.workshops.viewInviteLink")
    : t("myOrganization.workshops.createInviteLink");

  return (
    <>
      <Card
        shadow={embedded ? "none" : "sm"}
        padding={embedded ? 0 : "md"}
        // In a dialog nothing is cut off at an edge that does not show.
        style={embedded ? { overflow: "visible" } : undefined}
        radius="md"
        withBorder={!embedded}
      >
        {/* Workshop header info */}
        <Group justify="space-between" wrap="nowrap" gap="sm" mb="md">
          <Stack gap={2} style={{ minWidth: 0 }}>
            <CardTitle>{workshop.name}</CardTitle>
            <Group gap="xs">
              <Badge color={workshop.active ? "green" : "gray"} variant="light" size="sm">
                {workshop.active
                  ? t("myOrganization.workshops.active")
                  : t("myOrganization.workshops.inactive")}
              </Badge>
              <Group gap={4}>
                <IconUser size={14} color="var(--mantine-color-gray-6)" />
                <HelperText>{workshop.participants?.length || 0}</HelperText>
              </Group>
            </Group>
          </Stack>
          <Group gap="xs" wrap="nowrap">
            <Tooltip label={linkLabel}>
              <GenericIconButton
                icon={<IconLink size={18} />}
                color={hasInvite ? "blue" : "gray"}
                onClick={() => invites.openLink(workshop)}
                loading={invites.creatingLink}
                aria-label={linkLabel}
              />
            </Tooltip>
            <Tooltip label={t("myOrganization.workshops.inviteByEmail")}>
              <GenericIconButton
                icon={<IconMail size={18} />}
                onClick={() => invites.openEmail(workshop)}
                aria-label={t("myOrganization.workshops.inviteByEmail")}
              />
            </Tooltip>
          </Group>
        </Group>

        <Stack gap="md" pt="md" style={{ borderTop: "1px solid var(--mantine-color-gray-3)" }}>
          <FieldSize compact>
            {/* Default API Key Section */}
            <Stack gap="xs">
              <Group gap="xs">
                <IconKey size={14} />
                <Label>{t("myOrganization.workshops.defaultApiKey")}</Label>
              </Group>
              <SettingChoice stored={workshop.defaultApiKeyShareId || ""} onSave={(id) => keyChoice.choose(id || null)}>
                {(value, pick) => (
                  <Select
                    data={keyChoice.options}
                    value={value}
                    onChange={(id) => pick(id ?? "")}
                    placeholder={t("myOrganization.workshops.selectApiKey")}
                    aria-label={t("myOrganization.workshops.defaultApiKey")}
                    clearable
                  />
                )}
              </SettingChoice>
              <HelperText>{t("myOrganization.workshops.defaultApiKeyHint")}</HelperText>
            </Stack>

            {/* Workshop Settings Section */}
            <Stack gap="xs">
              <Label>{t("myOrganization.workshops.settings")}</Label>
              <HelperText>{t("myOrganization.workshops.aiQualityTierHint")}</HelperText>
              <SettingChoice
                stored={normalizeAiQualityTier(workshop.aiQualityTier)}
                onSave={(aiQualityTier) => state.update({ aiQualityTier })}
              >
                {(tier, pick) => (
                  <Select
                    label={t("aiQualityTier.label")}
                    data={state.aiQualityTierOptions}
                    value={tier}
                    onChange={(value) => pick(value ?? "")}
                  />
                )}
              </SettingChoice>
              <HelperText>{t("aiQualityTier.newSessionsOnly")}</HelperText>
              <Stack gap="xs">
                <Label>{t("myOrganization.workshops.limits.title")}</Label>
                <HelperText>{t("myOrganization.workshops.limits.hint")}</HelperText>
                <SettingChoice stored={state.limits.tiers} onSave={state.limits.saveTiers}>
                  {(tiers, pick) => (
                    <Chip.Group multiple value={tiers} onChange={(next) => pick(state.limits.inOrder(next))}>
                      <Group gap="xs">
                        {state.limits.tierOptions.map((tier) => (
                          <Chip key={tier.value} value={tier.value} size="sm">
                            {tier.label}
                          </Chip>
                        ))}
                      </Group>
                    </Chip.Group>
                  )}
                </SettingChoice>
                <SettingSwitch
                  label={t("myOrganization.workshops.limits.images")}
                  stored={state.limits.images}
                  onSave={(allowsImages) => state.update({ allowsImages })}
                />
                <SettingSwitch
                  label={t("myOrganization.workshops.limits.audio")}
                  stored={state.limits.audio}
                  onSave={(allowsAudio) => state.update({ allowsAudio })}
                />
              </Stack>
              <SettingChoice stored={workshop.textLength ?? "normal"} onSave={(textLength) => state.update({ textLength })}>
                {(length, pick) => <TextLengthSelect value={length} onChange={pick} />}
              </SettingChoice>
              <SettingChoice stored={workshop.textStyle ?? "normal"} onSave={(textStyle) => state.update({ textStyle })}>
                {(style, pick) => <TextStyleSelect value={style} onChange={pick} />}
              </SettingChoice>
              <HelperText>{t("myOrganization.workshops.tellingHint")}</HelperText>
              <RuleEditor
                label={t("myOrganization.workshops.promptConstraintsLabel")}
                placeholder={state.promptPlaceholder}
                description={t("myOrganization.workshops.promptConstraintsHint")}
                inheritLabel={t("myOrganization.workshops.promptConstraintsInherit")}
                saved={workshop.promptConstraints || ""}
                onSave={(promptConstraints) => state.update({ promptConstraints })}
              />
              <SettingSwitch
                label={t("myOrganization.workshops.showPublicGames")}
                stored={workshop.showPublicGames || false}
                onSave={(showPublicGames) => state.update({ showPublicGames })}
              />
              <SettingSwitch
                label={t("myOrganization.workshops.showOtherParticipantsGames")}
                description={t("myOrganization.workshops.showOtherParticipantsGamesHint")}
                stored={workshop.showOtherParticipantsGames !== false}
                onSave={(showOtherParticipantsGames) => state.update({ showOtherParticipantsGames })}
              />
              <SettingSwitch
                label={t("myOrganization.workshops.isPaused")}
                description={t("myOrganization.workshops.isPausedHint")}
                stored={workshop.isPaused || false}
                onSave={(isPaused) => state.update({ isPaused })}
                color="orange"
              />
              <SettingSwitch
                label={t("myOrganization.workshops.allowGameSharing")}
                description={t("myOrganization.workshops.allowGameSharingHint")}
                stored={workshop.allowGameSharing || false}
                onSave={(allowGameSharing) => state.update({ allowGameSharing })}
              />
              <SettingChoice
                stored={workshop.feedbackFormId ?? null}
                onSave={(id) => state.update({ feedbackFormId: id ?? "" })}
              >
                {(formId, pick) => (
                  <FeedbackFormSelect
                    label={t("myOrganization.workshops.feedbackForm")}
                    description={t("myOrganization.workshops.feedbackFormHint")}
                    value={formId}
                    onChange={pick}
                  />
                )}
              </SettingChoice>
            </Stack>
          </FieldSize>

          <PublicPageSettings workshop={workshop} onSave={state.update} />

          <ParticipantsList workshopId={workshop.id} />
        </Stack>
      </Card>

      <WorkshopInviteModals invites={invites} />

      <AutoShareConfirmModal
        opened={keyChoice.autoShareModal.opened}
        onClose={keyChoice.autoShareModal.close}
        onConfirm={keyChoice.autoShareModal.confirm}
        keyName={keyChoice.autoShareModal.keyName}
        orgName={institutionName ?? institutionId}
        isLoading={keyChoice.autoShareModal.loading}
        error={keyChoice.autoShareModal.error}
      />
    </>
  );
}
