import { useQuery } from "@tanstack/react-query";
import { api } from "../generated/api.gen";
import { queryKeys } from "../queryKeys";
import type { UsageGroup, UsagePurpose, UsageSum } from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";

/**
 * What the usage query sums: every field narrows it, `groupBy` splits the
 * sum into rows. Days are YYYY-MM-DD; in place of an id, `none` asks for the
 * usage without such a value.
 */
export interface UsageQuery {
  from?: string;
  to?: string;
  apiKeyId?: string;
  institutionId?: string;
  payingInstitutionId?: string;
  /** Played outside this organisation: in another or in none. */
  outsideInstitutionId?: string;
  workshopId?: string;
  gameId?: string;
  purpose?: UsagePurpose;
  groupBy?: UsageGroup[];
}

/**
 * The usage the caller may see, summed as the query asks: one row per value
 * of its groupings, one row without a grouping, none where there is nothing
 * to see.
 */
export function useUsage(query: UsageQuery, enabled = true) {
  return useQuery<UsageSum[], ApiError>({
    queryKey: queryKeys.usage({ ...query }),
    queryFn: () => api.getApiUsage(query).then((r) => r.data.rows),
    enabled,
  });
}
