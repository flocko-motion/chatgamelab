import { Group, Modal, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, TextButton } from "@components/buttons";
import { LeadText, Label } from "@components/typography";
import { useIsTestVersion } from "../hooks/useIsTestVersion";
import { DISMISSED_MINUTES, LATER_MINUTES, type FeedbackPrompt } from "../hooks/useFeedbackPrompt";

/** Asks a player in the middle of the game whether they want to give feedback now, later or not at all; a click beside it puts it off. */
export function TimerQuestion({ prompt, opened }: { prompt: FeedbackPrompt; opened: boolean }) {
  const { t } = useTranslation("common");
  const isTestVersion = useIsTestVersion();

  return (
    <Modal
      opened={opened}
      onClose={() => prompt.askLater(DISMISSED_MINUTES)}
      title={t("feedback.player.askTitle")}
      size="sm"
      centered
      closeButtonProps={{ "aria-label": t("close") }}
    >
      <Stack gap="md">
        <LeadText>{isTestVersion ? t("feedback.player.askTestVersion") : t("feedback.player.ask")}</LeadText>
        <ActionButton onClick={prompt.accept} fullWidth>
          {t("feedback.player.askYes")}
        </ActionButton>
        <Group justify="center" gap="xs">
          <Label>{t("feedback.player.later")}</Label>
          {LATER_MINUTES.map((minutes) => (
            <TextButton key={minutes} size="xs" onClick={() => prompt.askLater(minutes)}>
              {t("feedback.player.minutes", { minutes })}
            </TextButton>
          ))}
        </Group>
        <Group justify="center">
          <TextButton size="xs" onClick={prompt.decline}>
            {t("feedback.player.decline")}
          </TextButton>
        </Group>
      </Stack>
    </Modal>
  );
}
