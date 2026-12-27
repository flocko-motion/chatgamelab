import { Group, Modal, Stack } from "@mantine/core";
import { notifications } from "@mantine/notifications";
import { useTranslation } from "react-i18next";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { TextButton } from "@components/buttons";
import { Label } from "@components/typography";
import { LATER_MINUTES } from "../hooks/useFeedbackPrompt";
import type { PlayerFeedback } from "../hooks/usePlayerFeedback";
import { FeedbackFields } from "./FeedbackFields";

/** The feedback form over the running game, in a modal that only its buttons close. */
export function PlayerFeedbackForm({ feedback, opened }: { feedback: PlayerFeedback; opened: boolean }) {
  const { t } = useTranslation("common");
  const { isMobile } = useResponsiveDesign();
  const { writing, prompt, dismiss } = feedback;
  const { trigger } = prompt;

  const onSaved = () => {
    notifications.show({ message: t("feedback.player.thanks"), color: "green" });
    prompt.close();
  };

  return (
    <Modal
      opened={opened}
      onClose={dismiss}
      title={t("feedback.player.title")}
      size="lg"
      fullScreen={isMobile}
      withCloseButton={false}
      closeOnClickOutside={false}
      closeOnEscape={false}
    >
      {trigger && (
        <Stack gap="md">
          <FeedbackFields writing={writing} trigger={trigger} onSaved={onSaved}>
            {trigger === "button" && <TextButton onClick={dismiss}>{t("cancel")}</TextButton>}
            {trigger === "timer" && (
              <TextButton onClick={prompt.decline}>{t("feedback.player.decline")}</TextButton>
            )}
            {trigger === "leaving" && (
              <TextButton onClick={dismiss}>{t("feedback.player.leaveWithout")}</TextButton>
            )}
          </FeedbackFields>

          {trigger === "timer" && (
            <Group justify="flex-end" gap="xs">
              <Label>{t("feedback.player.later")}</Label>
              {LATER_MINUTES.map((minutes) => (
                <TextButton key={minutes} size="xs" onClick={() => prompt.askLater(minutes)}>
                  {t("feedback.player.minutes", { minutes })}
                </TextButton>
              ))}
            </Group>
          )}
        </Stack>
      )}
    </Modal>
  );
}
