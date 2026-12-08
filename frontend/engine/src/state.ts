/** Everything the UI could draw, so a test can play a full game and assert on it without a DOM. */
import type { JournalEntry, Options, SessionText, Settled, Toggles, Topology, UsageReport } from "./client.js";
import { OVER_REASONS, type OverReason, type Phase, type Problem, type Refusal } from "./protocol.js";
import type { Notice, TextKey } from "./texts.js";
import type { VoiceState } from "./voice.js";

/** "reconnecting" means the game is coming back; "failed" means it is not. */
export type ConnectionState =
  | "idle"
  | "connecting"
  | "open"
  | "reconnecting"
  | "closed"
  | "failed";

export interface Utterance {
  readonly id: number;
  /**
   * Who is speaking: the game, or the player, whose lines come from the
   * engine on the `said` stream, typed or as it heard them.
   */
  readonly speaker: "npc" | "player";
  /**
   * Which character, where a genre has two (the topology's seats): "b" is
   * the second, said on the `text-b` stream; anything else the first.
   */
  readonly seat?: "b";
  text: string;
  /** What the engine calls it, by which a picture says whose it is; unset in an old session. */
  name?: string;
  /** The picture drawn for it, once there is one. */
  picture?: string;
  /** Set once the utterance is known to be finished. */
  complete: boolean;
  /**
   * A player's line in a live conversation as the engine understood their
   * speech, on the `heard` stream: it fills in while they speak.
   */
  readonly heard?: boolean;
}

/** "open" is a conversation running with nobody on this end, as a reload leaves it. */
export type Conversation = "idle" | "awaiting" | "open" | "paused";

/** A block that ran, as the Insights feed lists it. */
export interface Run {
  readonly id: number;
  readonly node: string;
  /** Set once the block is ready again. */
  done: boolean;
}

export interface PlaybackEngineState {
  connection: ConnectionState;
  /** The conversation so far, oldest first. */
  utterances: Utterance[];
  /** Status values, for genres that track them, by the game's own names. */
  props: Record<string, string>;
  /**
   * The status fields' names in the player's language, by the game's own
   * names: from the topology, and as they arrive during play. Display only:
   * the values and the theme go by the game's names.
   */
  statusLabels: Record<string, string>;
  /** The two characters' names, where a genre has two, once they are cast. */
  cast: { a: string; b: string } | null;
  /** The latest picture: the session's portrait where it has one. Which scene a picture belongs to, its utterance says. */
  image: string | null;
  /** Audio chunks received; a headless run asserts on the count, not the sound. */
  audioChunks: number;
  /** Audio discards received, each dropping the speech of a reply made again. */
  audioDiscards: number;
  /** Anything the client did not recognise, kept for whoever debugs. */
  notes: string[];
  /**
   * What happened in the session as the engine saw it, oldest first: loaded
   * whole when the page opens, then one entry per "journal" event. Problems
   * are the entries at level warning or error.
   */
  journal: JournalEntry[];
  /** What has gone wrong, said so a player can act on it. */
  problem: Notice | null;
  /** Why the session could not be reached, when the engine refused it. */
  refusal: Refusal | null;
  /** A fault during play that leaves the controls working, such as a rejected key. */
  fault: Notice | null;
  /**
   * What changed in how the game is played, told in the story where it
   * happened and kept there, such as images and sound no longer available.
   */
  notices: Notice[];
  /** A line the player sent whose turn the engine dropped, given back to send again. */
  redo: string | null;
  /** Whether a spoken line was sent and what was heard has not come back yet. */
  hearing: boolean;
  /** The wiring, fetched once. Null until it arrives. */
  topology: Topology | null;
  /** What each block is doing right now, keyed by node name. */
  phases: Record<string, Phase>;
  /** What happened, oldest first: each block that ran since the page opened, the latest ones kept. */
  runs: Run[];
  /** What the session has spent, per block and per model. Null until reported. */
  usage: UsageReport | null;
  /** Whether the gate has released the player's inputs after preparation. */
  started: boolean;
  /** Whether the engine has invited a voice connection, which follows the gate. */
  invited: boolean;
  /** How the player's own audio connection is getting on. */
  voice: VoiceState;
  /** Whether the conversation was let go, as an idle live genre is to stop the billing. */
  paused: boolean;
  /** A pause asked for and awaiting the engine's answer in `paused`. */
  pausing: boolean;
  /** The same, the other way: a resume asked for and not yet live. */
  resuming: boolean;
  /** What the session may run on, for what a switch may turn on. Null until fetched. */
  options: Options | null;
  /** The text length and style: the player's choice, and what holds without one. Null until fetched. */
  text: SessionText | null;
  /** What the session runs on, once it has settled. */
  settled: Settled | null;
  /**
   * Why the game is over, null while it goes on. A game that is over is read
   * back as it was played, and has no controls.
   */
  over: OverReason | "unknown" | null;
}

export function emptyState(): PlaybackEngineState {
  return {
    connection: "idle",
    utterances: [],
    props: {},
    statusLabels: {},
    cast: null,
    image: null,
    audioChunks: 0,
    audioDiscards: 0,
    notes: [],
    journal: [],
    problem: null,
    refusal: null,
    fault: null,
    notices: [],
    redo: null,
    hearing: false,
    topology: null,
    phases: {},
    runs: [],
    usage: null,
    started: false,
    invited: false,
    voice: "idle",
    paused: false,
    pausing: false,
    resuming: false,
    options: null,
    text: null,
    settled: null,
    over: null,
  };
}

/** The text that tells the player, kindly, why their game is over. */
const OVER_TEXT: Record<OverReason | "unknown", TextKey> = {
  content_policy: "over.contentPolicy",
  unknown: "over.unknown",
};

/** Reads an `over` value; one this page does not know is told as an end without a reason. */
export function overReason(value: string | undefined): OverReason | "unknown" {
  return (OVER_REASONS as readonly string[]).includes(value ?? "") ? (value as OverReason) : "unknown";
}

/** What the last line of a finished game says. */
export function overText(over: OverReason | "unknown"): TextKey {
  return OVER_TEXT[over];
}

/** The text that says what each problem means to a player. */
const PROBLEM_TEXT: Record<Problem, TextKey> = {
  no_key: "problems.noKey",
  genre: "problems.genre",
  no_plays: "problems.noPlays",
  key_rejected: "problems.keyRejected",
  no_credit: "problems.noCredit",
  unreachable: "problems.unreachable",
  stale: "problems.stale",
  unknown: "problems.unknown",
  denied: "problems.denied",
  paused: "problems.paused",
  failed: "problems.failed",
  over: "problems.over",
  host_refused: "problems.hostRefused",
};

/** A refusal as a notice: its problem says what to tell the player, its message is the detail. */
export function explain(refusal: Refusal): Notice {
  const key = PROBLEM_TEXT[refusal.problem] ?? PROBLEM_TEXT.failed;
  return refusal.message ? { key, detail: refusal.message } : { key };
}

/** A toggle's name in its JSON form. */
export type ToggleName = keyof Toggles;

/** Whether the settled offer allows a toggle at the settled tier, so it may go on. */
export function allows(state: PlaybackEngineState, toggle: ToggleName): boolean {
  const settled = state.settled;
  if (!settled) return false;
  const offer = state.options?.offers.find((o) => o.offer === settled.offer);
  const tier = offer?.tiers.find((t) => t.tier === settled.choice.tier);
  return tier?.toggles[toggle] ?? false;
}

/**
 * The blocks still running while the game prepares, by name in the wiring's
 * order, without the start itself: steps run side by side, and each drops out
 * as it finishes. None once the game has begun.
 */
export function preparing(state: PlaybackEngineState): string[] {
  if (state.started || !state.topology) return [];
  return state.topology.nodes
    .filter((node) => node.role !== "gate" && state.phases[node.name] === "working")
    .map((node) => node.name);
}

/** Whether this genre makes pictures at all, which is when a pictures switch means something. */
export function makesPictures(state: PlaybackEngineState): boolean {
  return (state.topology?.imagery ?? "") !== "";
}

/** The name a status field shows under: its label in the player's language, else the game's own name. */
export function statusLabel(state: PlaybackEngineState, key: string): string {
  return state.statusLabels[key] ?? key;
}

/** Whether a toggle turns a block of this wiring off and on, so it is worth offering. */
export function switches(state: PlaybackEngineState, toggle: ToggleName): boolean {
  return state.topology?.switches?.includes(toggle) ?? false;
}

/** Whether this genre has anywhere to type, as its wiring declares. */
export function acceptsTypedInput(state: PlaybackEngineState): boolean {
  return !state.over && accepts(state, "text");
}

/** How this genre takes speech, which picks a pause control or hold-to-talk. */
export type VoiceMode = "full-duplex" | "push-to-talk" | null;

export function voiceMode(state: PlaybackEngineState): VoiceMode {
  if (accepts(state, "audio-full-duplex")) return "full-duplex";
  if (accepts(state, "audio-push-to-talk")) return "push-to-talk";
  return null;
}

/**
 * Whether the player may hold a button to talk now: the genre takes
 * push-to-talk and the session settled with voice input on.
 */
export function holdsToTalk(state: PlaybackEngineState): boolean {
  return !state.over && voiceMode(state) === "push-to-talk" && (state.settled?.choice.toggles["audio-in"] ?? false);
}

/**
 * The sound switch beside the microphone in a game played in turns: whether
 * the replies are spoken. Null where there is no switch: a live conversation,
 * a wiring without narration, or narration that is off and may not come back on.
 */
export function narration(state: PlaybackEngineState): boolean | null {
  const settled = state.settled;
  if (state.over || !settled || !switches(state, "audio-out") || voiceMode(state) === "full-duplex") return null;
  const on = settled.choice.toggles["audio-out"];
  if (!on && !allows(state, "audio-out")) return null;
  return on;
}

/**
 * What the audio control draws. Each transition lasts until the far end confirms
 * the change, as both take a round trip; null while there is nothing to press.
 */
export type AudioState = "live" | "pausing" | "paused" | "resuming";

export function audioState(state: PlaybackEngineState): AudioState | null {
  if (state.over || voiceMode(state) !== "full-duplex") return null;
  if (state.pausing) return "pausing";
  if (state.resuming) return "resuming";
  if (state.paused) return "paused";
  if (state.voice === "live") return "live";
  return null;
}

/** Whether an image event's value can be shown; a placeholder adapter sends words where a real one sends a picture. */
export function isPicture(src: string): boolean {
  return src.startsWith("data:") || src.startsWith("http");
}

/** Whether one picture stands for the session rather than for a moment in it. */
export function hasStandingImage(state: PlaybackEngineState): boolean {
  return state.topology?.imagery === "standing";
}

/**
 * Read from the declared inputs: node names break on a rename, and graph shape
 * mistakes a genre's self-seeded prompts for player input.
 */
function accepts(state: PlaybackEngineState, kind: string): boolean {
  return state.topology?.inputs?.includes(kind) ?? false;
}

/** The transcript as plain text, the player's lines marked, which is what a headless assertion wants. */
export function transcript(state: PlaybackEngineState): string {
  return state.utterances.map((u) => (u.speaker === "player" ? `> ${u.text}` : u.text)).join("\n");
}
