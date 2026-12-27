/**
 * The player's own audio connection, over WebRTC.
 *
 * Audio runs between this browser and the model. The engine is not on that
 * path: it creates the session, holds the API key, brokers the offer below, and
 * then watches the conversation over a control connection of its own. So the
 * page never sees a spendable key, and the engine never relays a megabyte a
 * minute of speech for every player.
 *
 * It lives under ui/ because it needs a microphone and a speaker, and the core
 * has neither — the same reason the graph library lives here.
 */
import { detailOf, type SessionRef } from "../client.js";
import { NoticeError, notice } from "../texts.js";
import type { Voice } from "../voice.js";

export class WebRTCVoice implements Voice {
  #peer: RTCPeerConnection | null = null;
  #microphone: MediaStream | null = null;
  /** Whether the microphone may send, kept for a microphone not yet open. */
  #sending = true;
  #speaker: HTMLAudioElement | null = null;
  #muted = false;
  /** What makes the stand-in silence where there is no microphone. */
  #silence: AudioContext | null = null;

  /**
   * @param session the session, which brokers the offer.
   * @param onRemoteTrack hands the character's audio to whatever plays it.
   * @param onMicrophone says whether a microphone was found. Given, a page
   *   without one still connects, sending silence, and the player types;
   *   not given, a missing microphone is an error.
   */
  constructor(
    private readonly session: SessionRef,
    private readonly onRemoteTrack?: (stream: MediaStream) => void,
    private readonly onMicrophone?: (found: boolean) => void,
  ) {}

  async connect(): Promise<void> {
    // Checked before anything is announced or asked for. A page that says it is
    // opening a microphone while the engine is unreachable blames the wrong
    // thing, and asks somebody for permission it has no use for.
    await this.#reachable();

    const peer = new RTCPeerConnection();
    this.#peer = peer;

    // The data channel is created before the offer, because it has to be
    // described in the SDP the engine is about to exchange.
    peer.createDataChannel("oai-events");

    peer.ontrack = (event) => {
      const [stream] = event.streams;
      if (!stream) return;
      this.#play(stream);
      this.onRemoteTrack?.(stream);
    };

    try {
      this.#microphone = await navigator.mediaDevices.getUserMedia({
        audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
      });
      this.onMicrophone?.(true);
    } catch {
      if (!this.onMicrophone) throw new NoticeError(notice("errors.noMicrophone"));
      // The model's time moves on only while it receives audio, so a player
      // who can only type sends silence in the microphone's place.
      this.#silence = new AudioContext();
      this.#microphone = silence(this.#silence);
      this.onMicrophone(false);
    }
    // Shut from the start where push-to-talk holds it shut, before any of it is sent.
    this.setSending(this.#sending);
    for (const track of this.#microphone.getAudioTracks()) {
      peer.addTrack(track, this.#microphone);
    }

    await peer.setLocalDescription(await peer.createOffer());
    await gathered(peer);

    const offer = peer.localDescription?.sdp;
    if (!offer) throw new Error("the browser produced no offer to send");

    let sdp: string;
    try {
      ({ data: { sdp } } = await this.session.client.postApiEngineSessionsIdConnect(this.session.id, { sdp: offer }));
    } catch (thrown) {
      throw new Error(`the engine refused the connection: ${await detailOf(thrown)}`);
    }
    // The answer took a round trip, and this connection may have been let go
    // while it was away — a pause closes the peer, and a later attempt replaces
    // it. Answering a peer that is no longer the one in use fails, and the
    // failure would be reported as a voice that could not be opened.
    if (this.#peer !== peer || peer.signalingState === "closed") {
      throw new Error("the conversation was let go while it was connecting");
    }
    await peer.setRemoteDescription({ type: "answer", sdp });
  }

  /** Confirms the engine is answering before the rest of this is attempted. */
  async #reachable(): Promise<void> {
    try {
      await this.session.client.getApiEngineSessionsIdState(this.session.id);
    } catch (thrown) {
      if (!(thrown instanceof Response)) throw new NoticeError(notice("errors.serverUnreachable"));
      throw new NoticeError(notice("errors.voiceFailed", `the game server answered ${thrown.status}; this session may have ended`));
    }
  }

  setSending(on: boolean): void {
    this.#sending = on;
    for (const track of this.#microphone?.getAudioTracks() ?? []) {
      track.enabled = on;
    }
  }

  close(): void {
    for (const track of this.#microphone?.getAudioTracks() ?? []) track.stop();
    this.#microphone = null;
    void this.#silence?.close();
    this.#silence = null;
    this.#peer?.close();
    this.#peer = null;
    if (this.#speaker) {
      this.#speaker.srcObject = null;
      this.#speaker.remove();
      this.#speaker = null;
    }
  }

  #play(stream: MediaStream): void {
    if (!this.#speaker) {
      // An element rather than the Web Audio API: WebRTC already delivers a
      // playable stream with its jitter buffer attached, and scheduling it by
      // hand would be re-solving what the transport did.
      this.#speaker = document.createElement("audio");
      this.#speaker.autoplay = true;
      document.body.append(this.#speaker);
    }
    this.#speaker.muted = this.#muted;
    this.#speaker.srcObject = stream;
  }

  /** Silences this connection's own playback, for whoever plays its stream instead. */
  setMuted(on: boolean): void {
    this.#muted = on;
    if (this.#speaker) this.#speaker.muted = on;
  }
}

/**
 * Two characters' connections, one per seat. Each hears the player and the
 * other, mixed here with Web Audio; the player hears both.
 */
export class DuoVoice implements Voice {
  #peers: RTCPeerConnection[] = [];
  #microphone: MediaStream | null = null;
  /** Whether the microphone may send, kept for a microphone not yet open. */
  #sending = true;
  #context: AudioContext | null = null;
  #speakers: HTMLAudioElement[] = [];

  /** @param seats the topology's seats, the first character's first. */
  constructor(
    private readonly session: SessionRef,
    private readonly seats: readonly string[],
  ) {}

  async connect(): Promise<void> {
    await reachable(this.session);
    // Allowed to run by the player's press that started or resumed the game.
    const context = new AudioContext();
    this.#context = context;
    void context.resume();

    try {
      this.#microphone = await navigator.mediaDevices.getUserMedia({
        audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
      });
    } catch {
      throw new NoticeError(notice("errors.noMicrophone"));
    }
    // Shut from the start where push-to-talk holds it shut, before any of it is sent.
    this.setSending(this.#sending);
    const microphone = context.createMediaStreamSource(this.#microphone);
    // What each character hears: the player, and the others once they speak.
    const ears = this.seats.map(() => context.createMediaStreamDestination());
    for (const ear of ears) microphone.connect(ear);

    // The listener first, so it hears the first character's opening.
    const order = this.seats.map((_, i) => i).reverse();
    for (const i of order) {
      const ear = ears[i];
      const seat = this.seats[i] ?? "";
      if (!ear) continue;
      const peer = new RTCPeerConnection();
      this.#peers[i] = peer;
      peer.createDataChannel("oai-events");
      peer.ontrack = (event) => {
        const [stream] = event.streams;
        if (!stream) return;
        // Web Audio hears a remote stream only while an element plays it.
        this.#play(i, stream);
        const voice = context.createMediaStreamSource(stream);
        ears.forEach((other, j) => {
          if (j !== i) voice.connect(other);
        });
      };
      for (const track of ear.stream.getAudioTracks()) peer.addTrack(track, ear.stream);

      await peer.setLocalDescription(await peer.createOffer());
      await gathered(peer);
      const offer = peer.localDescription?.sdp;
      if (!offer) throw new Error("the browser produced no offer to send");

      let sdp: string;
      try {
        ({ data: { sdp } } = await this.session.client.postApiEngineSessionsIdConnect(this.session.id, { sdp: offer, seat }));
      } catch (thrown) {
        throw new Error(`the engine refused the connection: ${await detailOf(thrown)}`);
      }
      if (this.#peers[i] !== peer || peer.signalingState === "closed") {
        throw new Error("the conversation was let go while it was connecting");
      }
      await peer.setRemoteDescription({ type: "answer", sdp });
    }
  }

  setSending(on: boolean): void {
    this.#sending = on;
    for (const track of this.#microphone?.getAudioTracks() ?? []) {
      track.enabled = on;
    }
  }

  close(): void {
    for (const track of this.#microphone?.getAudioTracks() ?? []) track.stop();
    this.#microphone = null;
    for (const peer of this.#peers) peer?.close();
    this.#peers = [];
    for (const speaker of this.#speakers) {
      speaker.srcObject = null;
      speaker.remove();
    }
    this.#speakers = [];
    void this.#context?.close();
    this.#context = null;
  }

  #play(i: number, stream: MediaStream): void {
    let speaker = this.#speakers[i];
    if (!speaker) {
      speaker = document.createElement("audio");
      speaker.autoplay = true;
      document.body.append(speaker);
      this.#speakers[i] = speaker;
    }
    speaker.srcObject = stream;
  }
}

/**
 * How long the microphone stays open after the button is let go, so the last
 * word is not cut off: speech trails the hand.
 */
const TAIL_MS = 300;

/**
 * Two seats take a DuoVoice, one a WebRTCVoice; the topology says which.
 *
 * It is also where push-to-talk gates the microphone: the connection stays
 * open, and the microphone sends only while the button is held. The model
 * hears silence otherwise, so a noisy room does not talk to the character,
 * and letting go ends the player's turn as a pause would.
 */
export class SeatedVoice implements Voice {
  #voice: Voice | null = null;
  /** What the engine asks for: off while a pause is under way. */
  #sending = true;
  #pushToTalk = false;
  #held = false;
  /** Typing into the conversation: the microphone stays shut, so keys are not heard as speech. */
  #typing = false;
  /** Whether the avatar plays the character's voice, in step with its lips. */
  #muted = false;
  #tail: ReturnType<typeof setTimeout> | null = null;

  /**
   * @param onMicrophone says whether a one-character conversation found a microphone.
   * @param onRemoteTrack hears a one-character conversation's voice, anew for each connection.
   */
  constructor(
    private readonly session: SessionRef,
    private readonly seats: () => readonly string[] | undefined,
    private readonly onMicrophone?: (found: boolean) => void,
    private readonly onRemoteTrack?: (stream: MediaStream) => void,
  ) {}

  async connect(): Promise<void> {
    this.#voice?.close();
    const seats = this.seats() ?? [];
    this.#voice =
      seats.length > 1
        ? new DuoVoice(this.session, seats)
        : new WebRTCVoice(this.session, this.onRemoteTrack, this.onMicrophone);
    this.setMuted(this.#muted);
    // A new connection is the conversation opened or picked up again: a pause
    // that shut the last one is over, and nothing is held yet.
    this.#sending = true;
    this.#held = false;
    this.#clearTail();
    this.#apply();
    await this.#voice.connect();
  }

  setSending(on: boolean): void {
    this.#sending = on;
    this.#apply();
  }

  /** Silences the page's own playback of the voice while the avatar plays it. */
  setMuted(on: boolean): void {
    this.#muted = on;
    if (this.#voice instanceof WebRTCVoice) this.#voice.setMuted(on);
  }

  /** Push-to-talk on: the microphone sends only while held. Off: it sends throughout. */
  setPushToTalk(on: boolean): void {
    this.#pushToTalk = on;
    this.#held = false;
    this.#clearTail();
    this.#apply();
  }

  /** The text field is open, or closed: while it is open the microphone is shut. */
  setTyping(on: boolean): void {
    this.#typing = on;
    this.#apply();
  }

  /** The button is held, or let go; letting go keeps listening a moment for the last word. */
  setHeld(held: boolean): void {
    this.#clearTail();
    if (held) {
      this.#held = true;
      this.#apply();
      return;
    }
    this.#tail = setTimeout(() => {
      this.#tail = null;
      this.#held = false;
      this.#apply();
    }, TAIL_MS);
  }

  close(): void {
    this.#clearTail();
    this.#held = false;
    this.#voice?.close();
    this.#voice = null;
  }

  #apply(): void {
    this.#voice?.setSending(this.#sending && !this.#typing && (!this.#pushToTalk || this.#held));
  }

  #clearTail(): void {
    if (this.#tail !== null) clearTimeout(this.#tail);
    this.#tail = null;
  }
}

/**
 * A track of silence, sent where there is no microphone: the model's time
 * moves on only while it receives audio. Started by the player's press that
 * opened the conversation, which lets the context run.
 */
function silence(context: AudioContext): MediaStream {
  void context.resume();
  const source = context.createConstantSource();
  source.offset.value = 0;
  const out = context.createMediaStreamDestination();
  source.connect(out);
  source.start();
  return out.stream;
}

/** Confirms the engine is answering before anything else is attempted. */
async function reachable(session: SessionRef): Promise<void> {
  try {
    await session.client.getApiEngineSessionsIdState(session.id);
  } catch (thrown) {
    if (!(thrown instanceof Response)) throw new NoticeError(notice("errors.serverUnreachable"));
    throw new NoticeError(notice("errors.voiceFailed", `the game server answered ${thrown.status}; this session may have ended`));
  }
}

/**
 * Waits for ICE gathering to finish, because the offer must carry its
 * candidates: the engine brokers one exchange rather than trickling.
 */
function gathered(peer: RTCPeerConnection): Promise<void> {
  if (peer.iceGatheringState === "complete") return Promise.resolve();

  return new Promise((resolve) => {
    const done = (): void => {
      if (peer.iceGatheringState !== "complete") return;
      peer.removeEventListener("icegatheringstatechange", done);
      clearTimeout(timer);
      resolve();
    };
    // Gathering can stall on an unreachable STUN server, and a slightly
    // incomplete offer connects more often than one that never gets sent.
    const timer = setTimeout(() => {
      peer.removeEventListener("icegatheringstatechange", done);
      resolve();
    }, 3_000);
    peer.addEventListener("icegatheringstatechange", done);
  });
}
