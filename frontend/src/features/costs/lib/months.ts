/** How many months the page looks back, the current one included. */
export const MONTHS_SHOWN = 12;

/** A month as YYYY-MM, in UTC as the server counts days. */
function monthOf(date: Date): string {
  return date.toISOString().slice(0, 7);
}

/** The current month as YYYY-MM. */
export function currentMonth(now = new Date()): string {
  return monthOf(now);
}

/** The last months as YYYY-MM, the current one first. */
export function lastMonths(count = MONTHS_SHOWN, now = new Date()): string[] {
  return Array.from({ length: count }, (_, back) =>
    monthOf(new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() - back, 1))),
  );
}

/** The first and the last day of a month, as the usage query's from and to. */
export function monthSpan(month: string): { from: string; to: string } {
  const [year, monthNumber] = month.split("-").map(Number);
  const last = new Date(Date.UTC(year, monthNumber, 0)).getUTCDate();
  return { from: `${month}-01`, to: `${month}-${String(last).padStart(2, "0")}` };
}

/** Whether a text names a month as YYYY-MM. */
export function isMonth(value: unknown): value is string {
  return typeof value === "string" && /^\d{4}-(0[1-9]|1[0-2])$/.test(value);
}
