import { useMemo } from "react";
import {
  useCountFeedbackResponses,
  useDeleteFeedbackResponse,
  useDeleteFeedbackResponses,
  useExportFeedback,
  useFeedbackResponses,
} from "@/api/hooks";
import type { FeedbackResponseChoicesView } from "@/api/types";
import { downloadBlob } from "@/common/lib/download";
import { feedbackListPreset, type FeedbackListScope } from "../lib/feedbackListPresets";

/**
 * The feedback responses of a scope, deleting one, and downloading or
 * deleting all that the filter and search leave.
 */
export function useFeedbackList(
  choices: FeedbackResponseChoicesView,
  scope: FeedbackListScope,
) {
  const preset = useMemo(() => feedbackListPreset(choices, scope), [choices, scope]);
  const { list, selection } = useFeedbackResponses(preset);
  const removeOne = useDeleteFeedbackResponse();
  const count = useCountFeedbackResponses();
  const removeAll = useDeleteFeedbackResponses();
  const exportAll = useExportFeedback();

  const narrowed = !!selection.filter?.length || !!selection.search?.trim();
  // The list shows the selection: no page of an earlier one, no search still being typed.
  const settled = !list.isRefetching && !list.error && list.searchInput === list.query.search;
  const ready = settled && list.total > 0;

  return {
    list,
    selection,
    narrowed,
    canDownload: ready,
    download: () =>
      exportAll.mutate(selection, {
        onSuccess: (zip) =>
          downloadBlob(zip, `feedback-${new Date().toISOString().slice(0, 10)}.zip`),
      }),
    downloading: exportAll.isPending,
    /** Only a filtered or searched list is deleted at once, never simply everything. */
    canDeleteAll: ready && narrowed,
    /**
     * Deletes all of the selection once `confirm` agreed to their number,
     * counted anew; it asks again when more came in meanwhile.
     */
    deleteAll: (confirm: (count: number, onConfirm: () => void) => void) => {
      const ask = () =>
        count.mutate(selection, {
          onSuccess: (n) =>
            confirm(n, () =>
              removeAll.mutate(
                { selection, count: n },
                { onSuccess: (deleted) => !deleted && ask() },
              ),
            ),
        });
      ask();
    },
    deletingAll: count.isPending || removeAll.isPending,
    deleteOne: removeOne.mutate,
    isDeleting: (id: string) => removeOne.isPending && removeOne.variables === id,
  };
}
