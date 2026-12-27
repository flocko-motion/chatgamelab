/**
 * The query a server-side list is asked with: which filter, what to search
 * for, in which order, and which page. The server does the filtering, sorting
 * and paging; the client only holds this query and shows the page it gets.
 */

export type SortDir = "asc" | "desc";

/** A first and a last day, as YYYY-MM-DD in the user's time; none leaves that end open. */
export interface DateRange {
  from?: string;
  to?: string;
}

export interface ListQuery<
  F extends string = string,
  S extends string = string,
  O extends string = string,
> extends DateRange {
  filter: F;
  /** Toggles that each narrow the list on top of the filter, e.g. favorites. */
  only: O[];
  /** The multi-filter's options picked, e.g. genres: a match meets any of them. */
  picked: O[];
  search: string;
  sortBy: S;
  sortDir: SortDir;
  /** 1-based */
  page: number;
  pageSize: number;
}

/** A page of a list, and how many items match across all pages. */
export interface ListPage<T> {
  items: T[];
  total: number;
}

/** The page sizes a list offers. */
export const PAGE_SIZES = [10, 25, 50, 100] as const;

export const DEFAULT_PAGE_SIZE = 25;

/** How many items to skip for the query's page. */
export function listOffset(query: Pick<ListQuery, "page" | "pageSize">): number {
  return (query.page - 1) * query.pageSize;
}

/** How many pages a list of `total` items has (at least one). */
export function pageCount(total: number, pageSize: number): number {
  return Math.max(1, Math.ceil(total / pageSize));
}

/**
 * The list query as it sits in the URL. Every key is optional: a missing key
 * means the list's default, so a plain URL shows the default list.
 */
export interface ListSearch extends DateRange {
  filter?: string;
  /** The toggles that are on, comma-separated. */
  only?: string;
  /** The multi-filter's options picked, comma-separated. */
  pick?: string;
  q?: string;
  sort?: string;
  dir?: SortDir;
  page?: number;
  size?: number;
}

/** A YYYY-MM-DD day, or undefined for what is none (a year still being typed, a hand-edited URL). */
export function dayOf(value: unknown): string | undefined {
  if (typeof value !== "string" || !/^[12]\d{3}-\d{2}-\d{2}$/.test(value)) return undefined;
  const day = new Date(`${value}T00:00:00Z`);
  // A day its month does not have rolls over into the next.
  return !Number.isNaN(day.getTime()) && day.toISOString().startsWith(value) ? value : undefined;
}

/** When a day begins in the user's time, or the day `after` days later. */
export function startOfDay(day: string, after = 0): Date {
  const [year, month, date] = day.split("-").map(Number);
  return new Date(year, month - 1, date + after);
}

/**
 * Reads the list keys from a route's search params. Routes that show a list
 * use it in `validateSearch`, so the keys survive navigation. Values are only
 * checked for their shape here; whether a filter or order exists is up to the
 * list (`useListQuery` falls back to its defaults).
 */
export function validateListSearch(search: Record<string, unknown>): ListSearch {
  const text = (v: unknown) => (typeof v === "string" && v !== "" ? v : undefined);
  const positive = (v: unknown) => {
    const n = typeof v === "number" ? v : typeof v === "string" ? Number(v) : NaN;
    return Number.isInteger(n) && n > 0 ? n : undefined;
  };
  return {
    filter: text(search.filter),
    only: text(search.only),
    pick: text(search.pick),
    from: dayOf(search.from),
    to: dayOf(search.to),
    q: text(search.q),
    sort: text(search.sort),
    dir: search.dir === "asc" || search.dir === "desc" ? search.dir : undefined,
    page: positive(search.page),
    size: positive(search.size),
  };
}
