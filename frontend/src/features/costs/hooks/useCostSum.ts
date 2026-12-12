import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useUsage, type UsageQuery } from "@/api/hooks";
import type { ModelClass, UsageGroup, UsageSum } from "@/api/types";
import { monthSpan } from "../lib/months";
import { rowFilter, rowKey, rowName } from "../lib/rows";

/** One row of a level: what it is called, its sum, and what lies under it. */
export interface CostRow {
  key: string;
  name: string;
  sum: UsageSum;
  /** The filter for what lies under the row; undefined when nothing can be asked for. */
  under?: UsageQuery;
}

/** The sum of what a filter covers in a month; undefined when there is none. */
export function useCostSum(filter: UsageQuery, month: string) {
  const sum = useUsage({ ...filter, ...monthSpan(month) });
  return {
    sum: sum.data?.[0],
    loading: sum.isLoading,
    failed: sum.isError,
  };
}

/** A sum split by class of model, the largest first. */
export function useCostClasses(filter: UsageQuery, month: string) {
  const { t } = useTranslation("common");
  const classes = useUsage({ ...filter, ...monthSpan(month), groupBy: ["modelClass"] });
  const rows = useMemo(
    () =>
      byCost(classes.data ?? []).map((row) => {
        // sessions that spent nothing have no model
        const modelClass: ModelClass | "none" = row.modelClass ?? "none";
        return { key: modelClass, name: t(`costs.modelClass.${modelClass}`), sum: row };
      }),
    [classes.data, t],
  );
  return { rows, loading: classes.isLoading, failed: classes.isError };
}

/**
 * One level of a split: what a filter covers in a month, grouped, the
 * largest first. Each row carries the filter for the level under it.
 */
export function useCostLevel(filter: UsageQuery, month: string, group: UsageGroup) {
  const { t } = useTranslation("common");
  const level = useUsage({ ...filter, ...monthSpan(month), groupBy: [group] });
  const rows = useMemo<CostRow[]>(
    () =>
      byCost(level.data ?? []).map((row) => {
        const under = rowFilter(group, row);
        return {
          key: rowKey(group, row),
          name: rowName(group, row, t),
          sum: row,
          under: under && { ...filter, ...under },
        };
      }),
    [level.data, group, filter, t],
  );
  return { rows, loading: level.isLoading, failed: level.isError };
}

/** Rows ordered by their cost, the largest first. */
function byCost(rows: UsageSum[]): UsageSum[] {
  return [...rows].sort((a, b) => (b.costEur ?? b.costUsd) - (a.costEur ?? a.costUsd));
}
