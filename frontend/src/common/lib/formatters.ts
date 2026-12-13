/**
 * Shared formatting utilities for dates, times, and other values.
 */

/**
 * Formats a date string as a relative time in the given language
 * (e.g. "now", "5 min. ago", "vor 2 Std.", "3 days ago").
 *
 * @param dateString - ISO date string or undefined
 * @param locale - The UI language (i18n.language)
 * @returns Formatted relative time string, or empty string if no date provided
 */
export function formatRelativeTime(dateString: string | undefined, locale: string): string {
  if (!dateString) return '';

  const diffSeconds = Math.round((new Date(dateString).getTime() - Date.now()) / 1000);
  const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto', style: 'short' });
  const abs = Math.abs(diffSeconds);
  if (abs < 60) return format.format(0, 'second');
  if (abs < 3600) return format.format(Math.round(diffSeconds / 60), 'minute');
  if (abs < 86400) return format.format(Math.round(diffSeconds / 3600), 'hour');
  if (abs < 86400 * 30) return format.format(Math.round(diffSeconds / 86400), 'day');
  if (abs < 86400 * 365) return format.format(Math.round(diffSeconds / (86400 * 30)), 'month');
  return format.format(Math.round(diffSeconds / (86400 * 365)), 'year');
}

/**
 * Formats a date string as a localized date (e.g., "Jan 15, 2024")
 * 
 * @param dateString - ISO date string or undefined
 * @param locale - Locale string (defaults to browser locale)
 * @returns Formatted date string, or empty string if no date provided
 */
export function formatDate(dateString?: string, locale?: string): string {
  if (!dateString) return '';
  
  const date = new Date(dateString);
  return date.toLocaleDateString(locale, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  });
}

/**
 * Formats a date string as a localized date and time (e.g., "Jan 15, 2024, 2:30 PM")
 * 
 * @param dateString - ISO date string or undefined
 * @param locale - Locale string (defaults to browser locale)
 * @returns Formatted date and time string, or empty string if no date provided
 */
export function formatDateTime(dateString?: string, locale?: string): string {
  if (!dateString) return '';
  
  const date = new Date(dateString);
  return date.toLocaleDateString(locale, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}

/**
 * Formats a date string as time only (e.g., "2:30 PM")
 * 
 * @param dateString - ISO date string or undefined
 * @param locale - Locale string (defaults to browser locale)
 * @returns Formatted time string, or empty string if no date provided
 */
export function formatTime(dateString?: string, locale?: string): string {
  if (!dateString) return '';
  
  const date = new Date(dateString);
  return date.toLocaleTimeString(locale, {
    hour: 'numeric',
    minute: '2-digit',
  });
}

/**
 * Format a small amount of euros, such as one request's cost, to a hundredth
 * of a cent in the locale's way of writing money
 * @param amount - The amount in euros
 * @param locale - Optional locale (defaults to browser locale)
 * @returns The amount with the euro sign, e.g. "0,0003 €"
 */
export function formatEuros(amount: number, locale?: string): string {
  return new Intl.NumberFormat(locale, {
    style: 'currency',
    currency: 'EUR',
    minimumFractionDigits: 4,
    maximumFractionDigits: 4,
  }).format(amount);
}

/**
 * Formats a cost in euros in the locale's way of writing money; an amount
 * above nothing and below a cent reads as "< 0,01 €".
 *
 * @param euros - The amount in euros
 * @param locale - The UI language (i18n.language)
 * @returns The amount with the euro sign, e.g. "0,42 €"
 */
export function formatCost(euros: number, locale?: string): string {
  const money = new Intl.NumberFormat(locale, { style: 'currency', currency: 'EUR' });
  return euros > 0 && euros < 0.01 ? `< ${money.format(0.01)}` : money.format(euros);
}

/**
 * Formats an estimated amount in whole euros, the way budgets and their
 * spending are thought of: an amount above nothing and below one euro reads
 * as "< 1 €"; no amount is a dash.
 *
 * @param euros - The amount in euros, or undefined for none
 * @param locale - The UI language (i18n.language)
 * @returns e.g. "20 €", "< 1 €" or "–"
 */
export function formatBudgetEuros(euros: number | undefined, locale?: string): string {
  if (euros === undefined) return '–';
  const money = new Intl.NumberFormat(locale, {
    style: 'currency',
    currency: 'EUR',
    maximumFractionDigits: 0,
  });
  return euros > 0 && euros < 1 ? `< ${money.format(1)}` : money.format(Math.round(euros));
}

/**
 * Formats an estimated total in euros with the sign that says what kind of
 * estimate it is, the same in every language: `~` when every model in it had
 * a price, `≥` when one had none and the total is a lower bound.
 *
 * @param euros - The amount in euros
 * @param priced - Every model in the total had a price
 * @param locale - The UI language (i18n.language)
 * @returns e.g. "~ 0,42 €" or "≥ 0,42 €"
 */
export function formatEstimate(euros: number, priced: boolean, locale?: string): string {
  return `${priced ? '~' : '≥'} ${formatCost(euros, locale)}`;
}

/**
 * Formats a month (YYYY-MM) as its name and year, e.g. "December 2026".
 *
 * @param month - The month as YYYY-MM
 * @param locale - The UI language (i18n.language)
 */
export function formatMonth(month: string, locale?: string): string {
  const [year, monthNumber] = month.split('-').map(Number);
  return new Date(Date.UTC(year, monthNumber - 1, 1)).toLocaleDateString(locale, {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  });
}

/**
 * Formats a day (YYYY-MM-DD) as a date in the locale's usual form, e.g.
 * "12.12.2026".
 *
 * @param day - The day as YYYY-MM-DD
 * @param locale - The UI language (i18n.language)
 */
export function formatDay(day: string, locale?: string): string {
  return new Date(`${day}T00:00:00Z`).toLocaleDateString(locale, {
    dateStyle: 'medium',
    timeZone: 'UTC',
  });
}
