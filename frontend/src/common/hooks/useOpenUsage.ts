import { useCallback } from "react";
import { useNavigate } from "@tanstack/react-router";
import { ROUTES } from "@/common/routes/routes";

/** What the usage page is opened for; nothing for the whole site. */
export interface UsageTarget {
  apiKeyId?: string;
  institutionId?: string;
  workshopId?: string;
}

/**
 * Opens the usage page for a key, an organisation, a workshop or the whole
 * site. The page shows what the server answers for it.
 */
export function useOpenUsage() {
  const navigate = useNavigate();
  return useCallback(
    (target: UsageTarget = {}) => navigate({ to: ROUTES.USAGE as "/", search: target as never }),
    [navigate],
  );
}
