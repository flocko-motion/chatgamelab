import { useCallback } from "react";
import { useNavigate } from "@tanstack/react-router";
import { ROUTES } from "@/common/routes/routes";

/** What the costs page is opened for; nothing for the whole site. */
export interface CostsTarget {
  apiKeyId?: string;
  institutionId?: string;
  workshopId?: string;
}

/**
 * Opens the costs page for a key, an organisation, a workshop or the whole
 * site. The page shows what the server answers for it.
 */
export function useOpenCosts() {
  const navigate = useNavigate();
  return useCallback(
    (target: CostsTarget = {}) => navigate({ to: ROUTES.COSTS as "/", search: target as never }),
    [navigate],
  );
}
