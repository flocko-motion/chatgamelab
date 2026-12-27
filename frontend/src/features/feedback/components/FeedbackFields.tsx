import type { ReactNode } from "react";
import { Checkbox, Group, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { FeedbackTrigger } from "@/api/types";
import { getErrorText } from "@/common/lib/errorHelpers";
import { ActionButton } from "@components/buttons";
import { TextWithLinks } from "@components/TextWithLinks";
import { ErrorText, HelperText } from "@components/typography";
import type { FeedbackWriting } from "../hooks/useFeedbackWriting";
import { AnswerField } from "./AnswerField";

interface FeedbackFieldsProps {
  writing: FeedbackWriting;
  /** What opened the form. */
  trigger: FeedbackTrigger;
  onSaved: () => void;
  /** The way out without saving, beside the save button. */
  children?: ReactNode;
}

/** A feedback form as the player fills it in: its questions, sharing the session, and saving. */
export function FeedbackFields({ writing, trigger, onSaved, children }: FeedbackFieldsProps) {
  const { t } = useTranslation("common");
  const { form, draft } = writing;
  const { answers, includeSession, consent } = draft.draft;
  if (!form) return null;

  return (
    <Stack gap="md">
      <HelperText c="gray.7">{writing.privacyNote}</HelperText>

      {form.questions.map((question) => (
        <AnswerField
          key={question.id}
          question={question}
          values={answers[question.id] ?? []}
          onChange={(values) => draft.setAnswer(question.id, values)}
        />
      ))}

      <Checkbox
        label={t("feedback.player.includeSession")}
        checked={includeSession}
        onChange={(e) => draft.setIncludeSession(e.currentTarget.checked)}
      />
      {includeSession && (
        <Checkbox
          ml="xl"
          label={<TextWithLinks size="sm">{writing.consentText}</TextWithLinks>}
          description={t("feedback.player.consentNeeded")}
          checked={consent}
          onChange={(e) => draft.setConsent(e.currentTarget.checked)}
        />
      )}

      {draft.problem && (
        <ErrorText>
          {draft.problem === "failed" ? t("feedback.player.saveFailed") : getErrorText(draft.problem).message}
        </ErrorText>
      )}

      <Group justify="flex-end">
        {children}
        <ActionButton onClick={() => draft.save(trigger, onSaved)} loading={draft.saving}>
          {t("feedback.player.save")}
        </ActionButton>
      </Group>
    </Stack>
  );
}
