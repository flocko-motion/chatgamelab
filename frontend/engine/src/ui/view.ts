/**
 * Paints the state and decides nothing: the game on the left, and on the right
 * the instrumentation, as what the engine does and costs is part of the subject.
 */
import {
  acceptsTypedInput,
  audioState,
  hasStandingImage,
  isPicture,
  holdsToTalk,
  narration,
  overText,
  preparing,
  statusLabel,
  voiceMode,
  type AudioState,
  type PlaybackEngineState,
  type Utterance,
} from "../state.js";
import { blockLabel, said, text, thinkingText, type TextKey } from "../texts.js";
import { screenDocument } from "./embed.js";
import { Flowchart } from "./flowchart.js";
import { applyTheme } from "./theme/apply.js";
import { mergeTheme, statusEmoji } from "./theme/resolve.js";
import type { BackgroundAnimation, GameTheme, TextEffect, TextEffectScope } from "./theme/types.js";

export interface ViewElements {
  root: HTMLElement;
  title: HTMLElement;
  props: HTMLElement;
  graph: HTMLElement;
  background: HTMLElement;
  scroll: HTMLElement;
  feed: HTMLElement;
  thinking: HTMLElement;
  thinkingText: HTMLElement;
  /** The steps still running while the game prepares, a line each. */
  preparing: HTMLElement;
  /** The one control a live conversation has: pause it, or pick it up again. */
  talk: HTMLButtonElement;
  /** What it holds, so the state has a word as well as a shape. */
  audio: HTMLElement;
  audioLabel: HTMLElement;
  typed: HTMLInputElement;
  /** Push-to-talk: held while the player speaks. */
  hold: HTMLButtonElement;
  /** Beside the microphone in a game played in turns: whether the replies are spoken. */
  sound: HTMLButtonElement;
  /** Push-to-talk in a live conversation: the switch beside the pause control, and its words. */
  ptt: HTMLButtonElement;
  pttLabel: HTMLElement;
  /** In a live conversation: opens a text field to type instead of speaking. */
  keys: HTMLButtonElement;
  /** In a live conversation: whether the player's own words are shown. */
  mine: HTMLButtonElement;
  mineLabel: HTMLElement;
  /** The big button the player holds, or taps, to be heard in a live conversation. */
  holdLive: HTMLButtonElement;
  /** The whole input bar, which only exists once the game can take input. */
  compose: HTMLElement;
  /** The typed half of it, for genres that have somewhere to put words. */
  inputs: HTMLElement;
  /** Stands in the bar's place while there is nothing anybody can do with it. */
  notice: HTMLElement;
  noticeText: HTMLElement;
  /** Holds the one picture a session has, above the conversation. */
  standing: HTMLElement;
  /** The area the portrait, the conversation and the controls share. */
  sceneArea: HTMLElement;
  /** The pinned controls, whose height the conversation makes room for. */
  dock: HTMLElement;
  send: HTMLButtonElement;
  lightbox: HTMLElement;
}

/** Paints one element's text with an effect, as the text grows. */
export interface TextRenderer {
  update(text: string): void;
  dispose(): void;
}

/** What draws a theme's moving parts, handed in so the view holds no animation code. */
export interface ThemeRenderers {
  text(effect: TextEffect, element: HTMLElement): TextRenderer;
  /** Starts an animation in the layer and returns what stops it. */
  background(layer: HTMLElement, animation: BackgroundAnimation): () => void;
}

export interface ViewHandlers {
  onNodeClick(name: string): void;
  onBackgroundClick(): void;
  onEdgeClick(from: string, to: string, kind: string): void;
  /** A picture was enlarged, or put away again. */
  onEnlarged(open: boolean): void;
}

type Scope = keyof TextEffectScope;

/** What can fill the screen: a picture, or the scene with the avatar in it. */
type Enlarged = "picture" | "scene";

/** What the audio control says the conversation is doing. */
const AUDIO_LABEL: Record<AudioState, TextKey> = {
  live: "talk.live",
  pausing: "talk.pausing",
  paused: "talk.paused",
  resuming: "talk.resuming",
};

/** What pressing it would do, which is what a tooltip and a screen reader want. */
const AUDIO_ACTION: Record<AudioState, TextKey> = {
  live: "talk.pauseAction",
  pausing: "talk.pausingAction",
  paused: "talk.resumeAction",
  resuming: "talk.resumingAction",
};

/** Why the game cannot be played; `waiting` is whether a spinner may promise more. */
interface Unavailable {
  readonly text: string;
  readonly waiting: boolean;
}

const waiting = (text: string): Unavailable => ({ text, waiting: true });
const stopped = (text: string): Unavailable => ({ text, waiting: false });

/** A piece of text on screen, and whatever is painting it. */
interface Painted {
  readonly element: HTMLElement;
  readonly scope: Scope;
  text: string;
  renderer: TextRenderer;
}

export class View {
  #renderedUtterances = 0;
  #renderedNotices = 0;
  #shownImage: string | null = null;
  #shownProps: Record<string, string> | null = null;
  /** The labels the shown fields are named by. */
  #shownLabels: Record<string, string> | null = null;
  #cards = new Map<number, HTMLElement>();
  #narratives = new Map<number, Painted>();
  #painted: Painted[] = [];
  #fields: Painted[] = [];
  /** The utterances whose card shows their picture. */
  #illustrated = new Set<number>();
  /** Set once the player has sent a line, until it or a reply comes back. */
  #sent = false;
  /** The bubble standing for a spoken line until what was heard comes back. */
  #pendingLine: HTMLElement | null = null;
  /** The line saying why the game is over, kept last in the feed. */
  #overLine: HTMLElement | null = null;
  #theme: GameTheme = mergeTheme(undefined);
  #preset = "default";
  #stopBackground: () => void = () => {};
  #last: PlaybackEngineState | null = null;
  /** The player's choice to be heard only while holding a button, in a live conversation. */
  #pushToTalk = false;
  /** Whether the text field is open in a live conversation, the microphone shut meanwhile. */
  #keyboard = false;
  /** A live conversation without a microphone: the player can only type. */
  #noMicrophone = false;
  /** Whether the player's words show in a live conversation; the page remembers it. */
  #showMine = true;
  /** The player's lines in a live conversation, which fill in as they are heard. */
  #liveLines = new Map<number, HTMLElement>();
  #flowchart: Flowchart;
  #enlarged: Enlarged | null = null;
  /** The document that takes the whole screen. */
  readonly #screen = screenDocument();
  /** Whether it has the whole screen at the view's wish. */
  #filled = false;

  constructor(
    private readonly elements: ViewElements,
    private readonly renderers: ThemeRenderers,
    private readonly handlers: ViewHandlers,
  ) {
    this.#flowchart = new Flowchart(
      elements.graph,
      handlers.onNodeClick,
      handlers.onBackgroundClick,
      handlers.onEdgeClick,
    );
    // The enlarged picture closes on a click anywhere, or on Escape; leaving
    // the screen-filling view the browser's own way closes it too.
    elements.lightbox.addEventListener("click", () => this.shrink());
    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape") this.shrink();
    });
    const onScreenChange = () => {
      if (!this.#screen.fullscreenElement) this.shrink();
    };
    this.#screen.addEventListener("fullscreenchange", onScreenChange);
    // The platform's document outlives this page.
    window.addEventListener("pagehide", () => this.#screen.removeEventListener("fullscreenchange", onScreenChange));
    // With the avatar up, a press anywhere but on the controls enlarges the
    // whole scene, and the next one puts it back.
    elements.sceneArea.addEventListener("click", (event) => {
      if (elements.dock.contains(event.target as Node)) return;
      if (this.#enlarged === "scene") this.shrink();
      else if (this.#avatared) this.#enlargeScene();
    });
    this.#watchDock();
    this.setTheme(this.#theme, this.#preset);
  }

  /** Restyles the game half, restarting text effects and the background animation. */
  setTheme(theme: GameTheme, preset = "default"): void {
    this.#theme = theme;
    this.#preset = preset;
    applyTheme(this.elements.root, theme, preset);

    this.#stopBackground();
    this.elements.background.replaceChildren();
    this.#stopBackground = this.renderers.background(
      this.elements.background,
      theme.background.animation ?? "none",
    );

    for (const painted of this.#painted) {
      painted.renderer.dispose();
      painted.renderer = this.#renderer(painted.scope, painted.element);
      painted.renderer.update(painted.text);
    }

    this.#shownProps = null;
    if (this.#last) this.render(this.#last);
  }

  render(state: PlaybackEngineState): void {
    this.#last = state;

    // A blocking reason replaces the controls inside the bar, which stays put for the layout.
    const blocked = this.#unavailable(state);
    show(this.elements.notice, blocked !== null);
    if (blocked !== null) {
      this.elements.noticeText.textContent = blocked.text;
      this.elements.notice.classList.toggle("waiting", blocked.waiting);
    }

    const audio = audioState(state);
    // The bar holds the controls or the reason there are none.
    this.#renderAudio(blocked === null ? audio : null);

    // Typing needs a node that takes words, and a paused conversation has no session to take them.
    // In a live conversation the text field opens on request, or for good
    // without a microphone, so it does not distract whoever speaks.
    const typing =
      blocked === null &&
      acceptsTypedInput(state) &&
      (audio === null || (audio === "live" && this.typingLive));
    show(this.elements.inputs, typing);
    // With nothing to type into, the button centres in the bar.
    this.elements.compose.classList.toggle("no-typing", !typing);
    this.elements.typed.disabled = !typing;
    this.elements.send.disabled = !typing;
    // Held to talk beside the text box, while voice input is on.
    const talking = blocked === null && holdsToTalk(state);
    show(this.elements.hold, talking);
    this.elements.hold.disabled = !talking;
    this.#renderSound(blocked === null ? narration(state) : null);

    // Push-to-talk in a live conversation: the big button while it is open.
    const liveHold = blocked === null && audio === "live" && this.#pushToTalk;
    show(this.elements.holdLive, liveHold);
    this.elements.holdLive.disabled = !liveHold;
    this.elements.compose.classList.toggle("push-to-talk", this.#pushToTalk && audio !== null);
    // Typing in a live conversation: the field takes the bar, the pause control stays.
    this.elements.compose.classList.toggle("keyboard-open", audio !== null && typing);
    this.elements.compose.classList.toggle("no-microphone", audio !== null && this.#noMicrophone);
    this.elements.root.classList.toggle("hide-mine", !this.#showMine);

    // The author's title, with the genre standing in until there is one.
    this.elements.title.textContent = state.topology?.title || state.topology?.name || "…";

    this.#renderGraph(state);
    this.#renderProps(state);
    this.#renderFeed(state);
    this.#renderScenes(state);
    this.#renderImage(state);
    this.#renderThinking(state, blocked);
    this.#renderPreparing(state);
  }

  /**
   * While the game prepares, each step still running as a line with moving
   * dots, under the name Insights gives it, so a player sees it is not stuck.
   */
  #renderPreparing(state: PlaybackEngineState): void {
    const running = state.connection === "open" ? preparing(state) : [];
    const list = this.elements.preparing;
    list.hidden = running.length === 0;
    const shown = [...list.children].map((line) => (line as HTMLElement).dataset.node);
    if (shown.join("\n") === running.join("\n")) return;
    list.replaceChildren(
      ...running.map((name) => {
        const line = document.createElement("li");
        line.dataset.node = name;
        const dots = element("span", "dots");
        dots.append(document.createElement("i"), document.createElement("i"), document.createElement("i"));
        const label = document.createElement("span");
        label.textContent = blockLabel(name);
        line.append(dots, label);
        return line;
      }),
    );
  }

  /** Whether the player is heard only while holding a button; the page remembers it. */
  setPushToTalk(on: boolean): void {
    this.#pushToTalk = on;
    if (this.#last) this.render(this.#last);
  }

  /** Opens or closes the text field in a live conversation. */
  setKeyboard(on: boolean): void {
    this.#keyboard = on;
    if (this.#last) this.render(this.#last);
    if (on && !this.elements.typed.disabled) this.elements.typed.focus();
  }

  /** A live conversation opened without a microphone: the text field stays open. */
  setNoMicrophone(on: boolean): void {
    this.#noMicrophone = on;
    if (this.#last) this.render(this.#last);
  }

  /** Whether the player's spoken words show in a live conversation. */
  setShowMine(on: boolean): void {
    this.#showMine = on;
    if (this.#last) this.render(this.#last);
  }

  /** Whether a live conversation has its text field open. */
  get typingLive(): boolean {
    return this.#keyboard || this.#noMicrophone;
  }

  /** Whether the big button may be pressed now. */
  get holdsLive(): boolean {
    return !this.elements.holdLive.disabled;
  }

  /** A speaker, crossed out while the replies come as text only. */
  #renderSound(on: boolean | null): void {
    const sound = this.elements.sound;
    show(sound, on !== null);
    sound.disabled = on === null;
    if (on === null) return;
    sound.dataset.state = on ? "on" : "off";
    sound.setAttribute("aria-pressed", String(on));
    sound.title = text(on ? "talk.soundOn" : "talk.soundOff");
    sound.setAttribute("aria-label", sound.title);
  }

  /** The icon shows the state, since a player's first question is whether they are heard. */
  #renderAudio(audio: AudioState | null): void {
    show(this.elements.audio, audio !== null);
    if (!audio) return;

    const ptt = this.elements.ptt;
    ptt.setAttribute("aria-pressed", String(this.#pushToTalk));
    this.elements.pttLabel.textContent = text("talk.pushToTalk");
    ptt.title = text(this.#pushToTalk ? "talk.pushToTalkOn" : "talk.pushToTalkOff");

    const keys = this.elements.keys;
    // Without a microphone the field is open for good, and the switch for it is no use.
    show(keys, !this.#noMicrophone);
    keys.setAttribute("aria-pressed", String(this.#keyboard));
    keys.title = text(this.#keyboard ? "talk.keyboardClose" : "talk.keyboard");
    keys.setAttribute("aria-label", keys.title);

    const mine = this.elements.mine;
    mine.setAttribute("aria-pressed", String(this.#showMine));
    this.elements.mineLabel.textContent = text("talk.showMine");
    mine.title = text(this.#showMine ? "talk.showMineOn" : "talk.showMineOff");

    this.elements.audio.dataset.state = audio;
    this.elements.audioLabel.textContent = text(AUDIO_LABEL[audio]);
    // A second press during a transition would race the answer to the first.
    this.elements.talk.disabled = audio === "pausing" || audio === "resuming";
    this.elements.talk.setAttribute("aria-label", text(AUDIO_ACTION[audio]));
    this.elements.talk.title = text(AUDIO_ACTION[audio]);
  }

  /** Forgets the drawn conversation for a rebuild, matching the core's cleared side. */
  reset(): void {
    this.elements.feed.replaceChildren();
    this.#cards.clear();
    this.#narratives.clear();
    this.#renderedUtterances = 0;
    this.#renderedNotices = 0;
    this.#liveLines.clear();
    this.#shownImage = null;
    this.#illustrated.clear();
    this.#pendingLine = null;
    this.#overLine = null;
  }

  /** Shows that a reply is coming, from the moment the player hands over. */
  awaitReply(): void {
    this.#sent = true;
    this.elements.thinking.hidden = false;
    this.#scrollToEnd();
  }

  /** A line of the player's, typed or as heard, as a bubble on the right. */
  #playerLine(text: string, pending = false): HTMLElement {
    const action = element("div", pending ? "player-action pending" : "player-action");
    const bubble = part(element("div", "bubble"), "player-message");
    const words = element("span", "bubble-text");
    bubble.append(words);
    action.append(bubble);
    if (pending) words.textContent = text;
    else this.#paint(words, "playerMessages", text);
    return action;
  }

  /**
   * A line of the player's in a live conversation, as it was understood:
   * quieter than the character's, filling in while they speak.
   */
  #liveLine(utterance: Utterance): HTMLElement {
    const action = element("div", "player-action live");
    const bubble = part(element("div", "bubble"), "player-message");
    const words = element("span", "bubble-text");
    bubble.append(words);
    action.append(bubble);
    this.#liveLines.set(utterance.id, words);
    this.#fillLive(words, utterance);
    return action;
  }

  #fillLive(words: HTMLElement, utterance: Utterance): void {
    const said = utterance.text.trim() || "…";
    if (words.textContent === said) return;
    words.textContent = said;
    words.parentElement?.parentElement?.classList.toggle("streaming", !utterance.complete);
    this.#scrollToEnd();
  }

  /** Stands a bubble for a spoken line while what was heard is on its way, last in the feed. */
  #renderPendingLine(state: PlaybackEngineState): void {
    if (!state.hearing) {
      this.#pendingLine?.remove();
      this.#pendingLine = null;
      return;
    }
    this.#pendingLine ??= this.#playerLine(text("talk.hearing"), true);
    this.#append(this.#pendingLine);
  }

  #renderer(scope: Scope, target: HTMLElement): TextRenderer {
    const enabled = this.#theme.gameMessage.textEffectScope[scope];
    return this.renderers.text(enabled ? this.#theme.gameMessage.textEffect : "none", target);
  }

  /** Paints text into an element and keeps it, so a new theme can repaint it. */
  #paint(target: HTMLElement, scope: Scope, text: string): Painted {
    const painted: Painted = { element: target, scope, text, renderer: this.#renderer(scope, target) };
    painted.renderer.update(text);
    this.#painted.push(painted);
    return painted;
  }

  #renderGraph(state: PlaybackEngineState): void {
    if (!state.topology) return;
    this.#flowchart.draw(state.topology);
    this.#flowchart.update(state.phases);
  }

  #renderProps(state: PlaybackEngineState): void {
    // Rebuilt only on change: every audio chunk renders, and a rebuild restarts the pulse.
    if (state.props === this.#shownProps && state.statusLabels === this.#shownLabels) return;
    this.#shownLabels = state.statusLabels;
    const previous = this.#shownProps ?? {};
    const first = this.#shownProps === null;
    this.#shownProps = state.props;

    for (const field of this.#fields) {
      field.renderer.dispose();
      this.#painted.splice(this.#painted.indexOf(field), 1);
    }
    this.#fields = [];

    const entries = Object.entries(state.props);
    // Hidden until a genre tracks something.
    this.elements.props.hidden = entries.length === 0;
    this.elements.props.replaceChildren(
      ...entries.map(([key, value]) => {
        const field = part(element("div", "field"), "status-field");
        if (!first && previous[key] !== undefined && previous[key] !== value) {
          field.classList.add("changed");
        }
        const name = element("span", "field-name");
        const emoji = statusEmoji(this.#theme, key);
        if (emoji) name.append(element("span", "field-emoji", emoji));
        const label = element("span", "");
        const amount = element("span", "field-value");
        name.append(label);
        field.append(name, amount);
        // Named in the player's language; the emoji goes by the game's own name.
        this.#fields.push(this.#paint(label, "statusFields", `${statusLabel(state, key)}:`));
        this.#fields.push(this.#paint(amount, "statusFields", value));
        return field;
      }),
    );
  }

  #renderImage(state: PlaybackEngineState): void {
    if (!state.image || state.image === this.#shownImage) return;
    this.#shownImage = state.image;

    // A standing picture is the character, held above the conversation to stay in view.
    if (hasStandingImage(state)) {
      this.#standing(state.image);
      return;
    }

    if (!isPicture(state.image)) {
      // A placeholder adapter returns text where a real one returns bytes.
      this.#append(part(element("div", "system-message", state.image), "system-message"));
    }
  }

  /** Puts each scene's picture on its card, however long after the text it comes. */
  #renderScenes(state: PlaybackEngineState): void {
    if (hasStandingImage(state)) return;
    for (const { id, picture } of state.utterances) {
      if (picture === undefined || this.#illustrated.has(id)) continue;
      const card = this.#cards.get(id);
      if (!card) continue;
      this.#illustrate(card, picture);
      this.#illustrated.add(id);
    }
  }

  /** Puts the session's one picture in the frame that holds it. */
  #standing(src: string): void {
    const frame = this.elements.standing;
    if (!frame) return;

    // The picture itself opens it large, as a scene picture does: a click,
    // or Enter or Space once it has the focus. It stays a bare <img> so the
    // themes' frames and the embed's crop apply to it as they are.
    const picture = element("img", "") as HTMLImageElement;
    picture.src = src;
    picture.alt = "";
    picture.tabIndex = 0;
    picture.setAttribute("role", "button");
    picture.setAttribute("aria-label", text("picture.enlarge"));
    // With the avatar up, the press is the scene's (see the constructor).
    picture.addEventListener("click", () => {
      if (!this.#avatared && this.#enlarged === null) this.#enlarge(src);
    });
    picture.addEventListener("keydown", (event) => {
      if (event.key !== "Enter" && event.key !== " ") return;
      // In the enlarged scene, Space is for talking.
      if (event.key === " " && this.#enlarged === "scene") return;
      event.preventDefault();
      picture.click();
    });
    frame.replaceChildren(picture);
    frame.hidden = false;
    this.elements.sceneArea.style.setProperty("--standing-height", "30vh");
  }

  /** Keeps the conversation clear of the bar, measured as its height varies with what it offers. */
  #watchDock(): void {
    const set = (): void => {
      const height = this.elements.dock.offsetHeight;
      this.elements.sceneArea.style.setProperty("--dock-height", `${height}px`);
    };
    set();
    new ResizeObserver(set).observe(this.elements.dock);
  }

  #renderFeed(state: PlaybackEngineState): void {
    // A line that came back replaces its pending bubble, so the bubble goes first.
    if (!state.hearing) this.#renderPendingLine(state);
    const before = this.#renderedUtterances;
    const live = voiceMode(state) === "full-duplex";
    // Append-only: the feed is a timeline.
    for (let i = this.#renderedUtterances; i < state.utterances.length; i++) {
      const utterance = state.utterances[i];
      if (!utterance) continue;
      if (utterance.speaker === "player") {
        if (live) {
          this.#append(this.#liveLine(utterance));
          continue;
        }
        this.#append(this.#playerLine(utterance.text));
        continue;
      }
      if (this.elements.feed.childElementCount > 0) this.#append(divider());
      const card = sceneCard();
      // Two characters: each card says whose line it is.
      if ((state.topology?.seats?.length ?? 0) > 1) {
        const seat = utterance.seat ?? "a";
        card.classList.add(`seat-${seat}`);
        const name = element("div", "speaker-name");
        name.dataset.seat = seat;
        card.prepend(name);
      }
      this.#cards.set(utterance.id, card);
      const narrative = card.querySelector<HTMLElement>(".narrative");
      if (narrative) this.#narratives.set(utterance.id, this.#paint(narrative, "gameMessages", ""));
      this.#append(card);
    }
    this.#renderedUtterances = state.utterances.length;
    if (state.hearing) this.#renderPendingLine(state);
    // What was sent has come back, as the player's line or a reply, or failed.
    if (state.utterances.length > before || state.fault) this.#sent = false;

    // The characters' names, which may be cast after their first lines arrive.
    for (const name of this.elements.feed.querySelectorAll<HTMLElement>(".speaker-name")) {
      const seat = name.dataset.seat === "b" ? "b" : "a";
      const said = state.cast?.[seat] ?? seat.toUpperCase();
      if (name.textContent !== said) name.textContent = said;
    }

    // Only the newest few can still change: two with one character, four
    // with two, whose lines interleave. A turn-based genre never closes its
    // last line, so streaming also needs a working block.
    const working = Object.values(state.phases).includes("working");
    for (const utterance of state.utterances.slice(-4)) {
      const words = this.#liveLines.get(utterance.id);
      if (words) {
        this.#fillLive(words, utterance);
        continue;
      }
      const card = this.#cards.get(utterance.id);
      const narrative = this.#narratives.get(utterance.id);
      if (!card || !narrative) continue;
      card.querySelector(".game-scene")?.classList.toggle("streaming", working && !utterance.complete);
      if (narrative.text !== utterance.text) {
        narrative.text = utterance.text;
        narrative.renderer.update(utterance.text);
        this.#scrollToEnd();
      }
    }

    // Correcting blocks are wired to the character, so their findings never reach this feed.

    for (const told of state.notices.slice(this.#renderedNotices)) {
      this.#append(part(element("div", "system-message", said(told)), "system-message"));
    }
    this.#renderedNotices = state.notices.length;

    // Why the game is over, always the last line, after anything still arriving.
    if (state.over) {
      this.#overLine ??= part(element("div", "system-message over", text(overText(state.over))), "system-message");
      if (this.elements.feed.lastElementChild !== this.#overLine) this.#append(this.#overLine);
    }
  }

  /** A coming reply, or a fault that leaves the controls working, shown just above the bar. */
  #renderThinking(state: PlaybackEngineState, blocked: Unavailable | null): void {
    const fault = blocked === null ? (state.problem ?? state.fault) : null;
    // A reply is coming while the player's line is the last word, or on its way.
    // Not after the player's line in a live conversation: the character may let it pass.
    const last = state.utterances.at(-1);
    const live = voiceMode(state) === "full-duplex";
    const awaiting = this.#sent || state.hearing || (last?.speaker === "player" && !live);
    this.elements.thinking.hidden = blocked !== null || !(fault || awaiting);
    this.elements.thinking.classList.toggle("fault", fault !== null);
    this.elements.thinkingText.textContent = fault
      ? said(fault)
      : (this.#theme.thinking.text ?? thinkingText(this.#preset));
  }

  /** What makes the controls useless; a pause is absent, as the microphone resumes it. */
  #unavailable(state: PlaybackEngineState): Unavailable | null {
    const audio = audioState(state);
    // A fault yields to a control still there to press, so a failed resume keeps its retry.
    if (state.problem && audio === null) return stopped(said(state.problem));

    // Socket trouble is said in the bar, where a player waiting for their turn looks.
    switch (state.connection) {
      case "idle":
      case "connecting":
        return waiting(text("status.connecting"));
      case "reconnecting":
        return waiting(text("status.reconnecting"));
      case "failed":
        return stopped(text("errors.connectionLost"));
      case "closed":
        return stopped(text("status.ended"));
    }
    // Over: no controls at all; the feed's last line says why.
    if (state.over) return stopped(text("status.over"));
    if (!state.started) return waiting(text("status.settingScene"));
    // A live genre waits for the player's audio connection; once its control exists, that speaks.
    if (voiceMode(state) === "full-duplex" && audio === null) return waiting(text("status.wakingCharacter"));
    return null;
  }

  #illustrate(card: HTMLElement, src: string): void {
    const frame = part(element("button", "scene-image") as HTMLButtonElement, "picture");
    frame.type = "button";
    frame.setAttribute("aria-label", text("picture.enlarge"));
    const image = document.createElement("img");
    image.src = src;
    image.alt = text("picture.scene");
    frame.append(image);
    frame.addEventListener("click", () => this.#enlarge(src));

    const scene = card.querySelector(".game-scene");
    scene?.classList.add("with-image");
    scene?.querySelector(".narrative")?.before(frame);
  }

  /**
   * Shows a picture as large as the screen allows: the whole screen where
   * the browser lets the game have it, else the game's whole frame.
   */
  #enlarge(src: string): void {
    const lightbox = this.elements.lightbox;
    const image = lightbox.querySelector("img");
    if (image) image.src = src;
    this.#showEnlarged("picture");
    this.#fillScreen();
  }

  /**
   * Shows the scene as large as the screen allows, with the avatar, the
   * subtitles and the controls.
   */
  #enlargeScene(): void {
    this.#showEnlarged("scene");
    this.#fillScreen();
  }

  /**
   * Asks for the whole screen, for the whole page: so nothing moves in it and
   * whatever opens over the game is still seen. A page embedding the game may
   * not allow it, and a phone may not offer it: the frame-filling view stays
   * either way.
   */
  #fillScreen(): void {
    if (!this.#screen.fullscreenEnabled || this.#screen.fullscreenElement) return;
    this.#screen.documentElement.requestFullscreen().then(
      () => {
        this.#filled = true;
        // Put away again before the browser had answered.
        if (this.#enlarged === null) this.#leaveScreen();
      },
      () => {},
    );
  }

  /** Puts away what is enlarged, and the whole screen it asked for. */
  shrink(): void {
    this.#showEnlarged(null);
    this.#leaveScreen();
  }

  #leaveScreen(): void {
    if (this.#filled && this.#screen.fullscreenElement) this.#screen.exitFullscreen().catch(() => {});
    this.#filled = false;
  }

  get #avatared(): boolean {
    return this.elements.root.classList.contains("avatared");
  }

  /** Shows what is enlarged, or nothing, telling the page once per change. */
  #showEnlarged(what: Enlarged | null): void {
    if (this.#enlarged === what) return;
    this.#enlarged = what;
    this.elements.lightbox.hidden = what !== "picture";
    document.body.classList.toggle("scene-enlarged", what === "scene");
    this.handlers.onEnlarged(what !== null);
  }

  #append(child: HTMLElement): void {
    this.elements.feed.append(child);
    this.#scrollToEnd();
  }

  #scrollToEnd(): void {
    this.elements.scroll.scrollTop = this.elements.scroll.scrollHeight;
  }
}

/** A scene card. Its four corners are always there; the theme decides which show. */
function sceneCard(): HTMLElement {
  const card = part(element("article", "scene-card"), "message");
  const scene = element("div", "game-scene");
  for (const corner of ["tl", "tr", "bl", "br"]) {
    scene.append(element("span", `corner ${corner}`));
  }
  scene.append(element("div", "narrative"));
  card.append(scene);
  return card;
}

function divider(): HTMLElement {
  const line = part(element("div", "divider"), "divider");
  line.setAttribute("aria-hidden", "true");
  line.append(element("span", "divider-symbol"));
  return line;
}

function element(tag: string, className: string, text?: string): HTMLElement {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

/** Inline style, because a stylesheet display rule overrides `hidden`. */
function show(element: HTMLElement, visible: boolean): void {
  element.style.display = visible ? "" : "none";
}

/**
 * Names node as a part of the styling contract (docs/embedding.md): a
 * host's CSS selects it as [data-part="…"], so its classes stay free to
 * change.
 */
function part<T extends HTMLElement>(node: T, name: string): T {
  node.dataset["part"] = name;
  return node;
}
