import { Card, Group, Select, Stack, Switch, Textarea, TextInput } from "@mantine/core";
import { IconArrowDown, IconArrowUp, IconPlus, IconX } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { DeleteIconButton, GenericIconButton, TextButton } from "@components/buttons";
import { HelperText, Label } from "@components/typography";
import type { QuestionActions } from "../hooks/useFeedbackFormEditor";
import {
  MAX_OPTION,
  MAX_QUESTION,
  optionsProblem,
  QUESTION_KINDS,
  type QuestionDraft,
} from "../lib/formDraft";

interface QuestionEditorProps {
  /** Its place in the form, from 1. */
  number: number;
  question: QuestionDraft;
  actions: QuestionActions;
}

/** One question of a feedback form: its wording, how it is answered, its options. */
export function QuestionEditor({ number, question, actions }: QuestionEditorProps) {
  const { t } = useTranslation("common");
  const problem = optionsProblem(question);

  return (
    <Card withBorder radius="md" padding="sm">
      <Stack gap="sm">
        <Group justify="space-between" wrap="nowrap">
          <Label>{t("feedback.editor.question", { number })}</Label>
          <Group gap={4} wrap="nowrap">
            <GenericIconButton
              icon={<IconArrowUp size={16} />}
              onClick={actions.moveUp}
              disabled={!actions.moveUp}
              aria-label={t("feedback.editor.moveUp")}
            />
            <GenericIconButton
              icon={<IconArrowDown size={16} />}
              onClick={actions.moveDown}
              disabled={!actions.moveDown}
              aria-label={t("feedback.editor.moveDown")}
            />
            <DeleteIconButton
              onClick={actions.remove}
              aria-label={t("feedback.editor.removeQuestion")}
            />
          </Group>
        </Group>

        <Textarea
          label={t("feedback.editor.questionText")}
          value={question.text}
          onChange={(e) => actions.set({ text: e.currentTarget.value })}
          maxLength={MAX_QUESTION}
          autosize
          minRows={1}
          required
        />
        <Select
          label={t("feedback.editor.kind")}
          data={QUESTION_KINDS.map((kind) => ({
            value: kind,
            label: t(`feedback.editor.kinds.${kind}`),
          }))}
          value={question.kind}
          onChange={(value) => {
            const kind = QUESTION_KINDS.find((k) => k === value);
            if (kind) actions.set({ kind });
          }}
          allowDeselect={false}
        />

        {question.kind !== "text" && (
          <Stack gap="xs">
            <Label>{t("feedback.editor.options")}</Label>
            {question.options.map((option, index) => (
              <Group key={option.key} gap="xs" wrap="nowrap" align="flex-end">
                <TextInput
                  label={t("feedback.editor.option", { number: index + 1 })}
                  value={option.text}
                  onChange={(e) => actions.setOption(option.key, e.currentTarget.value)}
                  maxLength={MAX_OPTION}
                  style={{ flex: 1 }}
                />
                <GenericIconButton
                  icon={<IconX size={16} />}
                  onClick={() => actions.removeOption(option.key)}
                  aria-label={t("feedback.editor.removeOption")}
                />
              </Group>
            ))}
            {problem && <HelperText c="orange.8">{t(`feedback.editor.problems.${problem}`)}</HelperText>}
            <Group>
              <TextButton onClick={actions.addOption} leftSection={<IconPlus size={14} />} size="xs">
                {t("feedback.editor.addOption")}
              </TextButton>
            </Group>
          </Stack>
        )}

        <Switch
          size="sm"
          label={t("feedback.editor.remember")}
          description={t("feedback.editor.rememberHint")}
          checked={question.remember}
          onChange={(e) => actions.set({ remember: e.currentTarget.checked })}
        />
      </Stack>
    </Card>
  );
}
