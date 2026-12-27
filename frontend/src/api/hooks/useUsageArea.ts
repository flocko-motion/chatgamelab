import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { api } from "../generated/api.gen";
import { queryKeys } from "../queryKeys";
import type { UsageCounts, UsagePeopleResp } from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";

/**
 * An area of the usage page and its period: the whole site without ids, an
 * organisation, or a workshop. Days are YYYY-MM-DD, both included.
 */
export interface UsageAreaQuery {
  from: string;
  to: string;
  institutionId?: string;
  workshopId?: string;
}

/**
 * What lies in an area: its persons, workshops and games, and for the whole
 * site its organisations. Undefined for a caller who may not read the area.
 */
export function useUsageCounts(query: UsageAreaQuery, enabled = true) {
  return useQuery<UsageCounts | undefined, ApiError>({
    queryKey: queryKeys.usageCounts({ ...query }),
    queryFn: () => api.getApiUsageCounts(query).then((r) => r.data.counts),
    enabled,
  });
}

/**
 * The first `limit` persons of an area, the most active in the period first,
 * and how many there are. None for a caller who may not read the area.
 */
export function useUsagePeople(query: UsageAreaQuery, limit: number, enabled = true) {
  return useQuery<UsagePeopleResp, ApiError>({
    queryKey: queryKeys.usagePeople({ ...query, limit }),
    queryFn: () => api.getApiUsagePeople({ ...query, limit }).then((r) => r.data),
    placeholderData: keepPreviousData,
    enabled,
  });
}
