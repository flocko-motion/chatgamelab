import { useState } from "react";
import { useDeleteFeedbackForm, useFeedbackForm, useFeedbackForms } from "@/api/hooks";
import type { FeedbackFormView } from "@/api/types";
import { isListNarrowed } from "@/common/lib/listNarrowed";
import type { FeedbackFormListPreset } from "../lib/feedbackFormListPresets";

/** What the editor is open for: a new form, or the one with this id. */
export type EditorTarget = "new" | { id: string };

/** A list of feedback forms, with creating, editing and deleting them. */
export function useFeedbackFormsPage(preset: FeedbackFormListPreset) {
  const list = useFeedbackForms(preset);
  const [editing, setEditing] = useState<EditorTarget | null>(null);
  const [deleting, setDeleting] = useState<FeedbackFormView | null>(null);
  // Read again before asking: responses come in while the list is open.
  const current = useFeedbackForm(deleting?.id);
  const remove = useDeleteFeedbackForm();

  const closeDelete = () => setDeleting(null);

  return {
    list,
    narrowed: isListNarrowed(list),
    editor: {
      target: editing,
      create: () => setEditing("new"),
      edit: (form: FeedbackFormView) => setEditing({ id: form.id }),
      close: () => setEditing(null),
    },
    deletion: {
      form: deleting,
      ask: setDeleting,
      close: closeDelete,
      /** The responses that go with it; undefined until the server has said. */
      responseCount: current.data?.responseCount,
      failed: current.isError,
      confirm: () => deleting && remove.mutate(deleting.id, { onSuccess: closeDelete }),
      pending: remove.isPending,
    },
  };
}

export type FeedbackFormsPageState = ReturnType<typeof useFeedbackFormsPage>;
