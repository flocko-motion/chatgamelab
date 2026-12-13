import type { UsageSearch } from "../hooks/useUsagePage";
import { isMonth } from "./months";

const text = (value: unknown) => (typeof value === "string" && value ? value : undefined);

/** The usage page's address as the page reads it: the scope and the month. */
export function validateUsageSearch(search: Record<string, unknown>): UsageSearch {
  return {
    apiKeyId: text(search.apiKeyId),
    institutionId: text(search.institutionId),
    workshopId: text(search.workshopId),
    month: isMonth(search.month) ? search.month : undefined,
  };
}
