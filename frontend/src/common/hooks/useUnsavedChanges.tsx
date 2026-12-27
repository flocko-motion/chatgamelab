import { useCallback, useEffect, useSyncExternalStore } from "react";
import { useModals } from "@mantine/modals";
import { useBlocker, type ShouldBlockFn } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { BodyText } from "@components/typography";
import {
  changesLeft,
  giveUpUnsaved,
  holdLeave,
  isLeaveHeld,
  markUnsaved,
  mayLoseChanges,
  subscribeUnsaved,
} from "@/common/lib/unsavedChanges";

/** While `unsaved`, leaving the page, the tab or the dialog asks first. */
export function useUnsavedChanges(unsaved: boolean) {
  useEffect(() => (unsaved ? markUnsaved() : undefined), [unsaved]);
}

/** While `opened`, a dialog above unsaved changes: closing it leaves nothing else. */
export function useDialogAbove(opened: boolean) {
  useEffect(() => (opened ? holdLeave() : undefined), [opened]);
}

/** Asks whether to discard unsaved changes: true to go on. */
function useConfirmDiscard(): () => Promise<boolean> {
  const { t } = useTranslation("common");
  const { openConfirmModal } = useModals();
  return useCallback(
    () =>
      new Promise<boolean>((resolve) => {
        openConfirmModal({
          title: t("unsavedChanges.title"),
          children: <BodyText size="sm">{t("unsavedChanges.message")}</BodyText>,
          labels: { confirm: t("unsavedChanges.discard"), cancel: t("unsavedChanges.keepEditing") },
          confirmProps: { color: "red" },
          onConfirm: () => resolve(true),
          // Every other way out of the dialog keeps the changes.
          onClose: () => resolve(false),
        });
      }),
    [openConfirmModal, t],
  );
}

/** Whether the user may leave: at once with nothing unsaved, otherwise once running saves are through and after asking. */
export function useConfirmLeave(): () => Promise<boolean> {
  const confirmDiscard = useConfirmDiscard();
  return useCallback(async () => {
    if (!mayLoseChanges()) return true;
    if (isLeaveHeld()) return false;
    const release = holdLeave();
    try {
      if (!(await changesLeft())) return true;
      const leave = await confirmDiscard();
      if (leave) giveUpUnsaved();
      return leave;
    } finally {
      release();
    }
  }, [confirmDiscard]);
}

/**
 * Guards every navigation of the app and closing the browser tab. Moving
 * within a page (a list's search or page in the URL) is not leaving; its tab
 * is.
 */
export function useLeavePageGuard() {
  const confirmLeave = useConfirmLeave();
  const unsaved = useSyncExternalStore(subscribeUnsaved, mayLoseChanges);
  const shouldBlockFn = useCallback<ShouldBlockFn>(
    async ({ current, next }) => {
      const tab = (search: object) => (search as { tab?: unknown }).tab;
      if (current.pathname === next.pathname && tab(current.search) === tab(next.search)) return false;
      return !(await confirmLeave());
    },
    [confirmLeave],
  );
  useBlocker({ shouldBlockFn, enableBeforeUnload: mayLoseChanges, disabled: !unsaved });
}
