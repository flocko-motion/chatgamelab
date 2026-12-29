import { Modal } from "@mantine/core";
import { notifications } from "@mantine/notifications";
import { useTranslation } from "react-i18next";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { TextButton } from "@components/buttons";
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
        <FeedbackFields writing={writing} trigger={trigger} onSaved={onSaved}>
          <TextButton onClick={dismiss}>
            {trigger === "leaving" ? t("feedback.player.leaveWithout") : t("cancel")}
          </TextButton>
        </FeedbackFields>
      )}
    </Modal>
  );
}
