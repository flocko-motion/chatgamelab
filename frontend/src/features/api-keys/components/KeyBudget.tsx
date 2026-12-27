import { Badge, Box, Group, Modal, Progress, Stack, TextInput } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, TextButton } from "@components/buttons";
import { ChangedField } from "@components/SettingField";
import { BodyText, HelperText } from "@components/typography";
import type { BudgetState } from "@/api/types";
import type { BudgetBar, KeyBudgetSummary, useKeyBudget } from "../hooks/useKeyBudget";

const stateColor: Record<BudgetState, string> = {
  open: "green",
  economical: "yellow",
  spent: "red",
};

/**
 * The month's spending as a bar, coloured by the state each part falls in,
 * with a tick where the economy amount lies.
 */
function SpendingBar({ bar, size }: { bar: BudgetBar; size: "sm" | "md" }) {
  return (
    <Box pos="relative" w="100%" aria-hidden>
      <Progress.Root size={size}>
        {bar.sections.map((section) => (
          <Progress.Section key={section.state} value={section.value} color={stateColor[section.state]} />
        ))}
      </Progress.Root>
      {bar.economyAt !== null && (
        <Box
          pos="absolute"
          top={-3}
          bottom={-3}
          left={`${bar.economyAt}%`}
          w={2}
          bg="yellow.7"
          style={{ transform: "translateX(-1px)" }}
        />
      )}
    </Box>
  );
}

/**
 * A key's budget on its card: its state, both amounts, what it spent this
 * month and what a turn costs on average.
 */
export function KeyBudgetBadge({ summary }: { summary: KeyBudgetSummary }) {
  const { t } = useTranslation("common");
  return (
    <Stack gap={4} align="flex-start" miw={160}>
      {summary.hasBudget ? (
        <>
          <Badge size="sm" variant="light" color={stateColor[summary.state]}>
            {t(`apiKeys.budget.state.${summary.state}`)}
          </Badge>
          {summary.bar && <SpendingBar bar={summary.bar} size="sm" />}
          <HelperText>{t("apiKeys.budget.amounts", { economy: summary.economy, stop: summary.stop })}</HelperText>
        </>
      ) : (
        <HelperText>{t("apiKeys.budget.none")}</HelperText>
      )}
      <HelperText>{t("apiKeys.budget.spentThisMonth", { spent: summary.spent })}</HelperText>
      {summary.turnCost && <HelperText>{t("apiKeys.budget.turnCost", { cost: summary.turnCost })}</HelperText>}
    </Stack>
  );
}

/** The dialog in which a key's owner sets its two monthly amounts. */
export function KeyBudgetModal({
  modal,
  keyName,
}: {
  modal: ReturnType<typeof useKeyBudget>["modal"];
  keyName: string;
}) {
  const { t } = useTranslation("common");
  const summary = modal.summary;
  return (
    <Modal
      opened={modal.opened}
      onClose={modal.close}
      title={t("apiKeys.budget.modal.title", { name: keyName })}
      size="md"
    >
      <Stack gap="md">
        <BodyText size="sm">{t("apiKeys.budget.modal.description")}</BodyText>
        <ChangedField changed={modal.economy.changed}>
          <TextInput
            label={t("apiKeys.budget.modal.economy")}
            description={t("apiKeys.budget.modal.economyHint")}
            value={modal.economy.value}
            onChange={(e) => modal.economy.set(e.currentTarget.value)}
            error={modal.economy.invalid ? t("apiKeys.budget.modal.invalid") : undefined}
            inputMode="numeric"
            rightSection="€"
          />
        </ChangedField>
        <ChangedField changed={modal.stop.changed}>
          <TextInput
            label={t("apiKeys.budget.modal.stop")}
            description={t("apiKeys.budget.modal.stopHint")}
            value={modal.stop.value}
            onChange={(e) => modal.stop.set(e.currentTarget.value)}
            error={
              modal.stop.invalid
                ? t("apiKeys.budget.modal.invalid")
                : modal.stop.belowEconomy
                  ? t("apiKeys.budget.modal.stopBelowEconomy")
                  : undefined
            }
            inputMode="numeric"
            rightSection="€"
          />
        </ChangedField>
        {summary && (
          <Stack gap={4}>
            <Group gap="xs">
              <BodyText size="sm">{t("apiKeys.budget.spentThisMonth", { spent: summary.spent })}</BodyText>
              {summary.hasBudget && (
                <Badge size="sm" variant="light" color={stateColor[summary.state]}>
                  {t(`apiKeys.budget.state.${summary.state}`)}
                </Badge>
              )}
            </Group>
            {modal.bar && <SpendingBar bar={modal.bar} size="md" />}
            <HelperText>{t("apiKeys.budget.estimated")}</HelperText>
            <HelperText>{t("apiKeys.budget.renews", { date: summary.renews })}</HelperText>
            <HelperText>
              {summary.turnCost
                ? t("apiKeys.budget.turnCost", { cost: summary.turnCost })
                : t("apiKeys.budget.noTurns")}
            </HelperText>
          </Stack>
        )}
        <Group justify="flex-end" mt="md">
          <TextButton onClick={modal.cancel}>{t("cancel")}</TextButton>
          <ActionButton onClick={modal.save} loading={modal.saving} disabled={!modal.valid}>
            {t("save")}
          </ActionButton>
        </Group>
      </Stack>
    </Modal>
  );
}
