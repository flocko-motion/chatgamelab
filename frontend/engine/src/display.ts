/**
 * The display options a genre declares: how its game is shown, never how it
 * is played. The engine names them on the topology; the choice stays here.
 */
import type { Memory } from "./launch.js";
import type { DisplayOption } from "./client.js";

/** Kept for each genre, since the same name may mean something else in another. */
function key(genre: string, option: string): string {
  return `cgl.display.${genre}.${option}`;
}

/** The player's pick where it is still offered, else what suits this game best, else the default, which is the first. */
export function displayValue(memory: Memory, genre: string, option: DisplayOption, suits?: string): string {
  const kept = memory.get(key(genre, option.name));
  const offered = [kept, suits].find((value) => typeof value === "string" && option.values.includes(value));
  return offered ?? option.values[0] ?? "";
}

export function keepDisplay(memory: Memory, genre: string, option: DisplayOption, value: string): void {
  memory.set(key(genre, option.name), value);
}
