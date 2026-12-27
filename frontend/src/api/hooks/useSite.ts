import { api } from "../generated/api.gen";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "../queryKeys";
import type { SiteResp } from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";

/** How the site presents itself: its branding, and each field's default. Public. */
export function useSite() {
  return useQuery<SiteResp, ApiError>({
    queryKey: queryKeys.site,
    queryFn: () => api.getApiSite().then((r) => r.data),
    staleTime: Infinity,
  });
}

/**
 * Changes the site's branding (admin only): a value sets a field, null gives
 * it back its default; fields not sent stay. The field shows a failure itself.
 */
export function useUpdateSiteBranding() {
  const queryClient = useQueryClient();
  return useMutation<SiteResp, ApiError, Record<string, string | null>>({
    // In order, so the last answer is the newest state.
    scope: { id: "site-branding" },
    mutationFn: (branding) =>
      api
        .patchApiSystemSettingsBranding({ branding: branding as Record<string, string> })
        .then((r) => r.data),
    onSuccess: (site) => {
      queryClient.setQueryData(queryKeys.site, site);
    },
  });
}
