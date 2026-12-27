import { Group, Modal } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, TextButton } from "@components/buttons";
import type { FeedbackPrompt } from "../hooks/useFeedbackPrompt";

/** Asks a player on the way out whether they want to give feedback; only its buttons close it. */
export function LeaveQuestion({ prompt, opened }: { prompt: FeedbackPrompt; opened: boolean }) {
  const { t } = useTranslation("common");

  return (
    <Modal
      opened={opened}
      onClose={prompt.leaveNow}
      title={t("feedback.player.leaveQuestion")}
      centered
      withCloseButton={false}
      closeOnClickOutside={false}
      closeOnEscape={false}
    >
      <Group justify="flex-end" gap="sm">
        <TextButton onClick={prompt.leaveNow}>{t("feedback.player.notNow")}</TextButton>
        <ActionButton onClick={prompt.giveFeedback}>{t("feedback.player.giveFeedback")}</ActionButton>
      </Group>
    </Modal>
  );
}
