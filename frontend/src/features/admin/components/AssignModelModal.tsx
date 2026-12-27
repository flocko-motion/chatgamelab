import { useState } from "react";
import { Alert, Group, Modal, SegmentedControl, Select, Stack } from "@mantine/core";
import { IconCircleCheck, IconCircleX, IconPlayerPlay } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { ActionButton, CancelButton, GenericButtonWithText, TextButton } from "@components/buttons";
import { ChangedField } from "@components/SettingField";
import { BodyText, HelperText, Label } from "@components/typography";
import { getAiQualityTierLabel } from "@/common/lib/aiQualityTier";
import { formatEuros } from "@/common/lib/formatters";
import type { EngineModelsPlatform } from "@/api/types";
import { useConfirmLeave, useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import { IMAGE_QUALITIES, type EngineModelsPage, type SlotDraft } from "../hooks/useEngineModelsPage";

/**
 * Assigns a model to a tier's task: a model of the table that fits the task,
 * probed before it is saved if the admin likes; or the task's default back.
 */
export function AssignModelModal({
  page,
  draft,
  platform,
  onClose,
}: {
  page: EngineModelsPage;
  draft: SlotDraft | null;
  platform?: EngineModelsPlatform;
  onClose: () => void;
}) {
  const { t } = useTranslation("common");
  const slot = draft?.slot;
  const confirmLeave = useConfirmLeave();
  const close = async () => {
    if (await confirmLeave()) onClose();
  };
  return (
    <Modal opened={!!draft} onClose={close} title={t("serverSettings.models.assign.title")} centered>
      {draft && slot && platform && (
        <Stack gap="sm">
          <BodyText size="sm">
            {t("serverSettings.models.assign.where", {
              task: t(`serverSettings.models.types.${slot.type}`),
              tier: getAiQualityTierLabel(t, slot.tier),
            })}
          </BodyText>
          <AssignForm key={`${slot.tier}/${slot.type}`} page={page} draft={draft} platform={platform} onClose={onClose} />
        </Stack>
      )}
    </Modal>
  );
}

function AssignForm({
  page,
  draft,
  platform,
  onClose,
}: {
  page: EngineModelsPage;
  draft: SlotDraft;
  platform: EngineModelsPlatform;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation("common");
  const { slot } = draft;
  const [model, setModel] = useState(slot.model);
  const [quality, setQuality] = useState(slot.quality ?? "");
  const picture = slot.type === "image";
  const modelChanged = model !== slot.model;
  const qualityChanged = quality !== (slot.quality ?? "");
  const unchanged = !modelChanged && !qualityChanged;
  useUnsavedChanges(!unchanged && !page.saving);
  const choices = page.choices(platform, slot.type);
  const result = page.probeResult(platform.id, slot.type, model);

  const save = async () => {
    try {
      await page.assign(platform.id, slot, model, picture ? quality : undefined);
      onClose();
    } catch {
      // the refusal shows below
    }
  };
  const reset = async () => {
    try {
      await page.resetSlot(platform.id, slot);
      onClose();
    } catch {
      // the refusal shows below
    }
  };

  return (
    <Stack gap="md">
      <ChangedField changed={modelChanged}>
        <Select
          label={t("serverSettings.models.assign.model")}
          description={t("serverSettings.models.assign.modelHint", { model: slot.default })}
          data={choices}
          value={model}
          onChange={(v) => v && setModel(v)}
          searchable
          allowDeselect={false}
        />
      </ChangedField>

      {picture && (
        <Stack gap={4}>
          <Label>{t("serverSettings.models.assign.quality")}</Label>
          <ChangedField changed={qualityChanged} choice>
            <SegmentedControl
              value={quality}
              onChange={setQuality}
              data={IMAGE_QUALITIES.map((q) => ({ value: q, label: t(`serverSettings.models.quality.${q}`) }))}
            />
          </ChangedField>
          <HelperText size="xs">
            {t("serverSettings.models.assign.qualityHint", {
              quality: t(`serverSettings.models.quality.${slot.defaultQuality ?? "low"}`),
            })}
          </HelperText>
        </Stack>
      )}

      <Group gap="sm" wrap="wrap">
        {page.probeable(slot.type) ? (
          <GenericButtonWithText
            icon={<IconPlayerPlay size={16} />}
            variant="default"
            size="sm"
            loading={page.isProbing(platform.id, slot.type, model)}
            onClick={() => void page.probe(platform.id, slot.type, model)}
          >
            {t("serverSettings.models.probe.button")}
          </GenericButtonWithText>
        ) : (
          <HelperText size="xs">{t("serverSettings.models.probe.none")}</HelperText>
        )}
        {result &&
          (result.answers ? (
            <Group gap={4}>
              <IconCircleCheck size={16} color="var(--mantine-color-green-6)" />
              <HelperText size="xs" c="green">
                {result.priced
                  ? t("serverSettings.models.probe.answers", { cost: formatEuros(result.costEur, i18n.language) })
                  : t("serverSettings.models.probe.answersUnpriced")}
              </HelperText>
            </Group>
          ) : (
            <Group gap={4} wrap="nowrap">
              <IconCircleX size={16} color="var(--mantine-color-red-6)" />
              <HelperText size="xs" c="red">
                {t("serverSettings.models.probe.failed", { message: result.message ?? "" })}
              </HelperText>
            </Group>
          ))}
      </Group>

      {page.assignError !== null && (
        <Alert color="red" title={t("serverSettings.models.refused")}>
          <BodyText size="sm">{page.assignError}</BodyText>
        </Alert>
      )}

      <Group justify="space-between" wrap="wrap">
        <TextButton onClick={() => void reset()} disabled={!page.slotChanged(slot)}>
          {t("serverSettings.models.assign.reset")}
        </TextButton>
        <Group gap="sm">
          <CancelButton onClick={onClose}>{t("cancel")}</CancelButton>
          <ActionButton onClick={() => void save()} loading={page.saving} disabled={unchanged}>
            {t("save")}
          </ActionButton>
        </Group>
      </Group>
    </Stack>
  );
}
