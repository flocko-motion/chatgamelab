/**
 * What a player hands on when something went wrong: which version, session
 * and device, and the latest problems, as plain text to paste into a report.
 * It is written in English for whoever reads the report, and holds nothing of
 * the story or what the player said: an entry of the journal that repeats
 * those is reduced to its code.
 */
import type { JournalEntry } from "./client.js";
import type { PlaybackEngineState } from "./state.js";

/** How many of the latest problems it lists. */
const LATEST = 10;
/** The most of one problem's detail, in characters. */
const DETAIL = 300;

/** What the page knows beside the session's state. */
export interface DebugContext {
  /** The release the server runs, if it said. */
  readonly version: string | undefined;
  /** The session's address on the platform. */
  readonly address: string;
  readonly browser: string;
  /** The page's size and the screen's, in points. */
  readonly view: string;
  readonly now: Date;
}

export function debugInfo(state: PlaybackEngineState, context: DebugContext): string {
  const { topology, settled } = state;
  const lines = [
    `Version: ${context.version ?? "unknown"}`,
    `Time: ${context.now.toISOString()}`,
    `Session: ${context.address}`,
    `Game: ${topology?.title ?? "unknown"}`,
    `Genre: ${topology?.name ?? "unknown"}`,
    `Language: ${topology?.language ?? "unknown"}`,
    `AI: ${settled ? `${settled.platform}, tier ${settled.choice.tier}` : "unknown"}`,
    `On: ${on(settled?.choice.toggles)}`,
    `Connection: ${state.connection}`,
    `Browser: ${context.browser}`,
    `View: ${context.view}`,
  ];
  const problems = state.journal.filter((entry) => entry.level === "warning" || entry.level === "error").slice(-LATEST);
  lines.push(problems.length === 0 ? "Problems: none" : `Problems (latest ${problems.length}):`);
  for (const entry of problems) lines.push(`- ${entry.time} ${entry.level} ${entry.source} ${entry.kind}: ${detail(entry)}`);
  return lines.join("\n");
}

function on(toggles: object | undefined): string {
  const names = Object.entries(toggles ?? {}).filter(([, value]) => value === true).map(([name]) => name);
  return names.length > 0 ? names.join(", ") : "none";
}

/**
 * An entry's detail as far as it may leave the page. The session's own
 * entries are reports as JSON, which carry the player's line: only their code
 * goes. A block's reason is a sentence about the failure, cut to a length.
 */
function detail(entry: JournalEntry): string {
  const said = entry.detail ?? "";
  if (entry.source !== "session" && !said.trimStart().startsWith("{")) return said.slice(0, DETAIL);
  try {
    const code = (JSON.parse(said) as { code?: unknown }).code;
    if (typeof code === "string") return code;
  } catch {
    // Not a report: left out, as it may repeat what was said.
  }
  return "(left out)";
}
