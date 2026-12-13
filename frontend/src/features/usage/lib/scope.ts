import type { UsageQuery } from "@/api/hooks";
import type { UsageGroup } from "@/api/types";
import type { UsageTarget } from "@/common/hooks/useOpenUsage";

/**
 * What the usage page is opened for: one key, one organisation, one
 * workshop, or the whole site. The scope only says what to ask for; the
 * server answers what the caller may see of it.
 */
export type CostScope =
  | { kind: "site" }
  | { kind: "apiKey"; id: string }
  | { kind: "institution"; id: string }
  | { kind: "workshop"; id: string };

/** The scope the page's address names; without one, the whole site. */
export function scopeOf(search: UsageTarget): CostScope {
  if (search.apiKeyId) return { kind: "apiKey", id: search.apiKeyId };
  if (search.institutionId) return { kind: "institution", id: search.institutionId };
  if (search.workshopId) return { kind: "workshop", id: search.workshopId };
  return { kind: "site" };
}

/** A part of the page: what it sums, and the levels its sum splits into. */
export interface CostSection {
  key: "all" | "played" | "paidForOthers";
  /** A part of a page with several has a heading and a description. */
  titled: boolean;
  filter: UsageQuery;
  /** The groupings, from the first level to the last. */
  levels: UsageGroup[];
}

/**
 * The parts of a scope's page, the main one first. An organisation has two:
 * what was played in it, and what its keys paid outside it.
 */
export function sectionsOf(scope: CostScope): CostSection[] {
  switch (scope.kind) {
    case "site":
      return [{ key: "all", titled: false, filter: {}, levels: ["apiKey", "institution", "workshop", "game"] }];
    case "apiKey":
      return [
        { key: "all", titled: false, filter: { apiKeyId: scope.id }, levels: ["institution", "workshop", "game"] },
      ];
    case "institution":
      return [
        { key: "played", titled: true, filter: { institutionId: scope.id }, levels: ["workshop", "apiKey"] },
        {
          key: "paidForOthers",
          titled: true,
          filter: { payingInstitutionId: scope.id, outsideInstitutionId: scope.id },
          levels: ["apiKey", "game"],
        },
      ];
    case "workshop":
      return [{ key: "all", titled: false, filter: { workshopId: scope.id }, levels: ["game", "apiKey"] }];
  }
}

/** The grouping whose row names the scope, for the page's heading. */
export function scopeGroup(scope: CostScope): UsageGroup | undefined {
  return scope.kind === "site" ? undefined : scope.kind;
}

/**
 * The area of the scope whose persons, workshops and games the page counts:
 * the whole site, an organisation or a workshop. A key has none: who plays
 * on a key is none of its owner's business.
 */
export function areaOf(scope: CostScope): { institutionId?: string; workshopId?: string } | undefined {
  switch (scope.kind) {
    case "site":
      return {};
    case "institution":
      return { institutionId: scope.id };
    case "workshop":
      return { workshopId: scope.id };
    case "apiKey":
      return undefined;
  }
}
