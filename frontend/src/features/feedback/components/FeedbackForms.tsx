import { Badge, Card, Group, Loader, Modal, Stack, Tooltip } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import type { FeedbackFormListSort } from "@/api/hooks";
import type { FeedbackFormView } from "@/api/types";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { formatDate } from "@/common/lib/formatters";
import { ListTable, type ListColumn } from "@components/ListTable";
import {
  ActionButton,
  CancelButton,
  DangerButton,
  DeleteIconButton,
  EditIconButton,
  PlusIconButton,
} from "@components/buttons";
import { BodyText, ErrorText, HelperText, ItemTitle } from "@components/typography";
import { useFeedbackFormsPage, type FeedbackFormsPageState } from "../hooks/useFeedbackFormsPage";
import type { FeedbackFormListPreset } from "../lib/feedbackFormListPresets";
import { FeedbackFormEditor } from "./FeedbackFormEditor";

interface FeedbackFormsProps {
  preset: FeedbackFormListPreset;
  /** The form in use, marked in the list. */
  activeId?: string;
  /** Inside a settings card: no toolbar. */
  compact?: boolean;
}

/** A list of feedback forms: create one, open one to edit it, delete one. */
export function FeedbackForms({ preset, activeId, compact }: FeedbackFormsProps) {
  const { t, i18n } = useTranslation("common");
  const { isMobile } = useResponsiveDesign();
  const { list, narrowed, editor, deletion } = useFeedbackFormsPage(preset);

  const name = (form: FeedbackFormView) => (
    <Group gap="xs">
      <ItemTitle>{form.name}</ItemTitle>
      {form.id === activeId && (
        <Badge size="xs" variant="light" color="green">
          {t("feedback.forms.active")}
        </Badge>
      )}
    </Group>
  );
  const modified = (form: FeedbackFormView) => formatDate(form.modifiedAt, i18n.language);
  const actions = (form: FeedbackFormView) => (
    <Group gap="xs" wrap="nowrap" justify="flex-end">
      {form.mayEdit && (
        <EditIconButton onClick={() => editor.edit(form)} aria-label={t("feedback.forms.edit")} />
      )}
      {form.mayDelete && (
        <DeleteIconButton onClick={() => deletion.ask(form)} aria-label={t("feedback.forms.delete")} />
      )}
    </Group>
  );

  const columns: ListColumn<FeedbackFormView, FeedbackFormListSort>[] = [
    { key: "name", header: t("feedback.forms.name"), sortBy: "name", render: name },
    {
      key: "questions",
      header: t("feedback.forms.questions"),
      width: 110,
      visibleFrom: "md",
      render: (form) => <HelperText>{form.questions.length}</HelperText>,
    },
    {
      key: "responses",
      header: t("feedback.forms.responses"),
      sortBy: "responseCount",
      width: 130,
      render: (form) => <HelperText>{form.responseCount}</HelperText>,
    },
    {
      key: "modified",
      header: t("feedback.forms.modified"),
      sortBy: "modifiedAt",
      width: 130,
      visibleFrom: "md",
      render: (form) => <HelperText>{modified(form)}</HelperText>,
    },
    { key: "actions", header: "", interactive: true, width: 100, render: actions },
  ];

  const renderCard = (form: FeedbackFormView) => (
    <Card withBorder padding="sm" radius="md">
      <Group justify="space-between" wrap="nowrap" align="flex-start">
        <Stack gap={4} style={{ minWidth: 0 }}>
          {name(form)}
          <HelperText>
            {t("feedback.forms.summary", {
              questions: form.questions.length,
              responses: form.responseCount,
            })}
          </HelperText>
        </Stack>
        {actions(form)}
      </Group>
    </Card>
  );

  const create =
    isMobile && !compact ? (
      <Tooltip label={t("feedback.forms.create")} withArrow>
        <PlusIconButton
          onClick={editor.create}
          variant="filled"
          aria-label={t("feedback.forms.create")}
        />
      </Tooltip>
    ) : (
      <ActionButton onClick={editor.create} leftSection={<IconPlus size={18} />}>
        {t("feedback.forms.create")}
      </ActionButton>
    );

  return (
    <Stack gap="md">
      <ListTable
        compact={compact}
        list={list}
        columns={columns}
        getRowKey={(form) => form.id}
        renderCard={renderCard}
        onRowClick={(form) => form.mayEdit && editor.edit(form)}
        actions={create}
        empty={{ title: narrowed ? t("feedback.forms.noResults") : t("feedback.forms.empty") }}
        errorMessage={t("feedback.forms.loadError")}
      />
      {/* The compact list has no toolbar to hold it. */}
      {compact && <Group>{create}</Group>}

      <FeedbackFormEditor target={editor.target} onClose={editor.close} />
      <DeleteFormModal deletion={deletion} />
    </Stack>
  );
}

/** Asks before a form goes, naming the responses that go with it. */
function DeleteFormModal({ deletion }: { deletion: FeedbackFormsPageState["deletion"] }) {
  const { t } = useTranslation("common");
  const { form, responseCount } = deletion;
  return (
    <Modal opened={!!form} onClose={deletion.close} title={t("feedback.forms.deleteTitle")}>
      <Stack gap="md">
        <BodyText size="sm">{t("feedback.forms.deleteConfirm", { name: form?.name ?? "" })}</BodyText>
        {deletion.failed ? (
          <ErrorText>{t("feedback.forms.loadError")}</ErrorText>
        ) : responseCount === undefined ? (
          <Loader size="xs" />
        ) : (
          responseCount > 0 && (
            <ErrorText>{t("feedback.forms.deleteResponses", { responses: responseCount })}</ErrorText>
          )
        )}
        <Group justify="flex-end">
          <CancelButton onClick={deletion.close}>{t("cancel")}</CancelButton>
          <DangerButton
            onClick={deletion.confirm}
            disabled={responseCount === undefined}
            loading={deletion.pending}
          >
            {t("feedback.forms.delete")}
          </DangerButton>
        </Group>
      </Stack>
    </Modal>
  );
}
