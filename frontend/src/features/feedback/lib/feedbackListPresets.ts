import {
  FEEDBACK_SNAPSHOTS_FILTER,
  feedbackFormFilter,
  feedbackWorkshopFilter,
  type FeedbackResponseListSort,
} from "@/api/hooks";
import { bothWays } from "@/api/lists";
import type { FeedbackResponseChoicesView, ListPreset } from "@/api/types";

export type FeedbackColumnKey =
  | "time"
  | "form"
  | "organisation"
  | "workshop"
  | "game"
  | "shared"
  | "actions";

/** Whose responses a list shows: one organisation's, or everyone's (admins). */
export type FeedbackListScope = "organisation" | "all";

export const FEEDBACK_COLUMNS: Record<FeedbackListScope, FeedbackColumnKey[]> = {
  organisation: ["time", "form", "workshop", "game", "shared", "actions"],
  all: ["time", "form", "organisation", "workshop", "game", "shared", "actions"],
};

const sortLabel = (key: string) => (dir: string) => `feedback.responses.sort.${key}-${dir}`;

const SORTS = [
  ...bothWays<FeedbackResponseListSort>("createdAt", sortLabel("createdAt")),
  ...bothWays<FeedbackResponseListSort>("form", sortLabel("form"), ["asc", "desc"]),
  ...bothWays<FeedbackResponseListSort>("workshop", sortLabel("workshop"), ["asc", "desc"]),
  ...bothWays<FeedbackResponseListSort>("game", sortLabel("game"), ["asc", "desc"]),
];

/**
 * The response list: by form and by workshop, those there are responses for,
 * and by the time of the response.
 * Everyone's forms are told apart by their organisation. Debug snapshots have
 * no form and stand first among the forms.
 */
export function feedbackListPreset(
  choices: FeedbackResponseChoicesView,
  scope: FeedbackListScope,
): ListPreset<string, FeedbackResponseListSort, string> {
  return {
    selects: [
      {
        label: "feedback.responses.form",
        options: [
          ...(choices.snapshots
            ? [{ value: FEEDBACK_SNAPSHOTS_FILTER, label: "feedback.responses.snapshots" }]
            : []),
          ...choices.forms.map((form) => ({
            value: feedbackFormFilter(form.id),
            text:
              scope === "all" && form.institution
                ? `${form.name} (${form.institution.name})`
                : form.name,
          })),
        ],
      },
      {
        label: "feedback.responses.workshop",
        options: choices.workshops.map((workshop) => ({
          value: feedbackWorkshopFilter(workshop.id),
          text: workshop.name,
        })),
      },
    ],
    dateRange: true,
    sorts: SORTS,
    defaultSort: { by: "createdAt", dir: "desc" },
  };
}
