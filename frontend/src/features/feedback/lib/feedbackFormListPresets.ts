import type { FeedbackFormListSort } from "@/api/hooks";
import { bothWays } from "@/api/lists";
import type { ListPreset } from "@/api/types";

export type FeedbackFormListPreset = ListPreset<string, FeedbackFormListSort>;

const ORDERS = {
  sorts: [
    ...bothWays<FeedbackFormListSort>("name", (dir) => `feedback.forms.sort.name-${dir}`, ["asc", "desc"]),
    ...bothWays<FeedbackFormListSort>("modifiedAt", (dir) => `feedback.forms.sort.modifiedAt-${dir}`),
    ...bothWays<FeedbackFormListSort>("responseCount", (dir) => `feedback.forms.sort.responseCount-${dir}`),
  ],
  defaultSort: { by: "name", dir: "asc" },
} satisfies FeedbackFormListPreset;

/** An organisation's feedback forms, as its head and staff see them. */
export const ORGANISATION_FORM_LIST: FeedbackFormListPreset = ORDERS;

/** The site's own feedback forms, inside the admin's settings. */
export const SITE_FORM_LIST: FeedbackFormListPreset = { ...ORDERS, base: ["site"], inUrl: false };
