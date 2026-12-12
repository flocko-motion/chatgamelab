/**
 * What a session cost, as the insights say it: an estimate in euros, written
 * the player's way. The engine's report holds every figure; this only words
 * them.
 */
import type { ModelClass, UsageRecord, UsageReport } from "./client.js";
import { filled, text, type TextKey } from "./texts.js";

/** One model's line: what it used and what that cost. */
export interface CostLine {
  model: string;
  amount: string;
  cost: string;
}

/** A model class with what it cost and its models. */
export interface CostGroup {
  label: string;
  cost: string;
  models: CostLine[];
}

/** The session's cost: the total with its sign, the note under it, and the classes. */
export interface CostView {
  total: string;
  note: string;
  groups: CostGroup[];
}

const CLASS_TEXTS: Record<ModelClass, TextKey> = {
  text: "insights.classText",
  image: "insights.classImage",
  "text-and-audio": "insights.classTextAndAudio",
  live: "insights.classLive",
  unknown: "insights.classUnknown",
};

/**
 * The report as the insights show it, in a language by its BCP 47 tag. The
 * total carries "~" as an estimate, and "≥" as a floor once a model has no
 * price; the signs are the same in every language.
 */
export function costView(usage: UsageReport, language: string): CostView {
  // Go encodes an empty slice as null, which a session that has spent nothing
  // yet reports.
  const models = usage.byModel ?? [];
  const groups = (usage.byClass ?? []).map((group) => {
    const own = models.filter((record) => (record.class ?? "unknown") === group.class);
    return {
      label: text(CLASS_TEXTS[group.class] ?? "insights.classUnknown"),
      cost: priced(group, language),
      models: own.map((record) => ({
        model: record.model,
        amount: amount(record, language),
        cost: priced(record, language),
      })),
    };
  });
  return {
    total: `${usage.complete ? "~" : "≥"} ${euros(usage.totalCostEur, language)}`,
    note: usage.priceRead
      ? filled("insights.costNote", { date: day(usage.priceRead, language) })
      : text("insights.costNoteUndated"),
    groups,
  };
}

/** What one block spent on its model: the amount and its cost. */
export function spent(record: UsageRecord, language: string): string {
  return `${amount(record, language)} · ${priced(record, language)}`;
}

/** A cost in euros, a dash where no model has a price. */
function priced(cost: { priced: boolean; costEur: number }, language: string): string {
  return cost.priced ? euros(cost.costEur, language) : "—";
}

/** An amount of euros to the cent; less than a cent is said as that. */
function euros(amount: number, language: string): string {
  const format = new Intl.NumberFormat(language, { style: "currency", currency: "EUR" });
  if (amount > 0 && amount < 0.01) return `< ${format.format(0.01)}`;
  return format.format(amount);
}

/** A date given as YYYY-MM-DD, written the language's way. */
function day(date: string, language: string): string {
  const when = new Date(`${date}T00:00:00Z`);
  if (Number.isNaN(when.getTime())) return date;
  // A price's date is of the Gregorian calendar, whatever the language's own.
  return when.toLocaleDateString(language, { calendar: "gregory", day: "2-digit", month: "2-digit", year: "numeric", timeZone: "UTC" });
}

/** What a record used, each unit a provider bills in apart. */
function amount(record: UsageRecord, language: string): string {
  const count = (n: number): string => n.toLocaleString(language);
  const parts: string[] = [];
  if (record.images) parts.push(filled("insights.images", { n: count(record.images) }));
  if (record.audioSeconds) parts.push(`${count(Math.round(record.audioSeconds))} s`);
  const tokens = (record.inputTokens ?? 0) + (record.cachedInputTokens ?? 0) + (record.outputTokens ?? 0);
  if (tokens) parts.push(filled("insights.tokens", { n: count(tokens) }));
  // A speaking model's audio is billed apart from its text, so it is shown apart.
  const audio = (record.audioInputTokens ?? 0) + (record.cachedAudioInputTokens ?? 0) + (record.audioOutputTokens ?? 0);
  if (audio) parts.push(filled("insights.audioTokens", { n: count(audio) }));
  return parts.join(" ") || "—";
}
