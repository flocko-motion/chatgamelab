import type { TFunction } from "i18next";
import type { UsageQuery } from "@/api/hooks";
import type { UsageGroup, UsageKeyLabel, UsageLabel, UsageSum } from "@/api/types";

/** The groupings the page splits by, each with the id and the name it sets. */
type NamedGroup = "institution" | "workshop" | "game" | "apiKey";

const idOf: Record<NamedGroup, (row: UsageSum) => string | undefined> = {
  institution: (row) => row.institutionId,
  workshop: (row) => row.workshopId,
  game: (row) => row.gameId,
  apiKey: (row) => row.apiKeyId,
};

const labelOf: Record<NamedGroup, (row: UsageSum) => UsageLabel | UsageKeyLabel | undefined> = {
  institution: (row) => row.institution,
  workshop: (row) => row.workshop,
  game: (row) => row.game,
  apiKey: (row) => row.apiKey,
};

/** The row of the keys the caller may not see, among a level's rows. */
const HIDDEN_KEY = "hidden-key";

function isNamed(group: UsageGroup): group is NamedGroup {
  return group in idOf;
}

/** A row's value for its grouping, to tell the rows of one level apart. */
export function rowKey(group: UsageGroup, row: UsageSum): string {
  if (group === "modelClass") return row.modelClass ?? "";
  if (group === "month") return row.month ?? "";
  if (!isNamed(group)) return "";
  // A key the caller may not see has a label but no id.
  return idOf[group](row) ?? (labelOf[group](row) ? HIDDEN_KEY : "none");
}

/**
 * What a row is called: its name where the server gives one; else what the
 * row stands for, such as a deleted game, another's key, or play outside
 * every workshop.
 */
export function rowName(group: UsageGroup, row: UsageSum, t: TFunction): string {
  if (!isNamed(group)) return "";
  const label = labelOf[group](row);
  const id = idOf[group](row);
  if (group === "apiKey") {
    const key = row.apiKey;
    if (!key) return t("costs.rows.apiKey.none");
    if (key.site) {
      return key.name ? t("costs.rows.apiKey.siteNamed", { name: key.name }) : t("costs.rows.apiKey.site");
    }
    if (!key.name) return t(key.deleted ? "costs.rows.apiKey.deleted" : "costs.rows.apiKey.other");
    return key.deleted ? t("costs.rows.deletedNamed", { name: key.name }) : key.name;
  }
  if (!id) return t(`costs.rows.${group}.none`);
  if (label?.name) return label.deleted ? t("costs.rows.deletedNamed", { name: label.name }) : label.name;
  return t(label?.deleted ? `costs.rows.${group}.deleted` : `costs.rows.${group}.other`);
}

/**
 * The query's filter for what lies under a row: the row's value, or none
 * for a row without one. Undefined for a row that cannot be asked for by
 * its value: a key the caller may not see, and usage without a key.
 */
export function rowFilter(group: UsageGroup, row: UsageSum): UsageQuery | undefined {
  switch (group) {
    case "institution":
      return { institutionId: row.institutionId ?? "none" };
    case "workshop":
      return { workshopId: row.workshopId ?? "none" };
    case "game":
      return { gameId: row.gameId ?? "none" };
    case "apiKey":
      return row.apiKeyId ? { apiKeyId: row.apiKeyId } : undefined;
    default:
      return undefined;
  }
}
