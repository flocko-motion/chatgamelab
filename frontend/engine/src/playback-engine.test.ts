import assert from "node:assert/strict";
import { test } from "node:test";
import type { Topology } from "./client.js";
import { PlaybackEngine } from "./playback-engine.js";
import type { Speaker } from "./speaker.js";
import { said } from "./texts.js";
import type { Transport, TransportHandlers } from "./transport.js";

/** A transport the test speaks through, standing in for the engine. */
class FakeTransport implements Transport {
  handlers: TransportHandlers | null = null;
  open(handlers: TransportHandlers): void {
    this.handlers = handlers;
    handlers.onOpen();
  }
  send(): void {}
  close(): void {}
  receive(data: string | ArrayBuffer): void {
    this.handlers?.onMessage(data);
  }
}

/** A speaker that records what it was asked to do. */
class RecordingSpeaker implements Speaker {
  calls: string[] = [];
  play(pcm: ArrayBuffer): void {
    this.calls.push(`play ${pcm.byteLength}`);
  }
  discard(): void {
    this.calls.push("discard");
  }
}

function frame(bytes: number): ArrayBuffer {
  return new ArrayBuffer(bytes);
}

test("each audio frame is played as it arrives, and counted", () => {
  const transport = new FakeTransport();
  const speaker = new RecordingSpeaker();
  const playback = new PlaybackEngine(transport, undefined, speaker);
  playback.connect();

  transport.receive(frame(960));
  transport.receive(frame(480));

  assert.deepEqual(speaker.calls, ["play 960", "play 480"]);
  assert.equal(playback.state.audioChunks, 2);
});

test("an audio discard stops the speech and drops what is queued", () => {
  const transport = new FakeTransport();
  const speaker = new RecordingSpeaker();
  const playback = new PlaybackEngine(transport, undefined, speaker);
  playback.connect();

  transport.receive(frame(960));
  transport.receive(frame(0));
  transport.receive(frame(480));

  // The retried reply speaks from its start.
  assert.deepEqual(speaker.calls, ["play 960", "discard", "play 480"]);
  assert.equal(playback.state.audioChunks, 2, "a discard is no audio");
  assert.equal(playback.state.audioDiscards, 1);
});

test("a headless run counts frames and discards with no speaker", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(frame(960));
  transport.receive(frame(0));

  assert.equal(playback.state.audioChunks, 1);
  assert.equal(playback.state.audioDiscards, 1);
});

/** An event on the session's stream, as the engine frames it. */
function event(stream: string, value: string): string {
  return JSON.stringify({ Stream: stream, Value: value });
}

test("a typed line is drawn when the engine sends it back on said", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  playback.say("I cross the bridge");
  assert.equal(playback.state.utterances.length, 0, "the player's line comes from the engine");

  transport.receive(event("said", "I cross the bridge"));
  transport.receive(event("said", ""));
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text]),
    [["player", "I cross the bridge"]],
  );
  assert.equal(playback.state.hearing, false);
});

// In a live conversation the player's speech comes back on said as it is
// transcribed: one line filling in after the character's, closed by an empty
// delta, and a typed line after it stands on its own.
test("the player's words fill one line on said until it is closed", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("text", "Who goes there?"));
  transport.receive(event("said", "It is"));
  transport.receive(event("said", " me."));
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text, u.complete]),
    [
      ["npc", "Who goes there?", true],
      ["player", "It is me.", false],
    ],
  );

  transport.receive(event("said", ""));
  playback.say("I have a pass");
  transport.receive(event("said", "I have a pass"));
  transport.receive(event("said", ""));
  transport.receive(event("text", "You shall not pass."));
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text, u.complete]),
    [
      ["npc", "Who goes there?", true],
      ["player", "It is me.", true],
      ["player", "I have a pass", true],
      ["npc", "You shall not pass.", false],
    ],
  );
});

// A session stored before the player's lines were closed replays them without
// a close; the reply between two of them keeps them apart.
test("in a live conversation the end of a sentence cut off goes back to it", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.state.topology = { inputs: ["audio-full-duplex"], nodes: [], edges: [] } as unknown as Topology;
  playback.connect();

  for (const [stream, value] of [
    ["text", " Kreuzer, mind"],
    ["said", " take"],
    ["said", ""],
    ["text", "."],
    ["text", ""],
    ["said", " 250 candles"],
    ["text", " One moment"],
    ["said", "?"],
    ["said", ""],
    ["text", ". Let me see."],
    ["text", ""],
    ["said", "Well"],
    ["said", ""],
    // No sentence was cut off here: a silence is a reply of its own.
    ["text", "…"],
  ] as const) {
    transport.receive(event(stream, value));
  }
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text.trim()]),
    [
      ["npc", "Kreuzer, mind."],
      ["player", "take"],
      ["player", "250 candles?"],
      ["npc", "One moment. Let me see."],
      ["player", "Well"],
      ["npc", "…"],
    ],
  );
});

test("a reply ends a player's line that was never closed", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  for (const [stream, value] of [
    ["said", "I knock"],
    ["text", "The door opens."],
    ["text", ""],
    ["said", "I go in"],
  ] as const) {
    transport.receive(event(stream, value));
  }
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text]),
    [
      ["player", "I knock"],
      ["npc", "The door opens."],
      ["player", "I go in"],
    ],
  );
});

test("a spoken line waits for what was heard, which is given back if its turn fails", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  transport.receive(event("text", "The troll looks up."));

  playback.speak(new ArrayBuffer(48_000));
  assert.equal(playback.state.hearing, true);

  transport.receive(event("said", "ich überquere die Brücke"));
  transport.receive(event("said", ""));
  assert.equal(playback.state.hearing, false);
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.speaker, u.text, u.complete]),
    [["npc", "The troll looks up.", true], ["player", "ich überquere die Brücke", true]],
    "the player's line ends the reply before it",
  );

  transport.receive(event("error", JSON.stringify({ code: "turn_failed", text: "The player crosses." })));
  assert.equal(playback.state.redo, "ich überquere die Brücke", "what was heard goes back into the box");
});

test("a clip of which nothing came through ends its wait and says so", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  playback.speak(new ArrayBuffer(48_000));
  transport.receive(event("error", JSON.stringify({ code: "voice_failed", text: "" })));

  assert.equal(playback.state.hearing, false);
  assert.equal(playback.state.fault?.key, "errors.notHeard");
  assert.equal(playback.state.utterances.length, 0);
});

test("features taken away mid-game are said once in the story and stay said past the next reply", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", JSON.stringify({ code: "features_reduced", text: "images,audio-out" })));
  transport.receive(event("text", "The rain keeps falling."));

  assert.deepEqual(playback.state.notices.map((n) => n.key), ["errors.featuresReduced"]);
  assert.equal(playback.state.fault, null);
});

test("features taken away are told as what went: pictures, or sound", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", JSON.stringify({ code: "features_reduced", text: "images" })));
  transport.receive(event("error", JSON.stringify({ code: "features_reduced", text: "audio-in,audio-live" })));

  assert.deepEqual(
    playback.state.notices.map((n) => n.key),
    ["errors.featuresReducedImages", "errors.featuresReducedSound"],
  );
});

test("a game the offers can no longer run is told as at start-up", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("problem", JSON.stringify({ problem: "genre", message: "no offer runs on mock" })));

  assert.equal(playback.state.fault && said(playback.state.fault), "The available AI key cannot run this kind of game.");
});

test("equipping that failed is told by a lead in the player's language, with the error after it", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", JSON.stringify({ code: "equip_failed", text: "openai: unknown tier \"x\"" })));

  assert.deepEqual(playback.state.notices.map(said), ['Something went wrong while preparing the AI: openai: unknown tier "x"']);
});

test("a lowered tier is told with both tiers named", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", JSON.stringify({ code: "tier_lowered", text: "", params: { from: "high", to: "low" } })));

  assert.deepEqual(playback.state.notices.map(said), ["From here on, the game runs at Economy instead of High; the story goes on."]);
});

test("an error the page does not know is a lead with the engine's words after it", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", "the wiring broke"));

  assert.deepEqual(playback.state.notices.map(said), ["Something went wrong: the wiring broke"]);
});

test("a line the session did not take is said, and given back to send again", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  playback.say("I open the door");

  transport.receive(event("error", JSON.stringify({
    code: "input_refused",
    text: "I open the door",
    params: { reason: "the game is over: content_policy" },
  })));

  assert.equal(playback.state.fault && said(playback.state.fault), "Your line did not reach the game. Send it again in a moment.");
  assert.equal(playback.state.redo, "I open the door");
});

test("a replayed voice failure is long past", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("error", JSON.stringify({ code: "voice_failed", text: "" })));
  assert.equal(playback.state.fault, null);
});

test("each block that runs is one entry in what happened, finished once it is ready again", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  const block = (node: string, phase: string) => transport.receive(event("state", JSON.stringify({ node, phase })));

  block("expand", "working");
  block("image", "working");
  block("expand", "ready");
  block("expand", "working");

  assert.deepEqual(
    playback.state.runs.map((r) => [r.node, r.done]),
    [
      ["expand", true],
      ["image", false],
      ["expand", false],
    ],
  );
});

test("a block reported ready without having run adds nothing", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();

  transport.receive(event("state", JSON.stringify({ node: "gate", phase: "ready" })));

  assert.deepEqual(playback.state.runs, []);
});

test("journal events gather in the journal, not among the notes", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport, undefined, new RecordingSpeaker());
  playback.connect();

  const entry = {
    time: "2026-11-23T21:44:49.402Z",
    source: "live-session",
    level: "warning",
    kind: "closed",
    detail: "the provider closed the conversation: remote_hangup",
  };
  transport.receive(JSON.stringify({ Stream: "journal", Value: JSON.stringify(entry) }));

  assert.deepEqual(playback.state.journal, [entry]);
  assert.deepEqual(playback.state.notes, []);
});

/** A voice that records what it was asked to do. */
class RecordingVoice {
  calls: string[] = [];
  async connect(): Promise<void> {
    this.calls.push("connect");
  }
  close(): void {
    this.calls.push("close");
  }
  setSending(): void {}
}

const invitation = (reason = "") => JSON.stringify({ Stream: "connect", Value: reason });

test("an invitation after the provider dropped the conversation connects again by itself", async () => {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  playback.connect();

  transport.receive(invitation());
  await playback.until((s) => s.voice === "live", 1000);
  // The provider hung up; the engine invites again, without waiting for a press.
  transport.receive(invitation());
  await playback.until(() => voice.calls.length === 3, 1000);

  assert.deepEqual(voice.calls, ["connect", "close", "connect"], "the dead connection is replaced");
  assert.equal(playback.state.paused, false);
});

test("an invitation that waits for the press does not connect", () => {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  playback.connect();

  transport.receive(invitation("press"));

  assert.deepEqual(voice.calls, []);
  assert.equal(playback.state.paused, true, "the player is offered the press");
  assert.equal(playback.state.invited, true);
});

test("a conversation let go for silence shows paused, and the press picks it up", async () => {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  playback.connect();

  transport.receive(invitation());
  await playback.until((s) => s.voice === "live", 1000);
  // The engine let the conversation go: nobody had spoken for a while.
  transport.receive(JSON.stringify({ Stream: "pause", Value: "" }));

  assert.equal(playback.state.paused, true, "the game shows paused");
  assert.equal(playback.state.voice, "idle");
  assert.deepEqual(voice.calls, ["connect", "close"], "the audio is let go with it");

  // It waits for the press, then carries on.
  transport.receive(invitation("press"));
  assert.deepEqual(voice.calls, ["connect", "close"], "nothing connects before the press");
  playback.resume();
  await playback.until((s) => s.voice === "live", 1000);
  assert.equal(playback.state.paused, false);
  assert.deepEqual(voice.calls, ["connect", "close", "connect"]);
});

test("a game that is over lets the conversation go and offers nothing to press", async () => {
  const { audioState, acceptsTypedInput, holdsToTalk } = await import("./state.js");
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  playback.connect();

  transport.receive(invitation());
  await playback.until((s) => s.voice === "live", 1000);
  transport.receive(JSON.stringify({ Stream: "over", Value: "content_policy" }));

  assert.equal(playback.state.over, "content_policy");
  assert.deepEqual(voice.calls, ["connect", "close"], "the audio is let go for good");
  assert.equal(audioState(playback.state), null, "no pause or resume control");
  assert.equal(acceptsTypedInput(playback.state), false);
  assert.equal(holdsToTalk(playback.state), false);

  // A late invitation does not bring the controls back.
  playback.resume();
  assert.deepEqual(voice.calls, ["connect", "close"]);
});

test("an end this page does not know is told as an end without a reason", async () => {
  const { overReason } = await import("./state.js");
  assert.equal(overReason("content_policy"), "content_policy");
  assert.equal(overReason("something_new"), "unknown");
});

test("a toggle is worth offering only where it switches a block of the wiring", async () => {
  const { switches } = await import("./state.js");
  const playback = new PlaybackEngine(new FakeTransport(), undefined, new RecordingSpeaker());
  assert.equal(switches(playback.state, "images"), false, "no wiring yet, nothing to switch");
  playback.state.topology = { switches: ["images"] } as unknown as typeof playback.state.topology;
  assert.equal(switches(playback.state, "images"), true);
  assert.equal(switches(playback.state, "audio-out"), false);
});

test("two characters' lines interleave, each its own utterance, and the cast names them", () => {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport, undefined, new RecordingSpeaker());
  playback.connect();
  const send = (Stream: string, Value: string): void => transport.receive(JSON.stringify({ Stream, Value }));

  send("cast", JSON.stringify({ nameA: "Mara", voiceA: "marin", nameB: "Otto", voiceB: "cedar" }));
  send("text", "Who goes ");
  send("text-b", "Just me.");
  send("text", "there?");
  send("text", "");
  send("text-b", "");

  assert.deepEqual(playback.state.cast, { a: "Mara", b: "Otto" });
  assert.deepEqual(
    playback.state.utterances.map((u) => [u.seat ?? "a", u.text, u.complete]),
    [
      ["a", "Who goes there?", true],
      ["b", "Just me.", true],
    ],
  );
});

test("the engine is told how the player speaks on connecting, and again on a change", () => {
  const sent: string[] = [];
  const transport = new (class extends FakeTransport {
    override send(data?: ArrayBuffer | string): void {
      if (typeof data === "string") sent.push(data);
    }
  })();
  const playback = new PlaybackEngine(transport);
  playback.setPushToTalk(true);
  sent.length = 0;
  playback.connect();
  playback.setPushToTalk(true);
  playback.setPushToTalk(false);
  assert.deepEqual(sent, [JSON.stringify({ pushToTalk: true }), JSON.stringify({ pushToTalk: false })]);
});

test("a status field shows its label in the player's language, and its own name without one", async () => {
  const { statusLabel } = await import("./state.js");
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  assert.equal(statusLabel(playback.state, "Health"), "Health", "no labels yet, the game's name");

  transport.receive(event("labels", JSON.stringify({ Health: "Gesundheit" })));
  assert.equal(statusLabel(playback.state, "Health"), "Gesundheit");
  assert.equal(statusLabel(playback.state, "Gold"), "Gold", "a field without a label keeps its name");

  transport.receive(event("labels", "{}"));
  assert.equal(statusLabel(playback.state, "Health"), "Gesundheit", "a failed translation takes nothing away");
});

test("a page that loads later reads the labels off the topology", async () => {
  const { statusLabel } = await import("./state.js");
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  transport.receive(event("labels", JSON.stringify({ Health: "Gesundheit" })));

  const topology = { nodes: [], edges: [], statusLabels: { Gold: "Goldstücke", Health: "Leben" } };
  const client = { getApiEngineSessionsIdTopology: async () => ({ data: topology }) };
  await playback.loadTopology({ client, id: "s1" } as unknown as Parameters<typeof playback.loadTopology>[0]);
  assert.equal(statusLabel(playback.state, "Gold"), "Goldstücke");
  assert.equal(statusLabel(playback.state, "Health"), "Gesundheit", "labels from play stand over the topology's");
});

/** A live conversation the page around the game can hold, and what was asked of the engine and the voice. */
async function liveGame(pause: () => Promise<void> = async () => {}) {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  const client = {
    postApiEngineSessionsIdPause: async () => {
      voice.calls.push("pause");
      await pause();
    },
  };
  const session = { client, id: "s1" } as unknown as Parameters<typeof playback.pause>[0];
  playback.connect();
  transport.receive(invitation());
  await playback.until((s) => s.voice === "live", 1000);
  /** The engine lets the conversation go, and invites for the press, as it does after every pause. */
  const paused = () => {
    transport.receive(event("pause", ""));
    transport.receive(invitation("press"));
  };
  return { transport, voice, playback, session, paused };
}

test("a held game lets the conversation go and picks it up afterwards", async () => {
  const { voice, playback, session, paused } = await liveGame();

  await playback.setHeld(session, true);
  paused();
  assert.deepEqual(voice.calls, ["connect", "pause", "close"]);

  await playback.setHeld(session, false);
  await playback.until((s) => s.voice === "live", 1000);
  assert.equal(playback.state.paused, false);
  assert.deepEqual(voice.calls, ["connect", "pause", "close", "connect"]);
});

test("a conversation the player paused stays paused after a hold", async () => {
  const { voice, playback, session, paused } = await liveGame();
  await playback.pause(session);
  paused();

  await playback.setHeld(session, true);
  await playback.setHeld(session, false);

  assert.equal(playback.state.paused, true);
  assert.deepEqual(voice.calls, ["connect", "pause", "close"]);
});

test("a hold that ends before the engine confirmed the pause still picks the conversation up", async () => {
  const { voice, playback, session, paused } = await liveGame();

  await playback.setHeld(session, true);
  await playback.setHeld(session, false);
  assert.deepEqual(voice.calls, ["connect", "pause"], "nothing connects while the pause is under way");
  paused();

  await playback.until((s) => s.voice === "live", 1000);
  assert.deepEqual(voice.calls, ["connect", "pause", "close", "connect"]);
});

test("a hold that ends early picks the conversation up once, also when the invitation outruns the pause", async () => {
  const { transport, voice, playback, session } = await liveGame();
  await playback.setHeld(session, true);
  await playback.setHeld(session, false);

  transport.receive(invitation("press"));
  assert.deepEqual(voice.calls, ["connect", "pause"], "the pause would close what connects now");
  transport.receive(event("pause", ""));

  await playback.until((s) => s.voice === "live", 1000);
  assert.deepEqual(voice.calls, ["connect", "pause", "close", "connect"]);
  assert.equal(playback.state.paused, false);
});

test("a held game answers no invitation before the hold ends", async () => {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  const session = { client: {}, id: "s1" } as unknown as Parameters<typeof playback.pause>[0];
  playback.connect();

  await playback.setHeld(session, true);
  transport.receive(invitation());
  assert.deepEqual(voice.calls, []);

  await playback.setHeld(session, false);
  await playback.until((s) => s.voice === "live", 1000);
  assert.deepEqual(voice.calls, ["connect"]);
});

test("a conversation still connecting when the hold begins is let go once it stands", async () => {
  const transport = new FakeTransport();
  const voice = new RecordingVoice();
  let connected = (): void => {};
  voice.connect = () => {
    voice.calls.push("connect");
    return new Promise<void>((resolve) => (connected = resolve));
  };
  const playback = new PlaybackEngine(transport, voice, new RecordingSpeaker());
  const client = { postApiEngineSessionsIdPause: async () => void voice.calls.push("pause") };
  const session = { client, id: "s1" } as unknown as Parameters<typeof playback.pause>[0];
  playback.connect();
  transport.receive(invitation());

  await playback.setHeld(session, true);
  assert.deepEqual(voice.calls, ["connect"]);
  connected();
  await playback.until((s) => s.pausing, 1000);
  assert.deepEqual(voice.calls, ["connect", "pause"]);
});

test("a pause the engine refused leaves nothing to pick up", async () => {
  const { voice, playback, session } = await liveGame(async () => {
    throw new Error("no");
  });
  await playback.setHeld(session, true);
  await playback.setHeld(session, false);
  assert.equal(playback.state.voice, "live");
  assert.deepEqual(voice.calls, ["connect", "pause"]);
});

test("a game without a conversation is held and let go without a word", async () => {
  const playback = new PlaybackEngine(new FakeTransport());
  const session = { client: {}, id: "s1" } as unknown as Parameters<typeof playback.pause>[0];
  playback.connect();
  await playback.setHeld(session, true);
  await playback.setHeld(session, false);
  assert.equal(playback.state.paused, false);
  assert.equal(playback.state.problem, null);
});

/** What each of the game's utterances shows: its text and its picture. */
function scenes(playback: PlaybackEngine): [string, string | undefined][] {
  return playback.state.utterances.filter((u) => u.speaker === "npc").map((u) => [u.text, u.picture]);
}

/** One whole reply on the text stream, opening with a name unless it is of an old session. */
function reply(text: string, name?: string): string[] {
  return [...(name ? [event("text", `\u0002${name}`)] : []), event("text", text), event("text", "")];
}

function picture(name: string, src: string): string {
  return event("image", JSON.stringify({ name, src }));
}

function played(...events: string[]): PlaybackEngine {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  for (const e of events) transport.receive(e);
  return playback;
}

const ONE = "data:image/png;base64,b25l";
const TWO = "data:image/png;base64,dHdv";

test("a picture that comes after the player has acted goes to the scene it was drawn for", () => {
  const acted = [...reply("The bridge.", "a-1"), event("said", "I cross")];
  const beforeTheNext = played(...acted, picture("a-1", ONE), ...reply("The far side.", "a-2"), picture("a-2", TWO));
  const afterTheNext = played(...acted, ...reply("The far side.", "a-2"), picture("a-1", ONE), picture("a-2", TWO));

  for (const playback of [beforeTheNext, afterTheNext]) {
    assert.deepEqual(scenes(playback), [["The bridge.", ONE], ["The far side.", TWO]]);
  }
});

test("a picture that comes before its scene's text waits for that scene", () => {
  const playback = played(...reply("The bridge.", "a-1"), picture("a-2", TWO));
  assert.deepEqual(scenes(playback), [["The bridge.", undefined]]);

  const told = played(...reply("The bridge.", "a-1"), picture("a-2", TWO), event("said", "I cross"), ...reply("The far side.", "a-2"));
  assert.deepEqual(scenes(told), [["The bridge.", undefined], ["The far side.", TWO]]);
});

test("a scene without a picture, and a picture without a scene, shift no other", () => {
  const playback = played(
    ...reply("The bridge.", "a-1"),
    event("error", JSON.stringify({ code: "image_failed", text: "" })),
    // The turn failed before its text: its picture has no scene.
    event("text", "\u0002a-2"),
    picture("a-2", ONE),
    ...reply("The far side.", "a-3"),
    picture("a-3", TWO),
  );
  assert.deepEqual(scenes(playback), [["The bridge.", undefined], ["The far side.", TWO]]);
});

test("a reply made again keeps its picture, and its name is no text", () => {
  const playback = played(
    event("text", "\u0002a-1"),
    event("text", "The bri"),
    picture("a-1", ONE),
    event("text", "\u0018"),
    event("text", "The bridge."),
    event("text", ""),
  );
  assert.deepEqual(scenes(playback), [["The bridge.", ONE]]);
});

test("a name heard late, from the history, names the scene already being told", () => {
  const playback = played(event("text", "The bri"), event("text", "\u0002a-1"), event("text", "dge."), picture("a-1", ONE));
  assert.deepEqual(scenes(playback), [["The bridge.", ONE]]);
});

test("the pictures of an old session, which name no scene, go where they always went", () => {
  const playback = played(
    // Before any line: the next one's. After its line: that line's. Once that has one: the next.
    event("image", ONE),
    ...reply("The bridge."),
    event("image", TWO),
    ...reply("The far side."),
    ...reply("The road."),
    event("image", ONE),
    // The session goes on, and its pictures name their scenes.
    event("image", TWO),
    ...reply("The town.", "a-1"),
    picture("a-1", ONE),
  );
  assert.deepEqual(scenes(playback), [
    ["The bridge.", ONE],
    ["The far side.", TWO],
    ["The road.", ONE],
    ["The town.", ONE],
  ]);
  assert.equal(playback.state.image, ONE);
});

/** Reloads a page whose engine sends live events while its history is on the way. */
async function reloaded(history: string[], live: string[], after: string[] = []): Promise<PlaybackEngine> {
  const transport = new FakeTransport();
  const playback = new PlaybackEngine(transport);
  playback.connect();
  const client = {
    getApiEngineSessionsIdTopology: async () => ({ data: { nodes: [], edges: [] } }),
    getApiEngineSessionsIdState: async () => ({ data: { phases: {}, props: {}, started: true } }),
    getApiEngineSessionsIdOptions: async () => ({ data: {} }),
    getApiEngineSessionsIdHistory: async () => {
      for (const e of live) transport.receive(e);
      return { data: history.map((e) => JSON.parse(e) as unknown) };
    },
    getApiEngineSessionsIdJournal: async () => ({ data: [] }),
  };
  await playback.rebuild({ client, id: "s1" } as unknown as Parameters<typeof playback.rebuild>[0]);
  for (const e of after) transport.receive(e);
  return playback;
}

test("a scene that starts while the page reloads stands after the history, with its own picture", async () => {
  const told = [...reply("The bridge.", "a-1"), picture("a-1", ONE), event("said", "I cross")];
  const begun = event("text", "\u0002a-2");
  const rest = [event("text", "side."), event("text", ""), picture("a-2", TWO)];
  const want = [["The bridge.", ONE], ["The far side.", TWO]];

  // Its start is in the history read, or came after it.
  assert.deepEqual(scenes(await reloaded([...told, begun], [begun, event("text", "The far ")], rest)), want);
  assert.deepEqual(scenes(await reloaded(told, [begun, event("text", "The far ")], rest)), want);
});

test("what the history holds already is not told again by the events that came meanwhile", async () => {
  const history = [...reply("The bridge.", "a-1"), event("said", "I cross"), ...reply("The far side.", "a-2")];
  const want = [["The bridge.", undefined], ["The far side.", TWO]];

  const whole = await reloaded(history, [event("said", "I cross"), ...reply("The far side.", "a-2"), picture("a-2", TWO)]);
  assert.deepEqual(scenes(whole), want);
  assert.equal(whole.state.utterances.length, 3);
  // The page came in its middle.
  assert.deepEqual(scenes(await reloaded(history, [event("text", "side."), event("text", ""), picture("a-2", TWO)])), want);
});

test("a change of the text's length shows what the session then has; refused, it stays as it was", async () => {
  const playback = new PlaybackEngine(new FakeTransport());
  const changed = { own: { length: "short" }, default: { length: "normal", style: "simple" } };
  let refuses = false;
  const asked: unknown[] = [];
  const client = {
    putApiEngineSessionsIdText: async (_id: string, change: unknown) => {
      asked.push(change);
      if (refuses) throw new Error("away");
      return { data: changed };
    },
  };
  const session = { client, id: "s1" } as unknown as Parameters<typeof playback.setText>[0];

  assert.equal(await playback.setText(session, { length: "short" }), true);
  assert.deepEqual(playback.state.text, changed);

  refuses = true;
  assert.equal(await playback.setText(session, { length: "" }), false);
  assert.deepEqual(playback.state.text, changed);
  assert.deepEqual(asked, [{ length: "short" }, { length: "" }]);
});

test("two quick picks reach the engine one after the other", async () => {
  const playback = new PlaybackEngine(new FakeTransport());
  const asked: unknown[] = [];
  let answerFirst = () => {};
  const client = {
    putApiEngineSessionsIdText: async (_id: string, change: { length?: string; style?: string }) => {
      asked.push(change);
      if (asked.length === 1) await new Promise<void>((resolve) => (answerFirst = resolve));
      return { data: { own: change, default: {} } };
    },
  };
  const session = { client, id: "s1" } as unknown as Parameters<typeof playback.setText>[0];

  const first = playback.setText(session, { length: "short" });
  const second = playback.setText(session, { length: "long" });
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.deepEqual(asked, [{ length: "short" }]);

  answerFirst();
  await Promise.all([first, second]);
  assert.deepEqual(asked, [{ length: "short" }, { length: "long" }]);
  assert.deepEqual(playback.state.text?.own, { length: "long" });
});
