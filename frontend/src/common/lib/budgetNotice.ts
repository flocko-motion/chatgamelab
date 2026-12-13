import type { NotificationView } from "@/api/types";
import { formatBudgetEuros, formatDay } from "./formatters";

/**
 * The values a key budget's notification says in words: the key, both
 * amounts, what it spent this month and the day the month starts afresh;
 * nothing for a notification of another type.
 */
export function budgetNoticeVars(n: NotificationView, locale: string): Record<string, string> | null {
  const b = n.budget;
  if (!b) return null;
  return {
    key: b.apiKeyName,
    economy: formatBudgetEuros(b.economyEur, locale),
    stop: formatBudgetEuros(b.stopEur, locale),
    spent: formatBudgetEuros(b.spentEur, locale),
    renews: formatDay(b.renews, locale),
  };
}
