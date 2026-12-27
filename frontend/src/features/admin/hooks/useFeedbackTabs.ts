import { useCallback } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { ROUTES } from "@/common/routes/routes";

/** The tabs of the admin's feedback page; the first is the default. */
export const FEEDBACK_TABS = ["responses", "settings"] as const;
export type FeedbackTab = (typeof FEEDBACK_TABS)[number];

/** The feedback page's tab, kept in the URL; switching it leaves the responses' query behind. */
export function useFeedbackTabs() {
  const navigate = useNavigate();
  const { tab = FEEDBACK_TABS[0] } = useSearch({ from: "/admin/feedback/" });
  const setTab = useCallback(
    (next: string | null) => {
      const value = FEEDBACK_TABS.find((t) => t === next);
      if (!value || value === tab) return;
      navigate({
        to: ROUTES.ADMIN_FEEDBACK,
        search: { tab: value === FEEDBACK_TABS[0] ? undefined : value },
      });
    },
    [navigate, tab],
  );
  return { tab, setTab };
}
