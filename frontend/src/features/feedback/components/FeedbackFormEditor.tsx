import { Center, Group, Loader, Modal, NumberInput, Stack, Switch, TextInput } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useFeedbackForm } from "@/api/hooks";
import type { FeedbackFormView } from "@/api/types";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { ActionButton, CancelButton, TextButton } from "@components/buttons";
import { ErrorText, Label } from "@components/typography";
import { useFeedbackFormEditor } from "../hooks/useFeedbackFormEditor";
import type { EditorTarget } from "../hooks/useFeedbackFormsPage";
import { MAX_FORM_NAME } from "../lib/formDraft";
import { QuestionEditor } from "./QuestionEditor";

interface FeedbackFormEditorProps {
  /** What to edit; null: closed. */
  target: EditorTarget | null;
  onClose: () => void;
}

/** The feedback form editor, in a modal that only its buttons close, so no draft is lost by accident. */
export function FeedbackFormEditor({ target, onClose }: FeedbackFormEditorProps) {
  const { t } = useTranslation("common");
  const { isMobile } = useResponsiveDesign();
  return (
    <Modal
      opened={target !== null}
      onClose={onClose}
      title={target === "new" ? t("feedback.forms.create") : t("feedback.forms.edit")}
      size="lg"
      fullScreen={isMobile}
      closeOnClickOutside={false}
      closeOnEscape={false}
    >
      {target === "new" && <EditorFields onClose={onClose} />}
      {target !== null && target !== "new" && <ExistingForm id={target.id} onClose={onClose} />}
    </Modal>
  );
}

/** The form as it is now, a colleague may have changed it, then its fields. */
function ExistingForm({ id, onClose }: { id: string; onClose: () => void }) {
  const { t } = useTranslation("common");
  const { data: form, isError } = useFeedbackForm(id);
  if (form) return <EditorFields form={form} onClose={onClose} />;
  if (isError) return <ErrorText>{t("feedback.forms.loadError")}</ErrorText>;
  return (
    <Center py="xl">
      <Loader />
    </Center>
  );
}

function EditorFields({ form, onClose }: { form?: FeedbackFormView; onClose: () => void }) {
  const { t } = useTranslation("common");
  const editor = useFeedbackFormEditor(form, onClose);
  const { draft } = editor;

  return (
    <Stack gap="md">
      <TextInput
        label={t("feedback.editor.name")}
        placeholder={t("feedback.editor.namePlaceholder")}
        value={draft.name}
        onChange={(e) => editor.set({ name: e.currentTarget.value })}
        maxLength={MAX_FORM_NAME}
        required
      />

      <Stack gap="sm">
        <Label>{t("feedback.forms.questions")}</Label>
        {draft.questions.map((question, index) => (
          <QuestionEditor
            key={question.key}
            number={index + 1}
            question={question}
            actions={editor.question(index)}
          />
        ))}
        <Group>
          <TextButton onClick={editor.addQuestion} leftSection={<IconPlus size={16} />}>
            {t("feedback.editor.addQuestion")}
          </TextButton>
        </Group>
      </Stack>

      <NumberInput
        label={t("feedback.editor.timer")}
        description={t("feedback.editor.timerHint")}
        value={draft.timerMinutes ?? ""}
        onChange={(v) => editor.set({ timerMinutes: typeof v === "number" ? v : undefined })}
        min={1}
        allowDecimal={false}
        allowNegative={false}
        required
      />
      <Switch
        label={t("feedback.editor.leaveTrigger")}
        description={t("feedback.editor.leaveTriggerHint")}
        checked={draft.leaveTrigger}
        onChange={(e) => editor.set({ leaveTrigger: e.currentTarget.checked })}
      />

      <Group justify="flex-end">
        <CancelButton onClick={onClose}>{t("cancel")}</CancelButton>
        <ActionButton onClick={editor.save} disabled={!editor.complete} loading={editor.saving}>
          {t("feedback.editor.save")}
        </ActionButton>
      </Group>
    </Stack>
  );
}
