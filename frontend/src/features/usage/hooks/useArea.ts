import { useMemo, useState } from "react";
import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import { useUsageCounts, useUsagePeople } from "@/api/hooks";
import type { UsageCounts, UsagePerson } from "@/api/types";
import { formatDay } from "@/common/lib/formatters";
import { useTranslateRole } from "@/common/lib/roles";
import { monthSpan } from "../lib/months";
import { areaOf, type CostScope } from "../lib/scope";

/** How many persons the page shows at first, and adds with each "more". */
export const PEOPLE_PAGE = 50;

/** A group of the counts: what it counts, and its numbers as lines. */
export interface CountGroup {
  key: "persons" | "workshops" | "games" | "organisations";
  title: string;
  total: string;
  lines: string[];
}

/**
 * What lies in the scope's area in a month: its persons, workshops and games,
 * and for the whole site its organisations, each as a group of lines. No
 * groups for a key, and none where the server answers no counts.
 */
export function useAreaCounts(scope: CostScope, month: string) {
  const { t, i18n } = useTranslation("common");
  const translateRole = useTranslateRole(t("usage.roles.registering"));
  const area = areaOf(scope);
  const counts = useUsageCounts({ ...area, ...monthSpan(month) }, area !== undefined);
  const groups = useMemo(
    () => (counts.data ? countGroups(counts.data, t, translateRole) : []),
    [counts.data, t, translateRole],
  );
  const since = counts.data?.activitySince;
  return {
    shown: area !== undefined && (counts.isLoading || counts.isError || counts.data !== undefined),
    groups,
    activityNote: since ? t("usage.activitySince", { date: formatDay(since, i18n.language) }) : t("usage.activityNotYet"),
    loading: counts.isLoading,
    failed: counts.isError,
  };
}

function countGroups(c: UsageCounts, t: TFunction, role: (r?: string) => string): CountGroup[] {
  const bands = c.persons.byActiveDays.map((band) => {
    if (band.most === undefined) return t("usage.counts.bands.open", { more: band.least - 1, count: band.count });
    if (band.least === band.most) return t("usage.counts.bands.single", { days: band.least, count: band.count });
    return t("usage.counts.bands.range", { least: band.least, most: band.most, count: band.count });
  });
  const groups: CountGroup[] = [
    {
      key: "persons",
      title: t("usage.counts.persons.title"),
      total: t("usage.counts.total", { count: c.persons.total }),
      lines: [
        c.persons.byRole.map((r) => t("usage.counts.persons.role", { role: role(r.role), count: r.count })).join(" · "),
        t("usage.counts.persons.active", { count: c.persons.active }),
        t("usage.counts.persons.activeDays", { bands: bands.join(" · ") }),
        t("usage.counts.persons.new", { count: c.persons.new }),
        t("usage.counts.persons.ownKey", { count: c.persons.ownKey }),
      ].filter(Boolean),
    },
  ];
  if (c.workshops) {
    groups.push({
      key: "workshops",
      title: t("usage.counts.workshops.title"),
      total: t("usage.counts.total", { count: c.workshops.total }),
      lines: [t("usage.counts.workshops.active", { count: c.workshops.active })],
    });
  }
  groups.push({
    key: "games",
    title: t("usage.counts.games.title"),
    total: t("usage.counts.total", { count: c.games.total }),
    lines: [t("usage.counts.games.new", { count: c.games.new })],
  });
  if (c.organisations) {
    groups.push({
      key: "organisations",
      title: t("usage.counts.organisations.title"),
      total: t("usage.counts.total", { count: c.organisations.total }),
      lines: [
        t("usage.counts.organisations.suspended", { count: c.organisations.suspended }),
        t("usage.counts.organisations.withoutConsent", { count: c.organisations.withoutConsent }),
      ],
    });
  }
  return groups;
}

/** A person as the page lists them. */
export interface PersonRow {
  key: string;
  name: string;
  role: string;
  activeDays: string;
  lastActive: string;
  ownKey: boolean;
}

/**
 * The persons of the scope's area, the most active in the month first, as
 * the server pages them: the first PEOPLE_PAGE, and more on asking.
 */
export function useAreaPeople(scope: CostScope, month: string, enabled: boolean) {
  const { t, i18n } = useTranslation("common");
  const translateRole = useTranslateRole(t("usage.roles.registering"));
  const [limit, setLimit] = useState(PEOPLE_PAGE);
  const area = areaOf(scope);
  const people = useUsagePeople({ ...area, ...monthSpan(month) }, limit, enabled && area !== undefined);
  const rows = useMemo<PersonRow[]>(
    () =>
      (people.data?.people ?? []).map((p: UsagePerson) => ({
        key: p.id,
        name: p.name,
        role: translateRole(p.role),
        activeDays: t("usage.people.activeDays", { count: p.activeDays }),
        lastActive: p.lastActive
          ? t("usage.people.lastActive", { date: formatDay(p.lastActive, i18n.language) })
          : t("usage.people.neverActive"),
        ownKey: p.ownKey,
      })),
    [people.data, t, translateRole, i18n.language],
  );
  const total = people.data?.total ?? 0;
  return {
    rows,
    total,
    hasMore: rows.length < total,
    showMore: () => setLimit((was) => was + PEOPLE_PAGE),
    loading: people.isLoading,
    fetching: people.isFetching,
    failed: people.isError,
  };
}
