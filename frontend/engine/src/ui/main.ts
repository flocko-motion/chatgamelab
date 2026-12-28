/**
 * Browser entry point. Its only jobs are constructing the headless playback-engine,
 * pointing a view at its state, and piping input into it.
 */
import { engineClient, liveURL, ownHead, refusalOf, type SessionRef } from "../client.js";
import { PlaybackEngine } from "../playback-engine.js";
import { create, opening, transientMemory, type Memory, type Opening, type Selector } from "../launch.js";
import { explain, holdsToTalk, narration } from "../state.js";
import { language, notice, said, text, themeLabel, useLanguage, type Notice } from "../texts.js";
import { TappedTransport, WebSocketTransport } from "../transport.js";
import { LaunchPanel } from "./launch.js";
import { framing, hearPlatform, mountEmbed, tellPlatform } from "./embed.js";
import { feedbackButton, sessionAddress } from "../embed.js";
import { gameEntry } from "../game-entry.js";
import { feedbackLayer, mountFeedback } from "./feedback.js";
import { mountHold } from "./hold.js";
import { AudioIO, handedContext } from "./audio.js";
import { Speaking, speaks } from "../speaking.js";
import { SeatedVoice } from "./voice.js";
import { HoldToTalk, keepSpace, LiveHold } from "./talk.js";
import { Collapsibles } from "./collapse.js";
import { mountInsightsSplit, mountSplit } from "./split.js";
import { View } from "./view.js";
import { Details } from "./details.js";
import { startDebugging, type Debugging } from "./debug.js";
import { Insights } from "./insights.js";
import { InsightsTabs } from "./tabs.js";
import { Guardrail } from "./guardrail.js";
import { Problems } from "./problems.js";
import { DebugSnapshot } from "./debug-snapshot.js";
import { PicturesSwitch } from "./pictures.js";
import { TellingLists } from "./telling.js";
import { DisplayRows } from "./display.js";
import { Subtitles } from "./subtitles.js";
import { Avatar } from "./avatar.js";
import { mountSettings } from "./settings.js";
import { labelPage, pageTitle } from "./labels.js";
import { mountBackground } from "./theme/backgrounds/index.js";
import { PRESETS } from "./theme/presets/index.js";
import { textRenderer } from "./theme/text-effects/index.js";
import { fromGenerated, mergeTheme } from "./theme/resolve.js";

function required<T extends Element>(selector: string): T {
  const element = document.querySelector<T>(selector);
  if (!element) throw new Error(`missing element ${selector}`);
  return element;
}

// The engine is served from the page's origin, in the platform and in the dev server alike.
const client = engineClient(location.origin);
const params = new URLSearchParams(location.search);
// Framed by another website: the plain game, and the host's CSS.
mountEmbed(params);
// Only the one-time key of a creation under way, for this tab: sessions are
// remembered by whoever opens the page, the platform or the address.
const pending = browserMemory(() => sessionStorage);
// What this browser keeps between games. Here, as starting a session reads it.
const preferences = browserMemory(() => localStorage);
// Whether a game played in turns reads its replies aloud is the player's
// choice too, kept by this browser as push-to-talk is: it is the next game's
// default, which the start panel shows and an embed's `data-sound` overrides.
// Off, the server makes no voice, which costs nothing. The web app's start
// panel keeps the same keys (`frontend/src/features/play/lib/remembered.ts`).
const SOUND = "cgl.sound";
const launch = new LaunchPanel({
  panel: required<HTMLElement>("#launch"),
  text: required<HTMLElement>("#launch-text"),
  actions: required<HTMLElement>("#launch-actions"),
  scene: required<HTMLElement>(".scene-area"),
});

// Before anything is said, so the first words are already in the player's language.
await useLanguage(params.get("lang") ?? navigator.language, location.href);
labelPage();
// The site's name titles the tab until the game's is known; a server that
// does not say it (the engine's own dev server) leaves the tab to the game.
let siteName: string | undefined;
let privacyURL: string | undefined;
void client
  .getApiSite()
  .then((site) => {
    siteName = site.data.branding.siteName;
    privacyURL = site.data.branding.privacyUrl;
    if (!document.title) document.title = pageTitle(undefined, siteName);
  })
  .catch(() => {});

const opened = opening(params);
const sessionID = await resolve(opened);
launch.hide();
if (params.get("session") !== sessionID) {
  // The address is now the session's, so a reload resumes it.
  history.replaceState(null, "", sessionAddress(sessionID, params));
}
const session: SessionRef = { client, id: sessionID };

// The voice is the player's own connection to the model. It is handed to the
// core rather than opened here, because when it opens is the engine's call:
// nothing connects until the game has begun.
// Assigned once the view exists. The transport has to be built before the
// playback-engine, and the playback-engine before the view, so the one thing that closes the
// circle is handed over afterwards.
let recover = (): void => {};

// The speaker plays a spoken reply's audio as it arrives over the session's
// connection, as an Adventure's narration does; it also records push-to-talk.
const audio = new AudioIO(new URL("./mic-worklet.js", import.meta.url).href, handedContext());
// Sound may only start with a touch, and any will do. A live conversation has
// its own connection for sound, so there is nothing to wake.
for (const touch of ["touchend", "click", "keydown"]) {
  document.addEventListener(touch, () => narration(playback.state) && audio.wake(), { capture: true, passive: true });
}
window.addEventListener("pagehide", () => audio.release());
// Tapped, so a dev server's debug recorder sees every frame; on any other
// server nobody listens.
const transport = new TappedTransport(new WebSocketTransport(liveURL(session, location.origin), () => recover()));
const openedAt = new Date().toISOString();
// One connection per seat: a scene of two characters has two.
// Without a microphone a live conversation still opens, and the player types.
const voice = new SeatedVoice(
  session,
  (): readonly string[] | undefined => playback.state.topology?.seats,
  (found) => view.setNoMicrophone(!found),
  (stream) => avatar.hear(stream),
);
const playback: PlaybackEngine = new PlaybackEngine(transport, voice, audio);

// Push-to-talk in a live conversation is the player's choice, kept by this
// browser; `?ptt=1` or `?ptt=0` in the address sets it, so a room of devices
// can be prepared by their links. In a loud room the character then hears
// only whoever holds the button.
const PUSH_TO_TALK = "cgl.pushToTalk";
const askedPushToTalk = params.get("ptt");
if (askedPushToTalk === "1" || askedPushToTalk === "0") preferences.set(PUSH_TO_TALK, askedPushToTalk);
let pushToTalk = preferences.get(PUSH_TO_TALK) === "1";
voice.setPushToTalk(pushToTalk);
playback.setPushToTalk(pushToTalk);
const typed = required<HTMLInputElement>("#typed");
const hold = required<HTMLButtonElement>("#hold");
const sound = required<HTMLButtonElement>("#sound");

const details = new Details(
  required<HTMLElement>("#details-title"),
  required<HTMLElement>("#details"),
  required<HTMLElement>("#usage"),
  session,
);
/** A block or wire picked anywhere opens its tab. */
const pick = (show: () => Promise<void>): void => {
  tabs.select("block");
  void show();
};
const guardrail = new Guardrail(
  required<HTMLElement>("#guardrail"),
  session,
  (name) => pick(() => details.show(name)),
);
const tabs = new InsightsTabs(
  required<HTMLElement>(".insights-details"),
  required<HTMLElement>("#insights-tabs"),
  (tab) => {
    // A folded lower pane opens when one of its tabs is picked.
    collapsibles.open("details");
    // The guardrail is read afresh whenever its tab opens: someone may have
    // changed it, here or in another tab.
    if (tab === "guardrail") void guardrail.show();
  },
);
const problems = new Problems(
  required<HTMLElement>("#problems"),
  (source) => pick(() => details.show(source)),
  (source) => !!playback.state.topology?.nodes.some((node) => node.name === source),
);

const debugSnapshot = new DebugSnapshot(
  required<HTMLElement>("#snapshot"),
  session,
  () => playback.state,
  () => privacyURL,
);

const view = new View({
  root: required<HTMLElement>("main"),
  title: required<HTMLElement>("#title"),
  props: required<HTMLElement>("#props"),
  graph: required<HTMLElement>("#graph"),
  background: required<HTMLElement>("#background"),
  scroll: required<HTMLElement>("#scroll"),
  feed: required<HTMLElement>("#feed"),
  preparing: required<HTMLElement>("#preparing"),
  thinking: required<HTMLElement>("#thinking"),
  thinkingText: required<HTMLElement>("#thinking-text"),
  talk: required<HTMLButtonElement>("#talk"),
  audio: required<HTMLElement>("#audio"),
  audioLabel: required<HTMLElement>("#audio-label"),
  typed,
  hold,
  sound,
  ptt: required<HTMLButtonElement>("#ptt"),
  pttLabel: required<HTMLElement>("#ptt-label"),
  keys: required<HTMLButtonElement>("#keys"),
  mine: required<HTMLButtonElement>("#mine"),
  mineLabel: required<HTMLElement>("#mine-label"),
  holdLive: required<HTMLButtonElement>("#hold-live"),
  compose: required<HTMLElement>("#compose"),
  inputs: required<HTMLElement>(".input-wrap"),
  notice: required<HTMLElement>("#notice"),
  noticeText: required<HTMLElement>("#notice-text"),
  standing: required<HTMLElement>("#standing"),
  sceneArea: required<HTMLElement>(".scene-area"),
  dock: required<HTMLElement>("#dock"),
  send: required<HTMLButtonElement>("#send"),
  lightbox: required<HTMLElement>("#lightbox"),
}, {
  text: textRenderer,
  background: mountBackground,
}, {
  onNodeClick: (name) => pick(() => details.show(name)),
  onBackgroundClick: () => {
    details.clear(playback.state);
    tabs.select("usage");
  },
  onEdgeClick: (from, to, kind) => pick(() => details.showEdge(from, to, kind)),
  onEnlarged: (open) => tellPlatform({ type: "cgl-picture", open }),
});

// The way out of the game, for a player the web app has somewhere to take
// (`?back`); it shows where the web app hides its own bar (low.css).
const back = required<HTMLButtonElement>("#back");
back.hidden = !params.has("back");
back.addEventListener("click", () => tellPlatform({ type: "cgl-leave" }));

mountSettings(required<HTMLButtonElement>("#settings"), required<HTMLElement>("#settings-menu"));

// The game itself, in the web app's editor over it, where the web app offers it.
const gameEntries = {
  edit: required<HTMLButtonElement>("#edit-game"),
  view: required<HTMLButtonElement>("#view-game"),
};
for (const button of Object.values(gameEntries)) {
  button.addEventListener("click", () => tellPlatform({ type: "cgl-game" }));
  keepSpace(button);
}
hearPlatform((message) => {
  const entry = gameEntry(message);
  if (!entry) return;
  gameEntries.edit.hidden = entry !== "edit";
  gameEntries.view.hidden = entry !== "view";
});

const insights = new Insights({
  switch: required<HTMLButtonElement>("#insights-switch"),
  label: required<HTMLElement>("#insights-label"),
  hide: required<HTMLButtonElement>("#insights-hide"),
  panel: required<HTMLElement>("#insights"),
  runsTitle: required<HTMLElement>("#runs-title"),
  runs: required<HTMLOListElement>("#runs"),
  close: required<HTMLButtonElement>("#details-close"),
}, {
  onRun: (name) => pick(() => details.show(name)),
  isBlock: (source) => !!playback.state.topology?.nodes.some((node) => node.name === source),
  onClose: () => details.clear(playback.state),
});

// The game's theme applies once the session says which. The player may then try
// the others: that changes this page only, and a reload brings the game's back.
const themes = required<HTMLSelectElement>("#theme");

/** Names the themes in the current language, the default first; the one in use stays selected. */
function nameThemes(): void {
  const inUse = themes.value;
  const others = Object.keys(PRESETS)
    .filter((name) => name !== "default")
    .sort((a, b) => themeLabel(a).localeCompare(themeLabel(b), language()));
  themes.replaceChildren(...["default", ...others].map((name) => new Option(themeLabel(name), name)));
  if (inUse) themes.value = inUse;
}
nameThemes();

function useTheme(preset: string): void {
  themes.value = preset;
  view.setTheme(mergeTheme(fromGenerated({ preset })), preset);
}

useTheme("default");
themes.addEventListener("change", () => useTheme(themes.value));

mountSplit(required<HTMLElement>("#split"));
mountInsightsSplit(
  required<HTMLElement>("#insights-split"),
  required<HTMLElement>("#insights"),
  required<HTMLElement>(".insights-graph"),
  required<HTMLElement>(".insights-details"),
);
const collapsibles = new Collapsibles(required<HTMLElement>("#insights"), {
  graph: required<HTMLButtonElement>("#graph-fold"),
  details: required<HTMLButtonElement>("#details-fold"),
});

const pictures = new PicturesSwitch(required<HTMLButtonElement>("#pictures"), (on) =>
  void playback.setToggle(session, "images", on),
);

const telling = new TellingLists(
  required<HTMLSelectElement>("#text-length"),
  required<HTMLSelectElement>("#text-style"),
  (choice) => playback.setText(session, choice),
);

// How the genre's game is shown, kept by this browser for each genre. A game
// on another website has no Settings to switch it back, and the host styles
// the dialogue's parts, so it stays with the dialogue.
const embedded = document.body.hasAttribute("data-embedded");
const display = new DisplayRows(
  required<HTMLElement>("#display-options"),
  preferences,
  () => {
    subtitles.render(playback.state, showsSubtitles());
    avatar.render(playback.state, showsAvatar());
  },
  { conversation: "avatar" },
);
const subtitles = new Subtitles(required<HTMLElement>("main"), required<HTMLElement>("#subtitles"));
const showsAvatar = (): boolean => !embedded && display.value("conversation") === "avatar";
// The avatar has the subtitles over it, as the picture has.
const showsSubtitles = (): boolean => showsAvatar() || (!embedded && display.value("conversation") === "subtitles");
// Experimental (#745): the game's own head speaks the character's lines. A game
// that has one shows it unless the player picked another display; one that has
// none does not offer it.
let asked: Promise<ArrayBuffer | null> | null = null;
function headOfGame(): Promise<ArrayBuffer | null> {
  asked ??= ownHead(session, location.origin);
  return asked;
}
function offerHead(): void {
  if (asked || embedded || !display.declares("conversation", "avatar")) return;
  headOfGame().then(
    (head) => head && display.suit("conversation", "avatar"),
    (thrown: unknown) => console.warn("the game's head could not be fetched", thrown),
  );
}
const avatar = new Avatar(
  required<HTMLElement>("main"),
  required<HTMLElement>("#avatar"),
  headOfGame,
  (on) => voice.setMuted(on),
);
/** A remembered yes or no, or nothing for a choice never made in this browser. */
function remembered(key: string): boolean | undefined {
  const kept = preferences.get(key);
  return kept === "1" ? true : kept === "0" ? false : undefined;
}

/** Turns the spoken replies on or off: silent at once, and no voice made from the next reply. */
function setSound(on: boolean): void {
  if (!on) audio.discard();
  audio.muted = !on;
  void playback.setToggle(session, "audio-out", on).then((done) => {
    // Refused: the speaker follows what the session still does.
    if (!done) audio.muted = narration(playback.state) === false;
  });
}

sound.addEventListener("click", () => {
  if (sound.disabled) return;
  const on = sound.dataset.state !== "on";
  preferences.set(SOUND, on ? "1" : "0");
  setSound(on);
});

// What the session last said about its narration, so the speaker follows a
// change made anywhere: here or in another tab.
let narrating: boolean | null = null;

// A dropped turn's line goes back into the box once, unless the player has
// started typing something else, so sending it again is one press.
let givenBack: string | null = null;

// Hold to talk, or Space while not typing; release sends what was said.
const talk = new HoldToTalk(hold, audio, {
  onClip: (clip) => {
    view.awaitReply();
    playback.speak(clip);
  },
  onDenied: () => playback.fault(notice("errors.noMicrophone")),
}, () => document.activeElement === typed);

// In a live conversation with push-to-talk: hold, or tap to latch, to be heard.
view.setPushToTalk(pushToTalk);
const liveHold = new LiveHold(
  required<HTMLButtonElement>("#hold-live"),
  required<HTMLElement>("#hold-live-label"),
  { onHeld: (held) => voice.setHeld(held) },
  () => document.activeElement === typed,
);
required<HTMLButtonElement>("#ptt").addEventListener("click", () => {
  pushToTalk = !pushToTalk;
  preferences.set(PUSH_TO_TALK, pushToTalk ? "1" : "0");
  liveHold.cancel();
  voice.setPushToTalk(pushToTalk);
  playback.setPushToTalk(pushToTalk);
  view.setPushToTalk(pushToTalk);
});

// The web app keeps its feedback form back while the narrator speaks.
const speaking = new Speaking((now) => tellPlatform({ type: "cgl-speaking", speaking: now }));
audio.onSounding = () => speaking.set(speaks(playback.state, audio.sounding));

// Typing in a live conversation: the keyboard button opens a text field and
// shuts the microphone meanwhile, so the keys are not heard as speech.
let keyboard = false;
function setKeyboard(on: boolean): void {
  keyboard = on;
  if (on) liveHold.cancel();
  voice.setTyping(on);
  view.setKeyboard(on);
}
required<HTMLButtonElement>("#keys").addEventListener("click", () => setKeyboard(!keyboard));
typed.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && keyboard) setKeyboard(false);
});

// Whether the player sees their own spoken words, kept by this browser: on
// unless turned off, as on a screen the whole class can see.
const SHOW_MINE = "cgl.showMine";
let showMine = preferences.get(SHOW_MINE) !== "0";
view.setShowMine(showMine);
required<HTMLButtonElement>("#mine").addEventListener("click", () => {
  showMine = !showMine;
  preferences.set(SHOW_MINE, showMine ? "1" : "0");
  view.setShowMine(showMine);
});

playback.subscribe((state) => {
  document.title = pageTitle(state.topology?.title, siteName);
  view.render(state);
  display.render(state);
  offerHead();
  subtitles.render(state, showsSubtitles());
  avatar.render(state, showsAvatar());
  const now = narration(state);
  if (now !== narrating) {
    narrating = now;
    if (now !== null) audio.muted = !now;
  }
  speaking.set(speaks(state, audio.sounding));
  // Paused, ended or switched off: whatever was held is let go.
  if (!view.holdsLive) liveHold.cancel();
  // Voice input went off, or the game cannot be played: a recording goes.
  if (!holdsToTalk(state) || hold.disabled) talk.cancel();
  pictures.render(state);
  telling.render(state);
  details.refresh(state);
  insights.render(state);
  problems.render(state.journal);
  tabs.count("problems", Problems.count(state.journal));
  if (state.redo !== givenBack) {
    givenBack = state.redo;
    if (givenBack !== null && !typed.value) typed.value = givenBack;
  }
});

// A socket hears only what happens once it is open: a dropped one misses what
// was said while it was away, and the first one what happened between the
// page reading the session and the socket opening (the game may have begun
// meanwhile). So each open rebuilds rather than carries on: the same path a
// reload takes.
recover = () => {
  view.reset();
  void playback.rebuild(session);
};

// A reload has to rebuild what it missed before it starts listening, or the
// first live event would land on an empty page.
void playback.restore(session).then(async () => {
  const topology = playback.state.topology;
  if (topology?.theme && topology.theme in PRESETS) useTheme(topology.theme);
  required<HTMLElement>("#theme-row").hidden = !topology;
  // A developer can let Claude look into this session through the debug
  // relay; it records from here, before the live connection opens.
  let debugging: Debugging | null = null;
  if (topology?.dev) {
    debugging = startDebugging(
      playback,
      transport,
      { game: topology.title ?? topology.name, session: sessionID, started: openedAt },
      required<HTMLElement>(".insights-graph"),
    );
  }
  if (topology?.language) {
    // The session's language is fixed at creation, and wins over the page's.
    document.documentElement.lang = topology.language;
    await useLanguage(topology.language, location.href);
    labelPage();
    nameThemes();
    talk.refresh();
    liveHold.refresh();
    insights.relabel();
    tabs.relabel();
    debugSnapshot.relabel();
    collapsibles.relabel();
    debugging?.relabel();
    view.render(playback.state);
  }
  // A page that opens on the guardrail's tab reads it once the language is set.
  if (tabs.current === "guardrail") void guardrail.show();
  playback.connect();
});

// A form lies over the game: what is being said is dropped, and a live
// conversation waits until the form is gone.
const holdGame = (held: boolean): void => {
  if (held) {
    talk.cancel();
    liveHold.cancel();
  }
  void playback.setHeld(session, held);
};
mountHold(holdGame);
// A game asks for feedback where a form applies: in the web app through its
// form, elsewhere in a layer of the page's own.
const feedback = feedbackButton(framing(), params);
if (feedback) {
  const game = required<HTMLElement>("main");
  const button = required<HTMLButtonElement>(feedback.place === "bar" ? "#bar-feedback" : "#feedback");
  const open =
    feedback.opens === "platform"
      ? () => {
          // The form opens in the web app, which the enlarged scene would cover.
          view.shrink();
          tellPlatform({ type: "cgl-feedback" });
        }
      : feedbackLayer(
          {
            button,
            layer: required<HTMLElement>("#feedback-layer"),
            close: required<HTMLButtonElement>("#feedback-close"),
          },
          session,
          () => document.documentElement.lang,
          (opened) => {
            game.inert = opened;
            holdGame(opened);
          },
        );
  void mountFeedback(button, session, open);
}

// One control for the whole conversation, because a live one has two states
// worth being in: open, where the character hears everything and the meter
// runs, and let go, which costs nothing and remembers everything. The view
// decides how it looks; this only says which way the press goes.
const pause = required<HTMLButtonElement>("#talk");
pause.addEventListener("click", () => {
  if (pause.disabled) return;
  if (playback.state.paused) playback.resume();
  else void playback.pause(session);
});

// What is visible is the view's business, decided from the wiring. This only
// has to say what happens when somebody uses it.
const compose = required<HTMLFormElement>("#compose");
compose.addEventListener("submit", (event) => {
  event.preventDefault();
  const text = typed.value.trim();
  if (!text || typed.disabled) return;
  typed.value = "";
  // The player's line comes back from the engine, on `said`.
  view.awaitReply();
  playback.say(text);
});

/**
 * Comes to a session: plays the one named, or creates one for a game or a
 * share, as the standalone server opens the page. On the platform the web
 * app has opened the session already; a refusal here is said plainly on the
 * launch panel, as the page has nothing else to offer.
 */
async function resolve(open: Opening): Promise<string> {
  switch (open.kind) {
    case "nothing":
      return launch.ask(text("launch.noGame"), []);
    case "resume": {
      const refused = await probe(open.id);
      if (!refused) return open.id;
      return launch.ask(said(refused), []);
    }
    case "new":
      return start(open.selector);
  }
}

/** Creates a session with the wishes the page names, or says why it cannot be had. */
async function start(selector: Selector): Promise<string> {
  const language = params.get("lang") ?? navigator.language;
  launch.wait(text("launch.starting"));
  // Sound the page names wins; otherwise the player's last choice here holds.
  const sound = selector.wish?.sound ?? remembered(SOUND);
  const wished: Selector = sound === undefined ? selector : { ...selector, wish: { ...selector.wish, sound } };
  const created = await create(client, wished, language, pending);
  if ("id" in created) return created.id;
  return launch.ask(said(created.notice), []);
}

/** Whether a session can be had, and if not, why; reaching it restores it. */
async function probe(id: string): Promise<Notice | null> {
  try {
    await client.getApiEngineSessionsIdTopology(id);
    return null;
  } catch (thrown) {
    const refusal = await refusalOf(thrown);
    return refusal ? explain(refusal) : notice("errors.serverUnreachable");
  }
}

/** Browser storage, which a private window or a blocked site may refuse. */
function browserMemory(storage: () => Storage): Memory {
  try {
    const held = storage();
    void held.length;
    return {
      get: (key) => {
        try {
          return held.getItem(key);
        } catch {
          return null;
        }
      },
      set: (key, value) => {
        try {
          held.setItem(key, value);
        } catch {
          // Kept nowhere: the page still plays, and forgets.
        }
      },
      remove: (key) => {
        try {
          held.removeItem(key);
        } catch {
          // Nothing kept, nothing to remove.
        }
      },
      keys: () => {
        try {
          return Array.from({ length: held.length }, (_, i) => held.key(i) ?? "");
        } catch {
          return [];
        }
      },
    };
  } catch {
    return transientMemory();
  }
}
