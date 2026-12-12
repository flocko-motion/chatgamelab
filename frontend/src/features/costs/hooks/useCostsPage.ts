import { useCallback, useMemo } from "react";
import { useNavigate } from "@tanstack/react-router";
import type { CostsTarget } from "@/common/hooks/useOpenCosts";
import { useTranslation } from "react-i18next";
import { useUsage } from "@/api/hooks";
import type { UsageSum } from "@/api/types";
import { formatMonth } from "@/common/lib/formatters";
import { currentMonth, lastMonths, monthSpan } from "../lib/months";
import { rowName } from "../lib/rows";
import { scopeGroup, scopeOf, sectionsOf, type CostScope } from "../lib/scope";

/** What the costs page's address holds: the scope, and the month shown. */
export interface CostsSearch extends CostsTarget {
  month?: string;
}

/** A month of the page's history: its sum, and its share of the largest. */
export interface CostMonth {
  month: string;
  label: string;
  sum?: UsageSum;
  /** The month's cost against the largest of the months, 0 to 100. */
  share: number;
  selected: boolean;
}

/**
 * The costs page: its scope from the address, the month it shows (the
 * current one unless the address names another), the scope's name, and the
 * last months of the main part with their sums.
 */
export function useCostsPage(search: CostsSearch) {
  const { t, i18n } = useTranslation("common");
  const navigate = useNavigate();
  const { apiKeyId, institutionId, workshopId } = search;
  const scope = useMemo(
    () => scopeOf({ apiKeyId, institutionId, workshopId }),
    [apiKeyId, institutionId, workshopId],
  );
  const sections = useMemo(() => sectionsOf(scope), [scope]);

  const months = useMemo(() => lastMonths(), []);
  const month = search.month && months.includes(search.month) ? search.month : currentMonth();
  const setMonth = useCallback(
    (next: string | null) => {
      if (!next) return;
      navigate({
        to: ".",
        search: ((prev: CostsSearch) => ({
          ...prev,
          month: next === currentMonth() ? undefined : next,
        })) as never,
        replace: true,
      });
    },
    [navigate],
  );

  // Every part of the page counts in its months; the parts never overlap.
  const span = { from: monthSpan(months[months.length - 1]).from, to: monthSpan(months[0]).to };
  const first = useUsage({ ...sections[0].filter, ...span, groupBy: ["month"] });
  const second = useUsage(
    { ...(sections[1] ?? sections[0]).filter, ...span, groupBy: ["month"] },
    sections.length > 1,
  );
  const history = {
    rows: [...(first.data ?? []), ...(sections.length > 1 ? (second.data ?? []) : [])],
    isLoading: first.isLoading || (sections.length > 1 && second.isLoading),
    isError: first.isError || second.isError,
  };
  const monthRows = useMemo<CostMonth[]>(() => {
    const sums = new Map<string, UsageSum>();
    for (const row of history.rows) {
      const was = row.month ? sums.get(row.month) : undefined;
      if (row.month) sums.set(row.month, was ? addSums(was, row) : row);
    }
    const largest = Math.max(0, ...[...sums.values()].map((row) => row.costEur ?? 0));
    return months.map((m) => {
      const sum = sums.get(m);
      return {
        month: m,
        label: formatMonth(m, i18n.language),
        sum,
        share: largest > 0 ? ((sum?.costEur ?? 0) / largest) * 100 : 0,
        selected: m === month,
      };
    });
    // history.rows is new on every render; its parts are what change
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [first.data, second.data, months, month, i18n.language]);

  return {
    scope,
    sections,
    scopeTitle: useScopeTitle(scope),
    month,
    setMonth,
    monthOptions: monthRows.map((m) => ({ value: m.month, label: m.label })),
    months: monthRows,
    monthsLoading: history.isLoading,
    monthsFailed: history.isError,
    sectionTitle: (key: string) => t(`costs.sections.${key}.title`),
    sectionDescription: (key: string) => t(`costs.sections.${key}.description`),
  };
}

/** Two sums of one month as one: the costs, the counts, the oldest dates. */
function addSums(a: UsageSum, b: UsageSum): UsageSum {
  const older = (x?: string, y?: string) => (x && y ? (x < y ? x : y) : (x ?? y));
  return {
    ...a,
    costUsd: a.costUsd + b.costUsd,
    costEur: a.costEur !== undefined || b.costEur !== undefined ? (a.costEur ?? 0) + (b.costEur ?? 0) : undefined,
    priced: a.priced && b.priced,
    priceRead: older(a.priceRead, b.priceRead),
    rateRead: older(a.rateRead, b.rateRead),
    sessions: a.sessions + b.sessions,
    turns: a.turns + b.turns,
  };
}

/**
 * The scope as the page's heading: what it is and, where the server names
 * it, its name. The name comes with the scope's usage, so a scope without
 * usage has none.
 */
function useScopeTitle(scope: CostScope): string {
  const { t } = useTranslation("common");
  const group = scopeGroup(scope);
  const named = useUsage(
    group ? { ...sectionsOf(scope)[0].filter, groupBy: [group] } : {},
    group !== undefined,
  );
  if (!group) return t("costs.scope.site");
  const row = named.data?.[0];
  return row
    ? t(`costs.scope.${scope.kind}Named`, { name: rowName(group, row, t) })
    : t(`costs.scope.${scope.kind}`);
}
