import { Checkbox, Group, Modal, Stack } from "@mantine/core";
import { notifications } from "@mantine/notifications";
import { useTranslation } from "react-i18next";
import type { FeedbackTrigger } from "@/api/types";
import { getErrorText } from "@/common/lib/errorHelpers";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { ActionButton, TextButton } from "@components/buttons";
import { TextWithLinks } from "@components/TextWithLinks";
import { ErrorText, HelperText, Label } from "@components/typography";
import { LATER_MINUTES } from "../hooks/useFeedbackPrompt";
import type { PlayerFeedback } from "../hooks/usePlayerFeedback";
import { AnswerField } from "./AnswerField";

/** The feedback form over the running game, in a modal that only its buttons close. */
export function PlayerFeedbackForm({ feedback, opened }: { feedback: PlayerFeedback; opened: boolean }) {
  const { t } = useTranslation("common");
  const { isMobile } = useResponsiveDesign();
  const { trigger } = feedback.prompt;

  return (
    <Modal
      opened={opened}
      onClose={feedback.dismiss}
      title={t("feedback.player.title")}
      size="lg"
      fullScreen={isMobile}
      withCloseButton={false}
      closeOnClickOutside={false}
      closeOnEscape={false}
    >
      {trigger && <FormFields feedback={feedback} trigger={trigger} />}
    </Modal>
  );
}

function FormFields({ feedback, trigger }: { feedback: PlayerFeedback; trigger: FeedbackTrigger }) {
  const { t } = useTranslation("common");
  const { form, prompt, draft: writing } = feedback;
  const { draft, problem } = writing;
  if (!form) return null;

  const save = () =>
    writing.save(trigger, () => {
      notifications.show({ message: t("feedback.player.thanks"), color: "green" });
      prompt.close();
    });

  return (
    <Stack gap="md">
      <HelperText c="gray.7">{feedback.privacyNote}</HelperText>

      {form.questions.map((question) => (
        <AnswerField
          key={question.id}
          question={question}
          values={draft.answers[question.id] ?? []}
          onChange={(values) => writing.setAnswer(question.id, values)}
        />
      ))}

      <Checkbox
        label={t("feedback.player.includeSession")}
        checked={draft.includeSession}
        onChange={(e) => writing.setIncludeSession(e.currentTarget.checked)}
      />
      {draft.includeSession && (
        <Checkbox
          ml="xl"
          label={<TextWithLinks size="sm">{feedback.consentText}</TextWithLinks>}
          description={t("feedback.player.consentNeeded")}
          checked={draft.consent}
          onChange={(e) => writing.setConsent(e.currentTarget.checked)}
        />
      )}

      {problem && (
        <ErrorText>
          {problem === "failed" ? t("feedback.player.saveFailed") : getErrorText(problem).message}
        </ErrorText>
      )}

      <Group justify="flex-end">
        {trigger === "button" && <TextButton onClick={feedback.dismiss}>{t("cancel")}</TextButton>}
        {trigger === "timer" && (
          <TextButton onClick={prompt.decline}>{t("feedback.player.decline")}</TextButton>
        )}
        {trigger === "leaving" && (
          <TextButton onClick={feedback.dismiss}>{t("feedback.player.leaveWithout")}</TextButton>
        )}
        <ActionButton onClick={save} loading={writing.saving}>
          {t("feedback.player.save")}
        </ActionButton>
      </Group>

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
  );
}
