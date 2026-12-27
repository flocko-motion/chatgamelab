/**
 * The headless playback-engine: holds all session state with no DOM or audio device, so
 * a full game plays from node.
 */
import {
  detailOf,
  refusalOf,
  type JournalEntry,
  type SessionRef,
  type Settled,
  type TextLength,
  type TextStyle,
  type UsageReport,
} from "./client.js";

/** The reason on an invitation that waits for the player's press. */
const INVITE_PRESS = "press";

/** How many journal entries the page keeps, as many as the engine does. */
const JOURNAL_KEPT = 2000;
import {
  AUDIO_DISCARD_BYTES,
  ERROR_CODES,
  isSessionEvent,
  TEXT_DISCARD,
  TEXT_OPEN,
  TEXT_REPLACE,
  type BlockState,
  type ErrorReport,
  type Phase,
  type Picture,
  type Props,
  type Refusal,
  type SessionEvent,
} from "./protocol.js";
import type { Conversation, ToggleName } from "./state.js";
import {
  emptyState,
  explain,
  isPicture,
  overReason,
  voiceMode,
  type PlaybackEngineState,
} from "./state.js";
import { notice, tierKey, type Notice, type NoticeValue, type TextKey } from "./texts.js";
import type { Transport, TransportMessage } from "./transport.js";
import type { Speaker } from "./speaker.js";
import type { Voice } from "./voice.js";

/** The end of a sentence whose words came before it. */
const SENTENCE_REST = /^\s*[.,;:!?…。，、！？؟،؛।።)\]»”"']+(?=\s|$)/u;

/** A change of text length or style: "" ends the player's choice, a missing one leaves it. */
export interface TextChoice {
  readonly length?: TextLength | "";
  readonly style?: TextStyle | "";
}

export type Listener = (state: PlaybackEngineState) => void;

/** How many runs the Insights feed keeps; older ones fall off its top. */
const MAX_RUNS = 200;

/** The streams the feed is made of, whose order is the story's. */
const CONVERSATION: ReadonlySet<string> = new Set(["text", "text-b", "said", "image"]);

export class PlaybackEngine {
  /** The last change of the text length or style asked for. */
  #lastText: Promise<boolean> = Promise.resolve(true);
  readonly state: PlaybackEngineState = emptyState();

  #listeners = new Set<Listener>();
  #nextUtterance = 1;
  /** The last run's id. */
  #runs = 0;
  #open: Utterance | null = null;
  /** The second character's utterance still open, where a genre has two. */
  #openPartner: Utterance | null = null;
  /** The name of the utterance to come, once its opening was heard. */
  #nextName: string | null = null;
  /** Pictures that came before the utterance they name. */
  #early = new Map<string, string>();
  /** A picture that names no utterance, as in an old session, waiting for the next. */
  #unnamed: string | null = null;
  /** The conversation's live events, kept back while a rebuild reads the history they follow; null otherwise. */
  #meanwhile: SessionEvent[] | null = null;
  /** The player's last line, typed or as heard, given back if the engine drops its turn. */
  #said: string | null = null;
  /** Typed lines sent and not yet back on `said`, oldest first. */
  #typed: string[] = [];
  /** The player's line still filling in on `said`, until an empty delta closes it. */
  #saying: Utterance | null = null;
  /** Spoken clips sent whose words have not come back on `said`, nor failed. */
  #clips = 0;
  /** Whether the player holds a button to speak in a live conversation, which the engine is told. */
  #pushToTalk = false;
  /** The session while the page around the game holds it (setHeld); null otherwise. */
  #held: SessionRef | null = null;
  /** Whether the conversation is away only for the hold, so the hold's end picks it up. */
  #awayForHold = false;
  /** Whether the invitation that follows the hold's pause is still to come. */
  #invitationDue = false;

  /**
   * The voice and the speaker are optional, so a headless run can watch a
   * conversation it can neither join nor hear.
   */
  constructor(
    private readonly transport: Transport,
    private readonly voice?: Voice,
    private readonly speaker?: Speaker,
  ) {}

  /** `immediate` is opt-out so a waiter is not called before its unsubscribe handle exists. */
  subscribe(listener: Listener, immediate = true): () => void {
    this.#listeners.add(listener);
    if (immediate) listener(this.state);
    return () => this.#listeners.delete(listener);
  }

  connect(): void {
    this.#set("connecting");
    this.transport.open({
      onOpen: () => {
        // Each socket hears it afresh, so a reconnect or a reload keeps the director informed.
        this.transport.send(JSON.stringify({ pushToTalk: this.#pushToTalk }));
        this.#set("open");
      },
      onClose: () => this.#set("closed"),
      // The transport retries on its own, so a drop is a state to sit through.
      onError: () => this.#set("reconnecting"),
      onMessage: (data) => this.#receive(data),
    });
  }

  /** Clears the conversation before replaying the engine's history, so nothing is said twice. */
  async rebuild(session: SessionRef): Promise<void> {
    this.state.utterances = [];
    this.state.notes = [];
    this.state.notices = [];
    this.#open = null;
    this.#openPartner = null;
    this.#nextUtterance = 1;
    this.#nextName = null;
    this.#early.clear();
    this.#unnamed = null;
    // What was heard of a clip still pending comes back with the history.
    this.#typed = [];
    this.#saying = null;
    this.#clips = 0;
    this.state.hearing = false;
    this.#notify();
    const meanwhile: SessionEvent[] = [];
    this.#meanwhile = meanwhile;
    try {
      await this.restore(session);
    } finally {
      // A rebuild begun since keeps back its own.
      if (this.#meanwhile === meanwhile) {
        this.#meanwhile = null;
        this.#catchUp(meanwhile);
      }
    }
  }

  /** Applies what came during a rebuild, leaving out what the history held already. */
  #catchUp(events: readonly SessionEvent[]): void {
    const { utterances } = this.state;
    const latest = (speaker: Utterance["speaker"]): Utterance | undefined => utterances.filter((u) => u.speaker === speaker).at(-1);
    const line = latest("player")?.text;
    // Text without an opening is the end of a reply the page came in the
    // middle of: one still under way has its name from the history.
    let told = this.#nextName === null && latest("npc")?.name !== undefined;
    for (const event of events) {
      if (event.Stream === "said" && event.Value === line) continue;
      if (event.Stream === "text") {
        if (event.Value.startsWith(TEXT_OPEN)) {
          const name = event.Value.slice(TEXT_OPEN.length);
          told = utterances.some((u) => u.name === name);
        }
        if (told) continue;
      }
      this.#apply(event);
    }
  }

  close(): void {
    this.voice?.close();
    this.speaker?.discard();
    this.transport.close();
    this.#set("closed");
  }

  /** Lets the conversation go now; `pausing` stands until the engine confirms the pause. */
  async pause(session: SessionRef): Promise<void> {
    if (this.state.pausing || this.state.paused) return;
    this.state.pausing = true;
    // Stops sending at once, while the control holds its transition until the engine confirms.
    this.voice?.setSending(false);
    this.#notify();

    try {
      await session.client.postApiEngineSessionsIdPause(session.id);
    } catch (thrown) {
      // Nothing was let go, so the conversation is live again.
      this.state.pausing = false;
      this.voice?.setSending(true);
      this.state.problem = notice("errors.pauseFailed", await detailOf(thrown));
      this.#notify();
    }
  }

  /** Picks a paused conversation back up by sending a fresh offer. */
  resume(): void {
    if (!this.state.paused || this.state.resuming) return;
    this.state.resuming = true;
    void this.#openVoice();
  }

  /**
   * Holds the game while something of the page around it lies over it, and lets
   * it go again. A live conversation is let go meanwhile and picked up after;
   * one the player paused stays paused. A game played in turns needs nothing.
   */
  async setHeld(session: SessionRef, held: boolean): Promise<void> {
    if ((this.#held !== null) === held) return;
    this.#held = held ? session : null;
    if (held) await this.#awayWhileHeld();
    else this.#backFromHold();
  }

  /** Lets an open conversation go for the hold; one connecting follows once it stands. */
  async #awayWhileHeld(): Promise<void> {
    if (!this.#held || this.state.voice !== "live" || this.state.paused || this.state.pausing) return;
    this.#awayForHold = true;
    this.#invitationDue = true;
    await this.pause(this.#held);
    // Refused: nothing was let go, so there is nothing to pick up.
    if (!this.state.pausing && !this.state.paused) this.#awayForHold = false;
  }

  /**
   * Picks up what the hold let go, once the engine has both let the
   * conversation go and invited again; the two come in either order, and a
   * pause heard late would close what is connecting.
   */
  #backFromHold(): void {
    if (this.#held || !this.#awayForHold || !this.state.paused) return;
    if (this.state.pausing || this.#invitationDue) return;
    this.#awayForHold = false;
    this.resume();
  }

  /** Answers an invitation, or keeps it for the end of a hold. */
  #answerInvitation(): void {
    if (this.#held) {
      this.state.paused = true;
      this.state.pausing = false;
      this.#awayForHold = true;
      return;
    }
    void this.#openVoice();
  }

  /** Switches a feature during play; off is always allowed, on within the offer. */
  async setToggle(session: SessionRef, toggle: ToggleName, on: boolean): Promise<boolean> {
    return this.#post(() => session.client.postApiEngineSessionsIdToggles(session.id, { toggle, on }), "errors.switchFailed");
  }

  /** Changes the text length or style from the game's next reply on; the server keeps it for later games. */
  setText(session: SessionRef, choice: TextChoice): Promise<boolean> {
    // One after the other, so the last pick is the one that stays.
    this.#lastText = this.#lastText.then(() =>
      this.#post(async () => {
        const change = choice as { length?: TextLength; style?: TextStyle };
        this.state.text = (await session.client.putApiEngineSessionsIdText(session.id, change)).data;
      }, "errors.switchFailed"),
    );
    return this.#lastText;
  }

  async #post(call: () => Promise<unknown>, failure: TextKey): Promise<boolean> {
    try {
      await call();
      this.state.problem = null;
      this.#notify();
      return true;
    } catch (thrown) {
      this.state.problem = notice(failure, await detailOf(thrown));
      this.#notify();
      return false;
    }
  }

  /** Fetches what the session may run on, and what it settled on. */
  async loadOptions(session: SessionRef): Promise<void> {
    let options;
    try {
      ({ data: options } = await session.client.getApiEngineSessionsIdOptions(session.id));
    } catch {
      return;
    }
    this.state.options = options;
    this.state.settled = options.settled ?? null;
    this.#notify();
  }

  /**
   * Sends one clip of the player's speech, PCM16 at 24 kHz mono, as one
   * utterance. The player's line is pending until the engine says what it
   * heard, on `said`, or that nothing came through.
   */
  speak(clip: ArrayBuffer): void {
    this.#clips++;
    this.state.hearing = true;
    this.state.redo = null;
    this.state.fault = null;
    this.transport.send(clip);
    this.#notify();
  }

  /**
   * Says whether the player speaks only while holding a button, in a live
   * conversation. The microphone itself is the page's; the engine is told so
   * its director takes the player's long pauses for normal.
   */
  setPushToTalk(on: boolean): void {
    if (this.#pushToTalk === on) return;
    this.#pushToTalk = on;
    this.transport.send(JSON.stringify({ pushToTalk: on }));
  }

  /** Sends typed input, which live and turn-based genres both take. */
  say(text: string): void {
    this.#said = text;
    this.#typed.push(text);
    this.state.redo = null;
    this.transport.send(JSON.stringify({ text }));
  }

  /** Tells the player of a fault that leaves the controls working, such as a microphone refused. */
  fault(said: Notice): void {
    this.state.fault = said;
    this.#notify();
  }

  /** Marks the player taking the floor, so the next reply starts a new line. */
  takeFloor(): void {
    if (this.#openPartner) {
      this.#openPartner.complete = true;
      this.#openPartner = null;
    }
    this.#closeOpen();
  }

  /** Ends the first character's open utterance, as its own boundary does. */
  #closeOpen(): void {
    if (this.#open) {
      this.#open.complete = true;
      this.#open = null;
      this.#notify();
    }
  }

  /** Resolves once the connection is open, and rejects if it never gets there. */
  async whenReady(timeoutMs = 5_000): Promise<void> {
    await this.until((state) => {
      if (state.connection === "failed" || state.connection === "closed") {
        throw new Error(`session ${state.connection}`);
      }
      return state.connection === "open";
    }, timeoutMs);
  }

  /** Resolves when the state satisfies a predicate, which is how tests wait. */
  until(predicate: (state: PlaybackEngineState) => boolean, timeoutMs = 10_000): Promise<PlaybackEngineState> {
    if (predicate(this.state)) return Promise.resolve(this.state);

    return new Promise((resolve, reject) => {
      let stop = (): void => {};
      const settle = (run: () => void): void => {
        clearTimeout(timer);
        stop();
        run();
      };

      const timer = setTimeout(
        () => settle(() => reject(new Error("timed out waiting for the expected state"))),
        timeoutMs,
      );

      stop = this.subscribe((state) => {
        let matched = false;
        try {
          matched = predicate(state);
        } catch (error) {
          settle(() => reject(error));
          return;
        }
        if (matched) settle(() => resolve(state));
      }, false);
    });
  }

  #receive(data: TransportMessage): void {
    if (data instanceof ArrayBuffer) {
      this.#hear(data);
      this.#notify();
      return;
    }

    let parsed: unknown;
    try {
      parsed = JSON.parse(data);
    } catch {
      return;
    }
    if (!isSessionEvent(parsed)) return;
    if (this.#meanwhile && CONVERSATION.has(parsed.Stream)) this.#meanwhile.push(parsed);
    else this.#apply(parsed);
  }

  #apply(event: SessionEvent): void {
    switch (event.Stream) {
      case "text":
        if (event.Value.startsWith(TEXT_OPEN)) {
          this.#opening(event.Value.slice(TEXT_OPEN.length));
          break;
        }
        // An empty delta closes the utterance, ordered against the text it ends;
        // a discard drops it unfinished, as a broken reply is made again.
        if (event.Value === "") this.#closeOpen();
        else if (event.Value === TEXT_DISCARD) this.#discard();
        else if (event.Value.startsWith(TEXT_REPLACE)) this.#replace(event.Value.slice(TEXT_REPLACE.length));
        else {
          const words = this.#open ? event.Value : this.#finishCutOff("npc", event.Value);
          if (words !== "") {
            // A reply ends the player's line, which a history kept before lines were closed leaves open.
            this.#closeSaying();
            this.#extend(words);
          }
        }
        // Something answered, so a fault reported earlier has passed.
        this.state.fault = null;
        break;
      case "text-b":
        // The second character, its own utterances beside the first's.
        if (event.Value === "") {
          if (this.#openPartner) this.#openPartner.complete = true;
          this.#openPartner = null;
        } else {
          if (!this.#openPartner) {
            this.#openPartner = { id: this.#nextUtterance++, speaker: "npc", seat: "b", text: "", complete: false };
            this.state.utterances.push(this.#openPartner);
          }
          this.#openPartner.text += event.Value;
        }
        this.state.fault = null;
        break;
      case "cast":
        this.state.cast = parseCast(event.Value) ?? this.state.cast;
        break;
      case "said":
        this.#applySaid(event.Value);
        break;
      case "problem":
        this.#applyProblem(event.Value);
        break;
      case "image":
        this.#applyImage(event.Value);
        break;
      case "props":
        this.state.props = parseProps(event.Value) ?? this.state.props;
        break;
      case "labels": {
        // A failed translation sends an empty object, which takes nothing away.
        const labels = parseProps(event.Value);
        if (labels && Object.keys(labels).length > 0) this.state.statusLabels = labels;
        break;
      }
      case "error":
        this.#applyError(event.Value);
        break;
      case "state":
        this.#applyBlockState(event.Value);
        break;
      case "usage":
        this.#applyUsage(event.Value);
        break;
      case "connect":
        this.#invitationDue = false;
        // An invitation that waits for the press follows a pause, or a conversation that could
        // not go on by itself: answering it would re-bill one nobody asked to resume. Any other
        // is answered at once, the first and one after the provider dropped the conversation.
        if (event.Value === INVITE_PRESS) {
          this.state.paused = true;
          this.#backFromHold();
        } else {
          this.#answerInvitation();
        }
        this.state.invited = true;
        break;
      case "settled":
        this.#applySettled(event.Value);
        break;
      case "journal":
        this.#applyJournal(event.Value);
        break;
      case "heartbeat":
        // Only proof the socket lives, which the transport has already taken.
        return;
      case "over":
        // Final: the conversation is let go for good, and nothing offers to resume it.
        this.state.over = overReason(event.Value);
        this.state.paused = false;
        this.state.pausing = false;
        this.state.resuming = false;
        this.state.invited = false;
        this.state.voice = "idle";
        this.#awayForHold = false;
        this.voice?.close();
        break;
      case "pause":
        // Let go for silence or on request; the session itself stays.
        this.state.paused = true;
        this.state.pausing = false;
        this.state.voice = "idle";
        this.voice?.close();
        this.#backFromHold();
        break;
      default:
        this.state.notes.push(`${event.Stream}: ${event.Value}`);
    }
    this.#notify();
  }

  /** A failure loses only the voice; transcript and portrait keep arriving over the stream. */
  async #openVoice(): Promise<void> {
    // One negotiation at a time: two offers in flight race and close each other's connection.
    if (!this.voice || this.state.voice === "connecting") {
      this.state.resuming = false;
      return;
    }
    // A conversation the provider dropped leaves its audio connection behind; a new one replaces it.
    if (this.state.voice === "live") this.voice.close();
    this.state.voice = "connecting";
    this.state.problem = null;
    this.#notify();
    try {
      await this.voice.connect();
      // Paused clears only once connected; until then it is still the paused conversation.
      this.state.voice = "live";
      this.state.paused = false;
      this.state.problem = null;
      void this.#awayWhileHeld();
    } catch (error) {
      this.state.voice = "failed";
      this.state.problem = notice("errors.voiceFailed", error);
    }
    this.state.resuming = false;
    this.#notify();
  }

  /** Rebuilds what a reloaded page missed; the socket carries only what is happening. */
  async restore(session: SessionRef): Promise<void> {
    // The wiring is the reachability check; loadTopology says what went wrong.
    if (!(await this.loadTopology(session))) {
      this.#notify();
      return;
    }
    await this.#loadSnapshot(session);
    await this.loadOptions(session);
    await this.#loadHistory(session);
    await this.#loadJournal(session);

    // Audio opens here from where the session stands, so replay never resumes a pause.
    if (this.state.invited && !this.state.paused && !this.state.over && this.state.voice === "idle") {
      this.#answerInvitation();
      this.#notify();
    }
    this.#backFromHold();
  }

  async #loadSnapshot(session: SessionRef): Promise<void> {
    let snapshot;
    try {
      ({ data: snapshot } = await session.client.getApiEngineSessionsIdState(session.id));
    } catch {
      return;
    }
    this.state.phases = snapshot.phases as Record<string, Phase>;
    this.state.props = snapshot.props;
    this.state.usage = snapshot.usage;
    this.state.started = snapshot.started;
    this.state.settled = snapshot.settled ?? null;
    this.state.text = snapshot.text ?? null;
    if (snapshot.over) this.state.over = overReason(snapshot.over.reason);
    // The invitation predates a reloaded page, so it asks where the conversation stands.
    // "open" is a conversation this page lost, so it offers again.
    switch (snapshot.conversation as Conversation | undefined) {
      case "awaiting":
      case "open":
        this.state.invited = true;
        break;
      case "paused":
        this.state.invited = true;
        this.state.paused = true;
        // Paused and invited while this page was not listening.
        this.state.pausing = false;
        this.#invitationDue = false;
        break;
    }
    this.#notify();
  }

  /** The journal so far replaces what the page held; later entries arrive as events. */
  async #loadJournal(session: SessionRef): Promise<void> {
    let journal: unknown;
    try {
      ({ data: journal } = await session.client.getApiEngineSessionsIdJournal(session.id));
    } catch {
      return;
    }
    if (!Array.isArray(journal)) return;
    this.state.journal = (journal as JournalEntry[]).slice(-JOURNAL_KEPT);
    this.#notify();
  }

  #applyJournal(value: string): void {
    let entry: JournalEntry;
    try {
      entry = JSON.parse(value) as JournalEntry;
    } catch {
      return;
    }
    this.state.journal.push(entry);
    if (this.state.journal.length > JOURNAL_KEPT) this.state.journal.splice(0, this.state.journal.length - JOURNAL_KEPT);
  }

  /** Replayed history goes through the same path as live events. */
  async #loadHistory(session: SessionRef): Promise<void> {
    let history: unknown;
    try {
      ({ data: history } = await session.client.getApiEngineSessionsIdHistory(session.id));
    } catch {
      return;
    }
    if (!Array.isArray(history)) return;
    for (const event of history) {
      if (isSessionEvent(event)) this.#apply(event);
    }
  }

  /** Fetches the wiring once, as it never changes during a session. */
  async loadTopology(session: SessionRef): Promise<boolean> {
    let topology;
    try {
      ({ data: topology } = await session.client.getApiEngineSessionsIdTopology(session.id));
    } catch (thrown) {
      // The engine refuses with a reason: unknown, or stored too long ago to resume.
      const refusal = await refusalOf(thrown);
      if (refusal) this.refuse(refusal);
      // Only an unreachable server throws something other than its answer.
      else this.state.problem = notice("errors.serverUnreachable");
      return false;
    }

    this.state.problem = null;
    this.state.refusal = null;
    this.state.topology = topology;
    // Labels that arrived before the wiring stand over the topology's.
    this.state.statusLabels = { ...topology.statusLabels, ...this.state.statusLabels };
    // A gate that opened before the wiring arrived would otherwise look unstarted.
    this.#recomputeStarted();
    this.#notify();
    return true;
  }

  /** Shows why the session cannot be had, such as a launch the platform refused. */
  refuse(refusal: Refusal): void {
    this.state.refusal = refusal;
    this.state.problem = explain(refusal);
    this.#notify();
  }

  /**
   * An error the game goes on after, reported as its code and the text the
   * failed block was given. A dropped turn of a line this page sent is said to
   * the player, and the line is given back to send again with one press; one
   * replayed from history is long past. A turn that failed before any prose
   * is the opening's, said so the player knows to begin; the next text clears
   * it. A picture that failed is said, and the turn stands. A clip of which
   * nothing came through ends its wait, and the player is told to speak again
   * or type. Features taken away, as by a budget or a workshop's limits, are
   * told in the story and stay there, as is a tier lowered, by both tiers'
   * names. A typed line the session did not take is said, and given back.
   * Equipping that failed, and any error the page does not know, are
   * unexpected: a lead in the player's language, the engine's words after it.
   */
  #applyError(value: string): void {
    const report = parseErrorReport(value);
    if (report === null) {
      this.state.notices.push(unexpected("errors.unexpected", value));
      return;
    }
    switch (report.code) {
      case "turn_failed":
        if (this.#said === null) {
          if (!this.state.utterances.some((u) => u.speaker === "npc" && u.complete && u.text !== "")) {
            this.state.fault = notice("errors.openingFailed");
          }
          break;
        }
        this.state.fault = notice("errors.turnFailed");
        this.state.redo = this.#said;
        this.#said = null;
        break;
      case "image_failed":
        this.state.fault = notice("errors.imageFailed");
        break;
      case "features_reduced":
        this.state.notices.push(notice(lostFeatures(report.text)));
        break;
      case "tier_lowered":
        this.state.notices.push({
          key: "errors.tierLowered",
          values: { from: tierName(report.params?.["from"]), to: tierName(report.params?.["to"]) },
        });
        break;
      case "equip_failed":
        this.state.notices.push(unexpected("errors.equipFailed", report.text));
        break;
      case "input_refused":
        // The line never became a turn: it goes back into the box.
        if (this.#typed[0] === report.text) this.#typed.shift();
        this.state.fault = { key: "errors.inputRefused", detail: report.params?.["reason"] ?? "" };
        this.state.redo = report.text;
        break;
      case "voice_failed":
        // Only a clip this page sent: one replayed from history is long past.
        if (this.#clips === 0) break;
        this.#settleClip();
        this.state.fault = notice("errors.notHeard");
        break;
    }
  }

  /** Ends the wait of the oldest clip sent, heard or failed. */
  #settleClip(): void {
    this.#clips--;
    this.state.hearing = this.#clips > 0;
  }

  /** Ends the player's line still filling in, if there is one. */
  #closeSaying(): void {
    if (this.#saying) this.#saying.complete = true;
    this.#saying = null;
  }

  /**
   * A line of the player's, typed or as the engine heard it, filling in like
   * the character's and closed by an empty delta: a typed line and one heard
   * from a clip come whole, a live conversation's speech as it is
   * transcribed. A new line ends the reply before it and joins the
   * conversation. A line heard from a clip this page sent ends that clip's
   * wait, and is the line given back if its turn is dropped; a typed one was
   * kept when it was sent.
   */
  #applySaid(delta: string): void {
    if (delta === "") {
      this.#closeSaying();
      return;
    }
    if (this.#saying) {
      this.#saying.text += delta;
      return;
    }
    if (this.#typed[0] !== delta) delta = this.#finishCutOff("player", delta);
    if (delta === "") return;
    this.takeFloor();
    this.#saying = { id: this.#nextUtterance++, speaker: "player", text: delta, complete: false };
    this.state.utterances.push(this.#saying);
    if (this.#typed[0] === delta) {
      this.#typed.shift();
    } else if (this.#clips > 0) {
      this.#settleClip();
      this.#said = delta;
    }
    // Something answered, so a fault reported earlier has passed.
    this.state.fault = null;
  }

  /** A key failing during play: told apart from a lost connection, and not blocking. */
  #applyProblem(value: string): void {
    try {
      const refusal = JSON.parse(value) as Refusal;
      this.state.fault = explain(refusal);
    } catch {
      // A malformed report costs the notice, not the game.
    }
  }

  /** The gate is found by role, so the core need not know what a genre calls it. */
  #recomputeStarted(): void {
    const gate = this.state.topology?.nodes.find((node) => node.role === "gate");
    this.state.started = gate ? this.state.phases[gate.name] === "ready" : false;
  }

  #applyBlockState(value: string): void {
    let parsed: unknown;
    try {
      parsed = JSON.parse(value);
    } catch {
      return;
    }
    const report = parsed as Partial<BlockState>;
    if (typeof report.node !== "string" || typeof report.phase !== "string") return;

    const was = this.state.phases[report.node];
    this.state.phases[report.node] = report.phase;
    this.#recordRun(report.node, was, report.phase);
    this.#recomputeStarted();
  }

  /** A block that starts working is a new run; one that is ready again finished its latest. */
  #recordRun(node: string, was: Phase | undefined, phase: Phase): void {
    const runs = this.state.runs;
    if (phase === "working" && was !== "working") {
      runs.push({ id: ++this.#runs, node, done: false });
      if (runs.length > MAX_RUNS) runs.splice(0, runs.length - MAX_RUNS);
      return;
    }
    if (phase === "ready") {
      for (let i = runs.length - 1; i >= 0; i--) {
        const run = runs[i]!;
        if (run.node === node && !run.done) {
          run.done = true;
          break;
        }
      }
    }
  }

  #applySettled(value: string): void {
    try {
      this.state.settled = JSON.parse(value) as Settled;
    } catch {
      // A malformed report costs a display update, not the game.
    }
  }

  #applyUsage(value: string): void {
    try {
      this.state.usage = JSON.parse(value) as UsageReport;
    } catch {
      // A malformed report costs a display update, not the conversation.
    }
  }

  /**
   * Plays a frame of spoken reply as it arrives, queued after the one before;
   * a discard stops the speech and drops the queue, so a reply made again
   * speaks from its start. A live voice connection plays the character
   * itself, so the frames that mirror it are only counted.
   */
  #hear(frame: ArrayBuffer): void {
    if (frame.byteLength === AUDIO_DISCARD_BYTES) {
      this.state.audioDiscards++;
      this.speaker?.discard();
      return;
    }
    this.state.audioChunks++;
    if (this.state.voice !== "live") this.speaker?.play(frame);
  }

  /**
   * In a live conversation one side's words cut the other's line off, and the
   * punctuation that ended its sentence still comes after. It goes back to
   * that line, so it does not open one of its own; what follows it is returned.
   */
  #finishCutOff(speaker: Utterance["speaker"], delta: string): string {
    const end = SENTENCE_REST.exec(delta)?.[0];
    if (!end || voiceMode(this.state) !== "full-duplex") return delta;
    const cut = this.state.utterances.filter((u) => u.speaker === speaker).at(-1);
    if (!cut || !/[\p{L}\p{N}]\s*$/u.test(cut.text)) return delta;
    cut.text = cut.text.trimEnd() + end.trim();
    return delta.slice(end.length);
  }

  #extend(delta: string): void {
    if (!this.#open) {
      this.#open = { id: this.#nextUtterance++, speaker: "npc", text: "", complete: false };
      this.state.utterances.push(this.#open);
      if (this.#nextName !== null) {
        this.#name(this.#open, this.#nextName);
        this.#nextName = null;
      } else if (this.#unnamed !== null) {
        this.#open.picture = this.#unnamed;
        this.#unnamed = null;
      }
    }
    this.#open.text += delta;
  }

  /**
   * Hears the name of the utterance that follows. One already being told
   * without a name is the one meant: this page came in its middle, and has the
   * name from the history.
   */
  #opening(name: string): void {
    if (this.#open && this.#open.name === undefined) this.#name(this.#open, name);
    else this.#nextName = name;
  }

  /** Names an utterance, and gives it the picture that came before it. */
  #name(utterance: Utterance, name: string): void {
    utterance.name = name;
    const early = this.#early.get(name);
    if (early === undefined) return;
    utterance.picture = early;
    this.#early.delete(name);
  }

  /**
   * Puts a picture to the utterance it names, or keeps it until that one is
   * told. One that names none is an old session's: it goes to the latest line
   * if that is the game's and has no picture, else to the next.
   */
  #applyImage(value: string): void {
    const named = parsePicture(value);
    const src = named?.src ?? value;
    this.state.image = src;
    if (!isPicture(src)) return;
    if (named) {
      const utterance = this.state.utterances.find((u) => u.name === named.name);
      if (utterance) utterance.picture = src;
      else this.#early.set(named.name, src);
      return;
    }
    const last = this.state.utterances.at(-1);
    if (last?.speaker === "npc" && last.picture === undefined) last.picture = src;
    else this.#unnamed = src;
  }

  /** Replaces the text of the utterance still open, as when a reply was tidied after it streamed. */
  #replace(text: string): void {
    if (this.#open) this.#open.text = text;
    else this.#extend(text);
  }

  /**
   * Drops the text of the utterance still open, which is never finished. It
   * stays open, empty, so the retried reply fills the same place: the feed is
   * a timeline, and nothing is taken out of it.
   */
  #discard(): void {
    if (this.#open) this.#open.text = "";
  }

  #set(connection: PlaybackEngineState["connection"]): void {
    this.state.connection = connection;
    this.#notify();
  }

  #notify(): void {
    for (const listener of this.#listeners) listener(this.state);
  }
}

type Utterance = PlaybackEngineState["utterances"][number];

/** Reads an error event's value, a report of a known code; anything else is null. */
function parseErrorReport(value: string): ErrorReport | null {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    return null;
  }
  if (typeof parsed !== "object" || parsed === null) return null;
  const report = parsed as Partial<ErrorReport>;
  if (typeof report.code !== "string" || !(ERROR_CODES as readonly string[]).includes(report.code)) return null;
  const text = typeof report.text === "string" ? report.text : "";
  if (typeof report.params !== "object" || report.params === null) return { code: report.code, text };
  return { code: report.code, text, params: report.params };
}

/** Reads an image event's value that names its utterance; null for one that is the image itself. */
function parsePicture(value: string): Picture | null {
  if (!value.startsWith("{")) return null;
  let parsed: Partial<Picture>;
  try {
    parsed = JSON.parse(value) as Partial<Picture>;
  } catch {
    return null;
  }
  if (typeof parsed.name !== "string" || typeof parsed.src !== "string") return null;
  return { name: parsed.name, src: parsed.src };
}

/** Reads a props event's value, a JSON object of strings; one that does not read is null. */
function parseProps(value: string): Props | null {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    return null;
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) return null;
  const props: Record<string, string> = {};
  for (const [name, field] of Object.entries(parsed)) {
    if (typeof field === "string") props[name] = field;
  }
  return props;
}

/** The cast's names, from its reply; null when it carries none. */
function parseCast(value: string): { a: string; b: string } | null {
  try {
    const cast = JSON.parse(value) as { nameA?: unknown; nameB?: unknown };
    if (typeof cast.nameA !== "string" || typeof cast.nameB !== "string") return null;
    return { a: cast.nameA, b: cast.nameB };
  } catch {
    return null;
  }
}

/** An unexpected failure: a lead in the player's language, and the engine's words after it, untranslated. */
function unexpected(key: TextKey, detail: string): Notice {
  return { key, values: { detail }, detail };
}

/** A tier by its name in the player's language; one the page does not know keeps the engine's word. */
function tierName(tier: string | undefined): NoticeValue {
  const key = tierKey(tier);
  return key ? { key } : (tier ?? "");
}

/**
 * What the player is told of features taken away, from the toggles the
 * engine names: pictures, sound (any of its toggles), or both.
 */
function lostFeatures(toggles: string): TextKey {
  const lost = toggles.split(",");
  const images = lost.includes("images");
  const sound = lost.some((toggle) => toggle.startsWith("audio"));
  if (images && !sound) return "errors.featuresReducedImages";
  if (sound && !images) return "errors.featuresReducedSound";
  return "errors.featuresReduced";
}
