/**
 * How the playback-engine comes to a session: opened with a session ID it
 * plays that one; opened with `new` and a game or a share token it creates
 * one, as the standalone dev server opens it. On the platform the web app
 * creates and opens sessions itself, so the playback-engine keeps no memory
 * of sessions. Headless, so the node harness starts sessions the way the
 * page does.
 */
import { refusalOf, type CreateRequest, type EngineClient, type Mode, type Text, type TextLength, type TextStyle, type Tier, type Wish } from "./client.js";
import { explain } from "./state.js";
import { notice, type Notice } from "./texts.js";

/**
 * What `new` names: a game, or a share token. A share embedded on a verified
 * page also carries the host's ID of its visitor and of this request, which
 * the host is asked about before the game starts. The rest are wishes, as an
 * embed names them: a mode, live or rounds, for a game that plays both, and
 * a tier, images and sound. A missing one means the default; the engine fits
 * every wish to what the key allows. The text length and style the page sets
 * hold for a player who chose none.
 */
export interface Selector {
  readonly kind: "game" | "share";
  readonly id: string;
  readonly player?: string;
  readonly request?: string;
  readonly mode?: Mode;
  readonly wish?: Wish;
  readonly text?: Text;
}

const MODES: readonly Mode[] = ["live", "rounds"];
const TIERS: readonly Tier[] = ["low", "medium", "high"];
const LENGTHS: readonly TextLength[] = ["short", "normal", "long"];
const STYLES: readonly TextStyle[] = ["simple", "normal", "literary"];
const SWITCH: Readonly<Record<string, boolean>> = { on: true, off: false };

/** The wishes a page names: each only where it names one there is. */
function wishesOf(params: URLSearchParams): { mode?: Mode; wish?: Wish; text?: Text } {
  const mode = MODES.find((known) => known === params.get("mode"));
  const tier = TIERS.find((known) => known === params.get("tier"));
  const images = SWITCH[params.get("images") ?? ""];
  const sound = SWITCH[params.get("sound") ?? ""];
  const wish: Wish = {
    ...(tier ? { tier } : {}),
    ...(images === undefined ? {} : { images }),
    ...(sound === undefined ? {} : { sound }),
  };
  const length = LENGTHS.find((known) => known === params.get("text-length"));
  const style = STYLES.find((known) => known === params.get("text-style"));
  const text: Text = { ...(length ? { length } : {}), ...(style ? { style } : {}) };
  return {
    ...(mode ? { mode } : {}),
    ...(Object.keys(wish).length > 0 ? { wish } : {}),
    ...(Object.keys(text).length > 0 ? { text } : {}),
  };
}

/** The little the playback-engine keeps, such as browser storage; never throws. */
export interface Memory {
  get(key: string): string | null;
  set(key: string, value: string): void;
  remove(key: string): void;
  keys(): string[];
}

/** What the page was opened for. */
export type Opening =
  | { readonly kind: "resume"; readonly id: string }
  | { readonly kind: "new"; readonly selector: Selector }
  | { readonly kind: "nothing" };

export function opening(params: URLSearchParams): Opening {
  const id = params.get("session");
  if (id) return { kind: "resume", id };
  if (params.has("new")) {
    const game = params.get("game");
    const share = params.get("share");
    if (game) return { kind: "new", selector: { kind: "game", id: game, ...wishesOf(params) } };
    if (share) {
      const player = params.get("player");
      const request = params.get("request");
      const host = { ...(player === null ? {} : { player }), ...(request === null ? {} : { request }) };
      return { kind: "new", selector: { kind: "share", id: share, ...hostIds(host), ...wishesOf(params) } };
    }
  }
  return { kind: "nothing" };
}

const ONCE_PREFIX = "cgl.once.";

/** A session, or what to tell the player about why there is none. */
export type Created = { readonly id: string } | { readonly notice: Notice };

/**
 * Creates a session through the engine's client. The one-time key is kept in
 * pending, for one tab, until the session exists, so a reload while creating
 * answers the same session; a caller may name the key, as a test repeating a
 * creation does.
 */
export async function create(
  client: EngineClient,
  selector: Selector,
  language: string,
  pending: Memory,
  key?: string,
): Promise<Created> {
  const onceKey = `${ONCE_PREFIX}${selector.kind}:${selector.id}`;
  const once = key ?? pending.get(onceKey) ?? randomKey();
  pending.set(onceKey, once);

  const wishes = {
    ...(selector.mode ? { mode: selector.mode } : {}),
    ...(selector.wish ? { wish: selector.wish } : {}),
    ...(selector.text ? { textDefault: selector.text } : {}),
  };
  const body: CreateRequest =
    selector.kind === "game"
      ? { game: selector.id, language, once, ...wishes }
      : { share: selector.id, ...hostIds(selector), language, once, ...wishes };
  try {
    const { data } = await client.postApiEngineSessions(body);
    pending.remove(onceKey);
    return { id: data.id };
  } catch (thrown) {
    const refusal = await refusalOf(thrown);
    if (!refusal) return { notice: notice("errors.serverUnreachable") };
    // Refused: the next try is a new intent, with a new key.
    pending.remove(onceKey);
    return { notice: explain(refusal) };
  }
}

/** The host's IDs a share carries: both, once either is named, or none. */
function hostIds(ids: { player?: string; request?: string }): { player?: string; request?: string } {
  return ids.player !== undefined || ids.request !== undefined
    ? { player: ids.player ?? "", request: ids.request ?? "" }
    : {};
}

function randomKey(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
}

/** A memory that lasts as long as the process, for node and for a browser that keeps nothing. */
export function transientMemory(): Memory {
  const held = new Map<string, string>();
  return {
    get: (key) => held.get(key) ?? null,
    set: (key, value) => void held.set(key, value),
    remove: (key) => void held.delete(key),
    keys: () => [...held.keys()],
  };
}
