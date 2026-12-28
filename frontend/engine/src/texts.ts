/**
 * What the playback-engine says to the player, in the session's language. The
 * texts are the platform's own, under `playbackEngine` in its language files,
 * so they are written and translated with everything else. English is
 * bundled; the bundle step puts each other language beside the page as
 * locales/<lang>.json, and a text a language lacks is said in English.
 */
import { playbackEngine as english } from "../../src/i18n/locales/en.json";

type Texts = typeof english;
type Group = keyof Texts;

/** A text by its place in the language file, such as "problems.keyRejected". */
export type TextKey = { [G in Group]: `${G}.${keyof Texts[G] & string}` }[Group];

let current: Partial<Record<Group, Partial<Record<string, string>>>> = english;

/** The text for a key in the current language. */
export function text(key: TextKey): string {
  const [group, name] = key.split(".") as [Group, string];
  return current[group]?.[name] ?? (english[group] as Record<string, string>)[name] ?? key;
}

/** A text of a group keyed by names from elsewhere, such as blocks by their wiring's: the current language's, else English, else none. */
function named(group: Group, name: string): string | undefined {
  const own = current[group] as Partial<Record<string, string>> | undefined;
  return own?.[name] ?? (english[group] as Record<string, string>)[name];
}

/**
 * What a block is called in the pipeline view, by its name in the wiring: a
 * name like "expand" says nothing to a player, "Narrate" does. A block with no
 * text keeps its name.
 */
export function blockLabel(name: string): string {
  return named("blocks", name) ?? name;
}

/**
 * What a genre prompt is called in a block's details, by its name in the
 * wiring: "game-master" says less than "Game master (System Message)". A
 * prompt with no text keeps its name.
 */
export function promptLabel(name: string): string {
  return named("promptNames", name) ?? name;
}

/**
 * What a game setting is called in the pipeline view, by the field it stands
 * for: "voiceStyle" says less than "Voice style". A setting with no field, or
 * one without a text, is called as its block would be.
 */
export function settingLabel(field: string | undefined, name: string): string {
  return (field && named("settings", field)) || blockLabel(name);
}

/** What a genre's display option, or one of its values, is called in the Settings. */
export function displayLabel(name: string): string {
  return named("display", name) ?? name;
}

/**
 * What a wire is called in the pipeline view, by the blocks it joins: "style"
 * says more than its kind "props". A wire with no text is called by its kind.
 */
export function wireLabel(from: string, to: string, kind: string, port?: string): string {
  // A wire named by its port, where two run between the same blocks.
  for (const key of port ? [`${from}>${to}:${port}`, `${from}>${to}`] : [`${from}>${to}`]) {
    const found = named("wires", key);
    if (found) return found;
  }
  return kind;
}

/**
 * What the page says while the story is being written, by the theme preset
 * the game uses: "Jacking in…" for cyberpunk. A preset without its own
 * words says the default's.
 */
export function thinkingText(preset: string): string {
  return named("thinking", preset) ?? text("thinking.default");
}

/** What a theme preset is called, in the game's Settings and in the editor. */
export function themeLabel(preset: string): string {
  return named("themes", preset) ?? preset;
}

/** A tier's text by its name; null for a tier the page does not know. */
export function tierKey(tier: string | undefined): TextKey | null {
  return tier === "low" || tier === "medium" || tier === "high" ? `tiers.${tier}` : null;
}

/** A text with its {{placeholders}} filled in. */
export function filled(key: TextKey, values: Record<string, string | number>): string {
  return text(key).replace(/\{\{(\w+)\}\}/g, (_, name: string) => String(values[name] ?? ""));
}

let spoken = "en";

/** Languages whose numbers and dates are written as another's, where a browser knows only that one. */
const WRITTEN_AS: Record<string, string> = { bar: "de" };

/** The current language's BCP 47 tag, for writing numbers and dates its way. */
export function language(): string {
  return spoken;
}

/**
 * Switches to a language by its BCP 47 tag, read by its primary subtag. A
 * language with no file beside the page, or one that fails to load, leaves
 * English in place.
 */
export async function useLanguage(tag: string, page: string | URL): Promise<void> {
  try {
    const own = Intl.getCanonicalLocales(tag)[0] ?? "en";
    spoken = Intl.NumberFormat.supportedLocalesOf(own).length ? own : (WRITTEN_AS[own.split("-")[0] ?? ""] ?? "en");
  } catch {
    spoken = "en"; // no tag a number could be written by
  }
  const code = tag.toLowerCase().split("-")[0] ?? "en";
  if (code === "en" || !/^[a-z]{2,3}$/.test(code)) {
    current = english;
    return;
  }
  try {
    const response = await fetch(new URL(`locales/${code}.json`, page));
    if (response.ok) current = (await response.json()) as typeof current;
  } catch {
    // Unreachable is not untranslatable: English still says it.
  }
}

/**
 * What fills a notice's placeholder: words as they are, such as an error's,
 * or a text by its key, said in the language current when the notice is.
 */
export type NoticeValue = string | number | { readonly key: TextKey };

/**
 * Something to tell the player: a text by its key with its placeholders'
 * values, and what went wrong, for whoever debugs.
 */
export interface Notice {
  readonly key: TextKey;
  readonly values?: Readonly<Record<string, NoticeValue>>;
  readonly detail?: string;
}

/** A notice, keeping the error it came from as its detail. */
export function notice(key: TextKey, cause?: unknown): Notice {
  if (cause === undefined) return { key };
  if (cause instanceof NoticeError) return cause.notice;
  return { key, detail: cause instanceof Error ? cause.message : String(cause) };
}

/** What a notice says to the player, in the current language. */
export function said(told: Notice): string {
  if (!told.values) return text(told.key);
  const values: Record<string, string | number> = {};
  for (const [name, value] of Object.entries(told.values)) {
    values[name] = typeof value === "object" ? text(value.key) : value;
  }
  return filled(told.key, values);
}

/** A notice in a log line: its key and its detail. */
export function describe(said: Notice): string {
  return said.detail ? `${said.key}: ${said.detail}` : said.key;
}

/** An error that already knows what to tell the player. */
export class NoticeError extends Error {
  constructor(readonly notice: Notice) {
    super(describe(notice));
  }
}
