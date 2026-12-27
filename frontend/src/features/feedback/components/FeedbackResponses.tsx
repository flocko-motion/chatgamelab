import { Badge, Card, Group, Skeleton, Stack, Tooltip } from "@mantine/core";
import { modals } from "@mantine/modals";
import { IconDownload } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useFeedbackResponseChoices, type FeedbackResponseListSort } from "@/api/hooks";
import type { FeedbackResponseChoicesView, FeedbackResponseView } from "@/api/types";
import { formatDateTime } from "@/common/lib/formatters";
import { useResponsiveDesign } from "@/common/hooks/useResponsiveDesign";
import { ListTable, type ListColumn } from "@components/ListTable";
import {
  DeleteButtonWithText,
  DeleteIconButton,
  ExportButtonWithText,
  GenericIconButton,
} from "@components/buttons";
import { BodyText, ErrorText, HelperText } from "@components/typography";
import { useFeedbackList } from "../hooks/useFeedbackList";
import {
  FEEDBACK_COLUMNS,
  type FeedbackColumnKey,
  type FeedbackListScope,
} from "../lib/feedbackListPresets";
import { FeedbackResponseText } from "./FeedbackResponseText";

type FeedbackColumn = ListColumn<FeedbackResponseView, FeedbackResponseListSort>;

/**
 * The feedback responses the caller may read, an admin's with the debug
 * snapshots: filtered by form, workshop and time, each opening as text, deleted
 * singly or as filtered, and downloaded.
 */
export function FeedbackResponses({ scope }: { scope: FeedbackListScope }) {
  const { t } = useTranslation("common");
  const choices = useFeedbackResponseChoices();
  // The list waits for what its filters know: a filter in the URL would
  // otherwise count as unknown, and the list show more than it says.
  if (!choices.isFetchedAfterMount) return <Skeleton height={300} radius="md" />;
  if (!choices.data) return <ErrorText>{t("feedback.responses.loadError")}</ErrorText>;
  return <FeedbackList choices={choices.data} scope={scope} />;
}

function FeedbackList({
  choices,
  scope,
}: {
  choices: FeedbackResponseChoicesView;
  scope: FeedbackListScope;
}) {
  const { t, i18n } = useTranslation("common");
  const { isMobile } = useResponsiveDesign();
  const state = useFeedbackList(choices, scope);
  const { list } = state;

  const formName = (r: FeedbackResponseView) => r.form?.name ?? t("feedback.responses.snapshot");
  const time = (r: FeedbackResponseView) => formatDateTime(r.createdAt, i18n.language);
  const labels = { confirm: t("delete"), cancel: t("cancel") };

  const requestDelete = (r: FeedbackResponseView) =>
    modals.openConfirmModal({
      title: t("feedback.responses.deleteOne.title"),
      children: (
        <BodyText size="sm">
          {t("feedback.responses.deleteOne.message", { game: r.game.name, time: time(r) })}
        </BodyText>
      ),
      labels,
      confirmProps: { color: "red" },
      onConfirm: () => state.deleteOne(r.id),
    });

  const requestDeleteAll = () =>
    state.deleteAll((count, onConfirm) =>
      modals.openConfirmModal({
        title: t("feedback.responses.deleteAll.title"),
        children: (
          <BodyText size="sm">{t("feedback.responses.deleteAll.message", { count })}</BodyText>
        ),
        labels,
        confirmProps: { color: "red" },
        onConfirm,
      }),
    );

  const sharedBadge = (r: FeedbackResponseView) =>
    r.sessionShared ? (
      <Badge size="sm" variant="light" color="green">
        {t("feedback.responses.shared")}
      </Badge>
    ) : null;

  const deleteButton = (r: FeedbackResponseView) =>
    r.mayDelete && (
      <Tooltip label={t("feedback.responses.deleteOne.title")} withArrow>
        <DeleteIconButton
          onClick={() => requestDelete(r)}
          loading={state.isDeleting(r.id)}
          aria-label={t("feedback.responses.deleteOne.title")}
        />
      </Tooltip>
    );

  const text = (value: string | undefined) => <BodyText size="sm">{value || "-"}</BodyText>;
  const columns: Record<FeedbackColumnKey, FeedbackColumn> = {
    time: {
      key: "time",
      header: t("feedback.responses.time"),
      sortBy: "createdAt",
      render: (r) => text(time(r)),
    },
    form: {
      key: "form",
      header: t("feedback.responses.form"),
      sortBy: "form",
      render: (r) => text(formName(r)),
    },
    organisation: {
      key: "organisation",
      header: t("feedback.responses.organisation"),
      visibleFrom: "md",
      render: (r) => text(r.institution?.name),
    },
    workshop: {
      key: "workshop",
      header: t("feedback.responses.workshop"),
      sortBy: "workshop",
      render: (r) => text(r.workshop?.name),
    },
    game: {
      key: "game",
      header: t("feedback.responses.game"),
      sortBy: "game",
      render: (r) => text(r.game.name),
    },
    shared: {
      key: "shared",
      header: t("feedback.responses.session"),
      render: (r) => sharedBadge(r) ?? text(undefined),
    },
    actions: {
      key: "actions",
      header: t("actions"),
      width: 90,
      interactive: true,
      render: deleteButton,
    },
  };

  const renderCard = (r: FeedbackResponseView) => (
    <Card withBorder padding="sm" radius="md">
      <Stack gap="xs">
        <Group justify="space-between" wrap="nowrap">
          <BodyText size="sm" fw={600}>
            {r.game.name}
          </BodyText>
          {sharedBadge(r)}
        </Group>
        <HelperText>
          {[formName(r), scope === "all" ? r.institution?.name : undefined, r.workshop?.name]
            .filter(Boolean)
            .join(" · ")}
        </HelperText>
        <Group justify="space-between">
          <HelperText>{time(r)}</HelperText>
          {deleteButton(r)}
        </Group>
      </Stack>
    </Card>
  );

  const actions = isMobile ? (
    <>
      <GenericIconButton
        icon={<IconDownload size={18} />}
        onClick={state.download}
        loading={state.downloading}
        disabled={!state.canDownload}
        aria-label={t("feedback.responses.download")}
      />
      {state.narrowed && (
        <DeleteIconButton
          onClick={requestDeleteAll}
          loading={state.deletingAll}
          disabled={!state.canDeleteAll}
          aria-label={t("feedback.responses.deleteAll.title")}
        />
      )}
    </>
  ) : (
    <>
      <ExportButtonWithText
        size="sm"
        onClick={state.download}
        loading={state.downloading}
        disabled={!state.canDownload}
      >
        {t("feedback.responses.download")}
      </ExportButtonWithText>
      {state.narrowed && (
        <DeleteButtonWithText
          size="sm"
          onClick={requestDeleteAll}
          loading={state.deletingAll}
          disabled={!state.canDeleteAll}
        >
          {t("feedback.responses.deleteAll.title")}
        </DeleteButtonWithText>
      )}
    </>
  );

  return (
    <ListTable
      list={list}
      columns={FEEDBACK_COLUMNS[scope].map((key) => columns[key])}
      getRowKey={(r) => r.id}
      renderCard={renderCard}
      renderExpanded={(r) => <FeedbackResponseText id={r.id} />}
      actions={actions}
      empty={{ title: state.narrowed ? t("feedback.responses.noResults") : t("feedback.responses.empty") }}
      errorMessage={t("feedback.responses.loadError")}
    />
  );
}
