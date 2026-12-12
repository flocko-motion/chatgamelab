import type { CostsSearch } from "../hooks/useCostsPage";
import { isMonth } from "./months";

const text = (value: unknown) => (typeof value === "string" && value ? value : undefined);

/** The costs page's address as the page reads it: the scope and the month. */
export function validateCostsSearch(search: Record<string, unknown>): CostsSearch {
  return {
    apiKeyId: text(search.apiKeyId),
    institutionId: text(search.institutionId),
    workshopId: text(search.workshopId),
    month: isMonth(search.month) ? search.month : undefined,
  };
}
