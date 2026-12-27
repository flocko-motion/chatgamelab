/**
 * Microphone capture and playback, at the 24 kHz mono PCM16 the realtime API
 * speaks in both directions.
 *
 * Playback schedules each chunk after the previous one rather than starting it
 * now, so a stream of deltas plays as continuous speech instead of overlapping
 * itself. It is the page's speaker: the playback-engine hands it each frame of
 * a spoken reply as it arrives.
 *
 * A browser keeps a page silent until the player has touched it, and on an
 * iPhone a touch on the web app around this page does not count. So the web
 * app hands over an audio context its Play button has opened (handedContext),
 * and without one the first touch here wakes the page's own (wake). Speech
 * that comes before that is scheduled on the sleeping context, and plays from
 * its start once it wakes.
 */
import type { Speaker } from "../speaker.js";

const SAMPLE_RATE = 24_000;

export class AudioIO implements Speaker {
  /** The page's own, for the microphone, and for speech where none was handed over. */
  #context: AudioContext | null = null;
  #worklet: Promise<void> | null = null;
  #stream: MediaStream | null = null;
  #capture: AudioWorkletNode | null = null;
  #playAt = 0;
  /** Sources scheduled and not yet ended, which a discard stops. */
  #sources = new Set<AudioBufferSourceNode>();

  /**
   * @param workletURL the capture worklet, loaded only when capture starts.
   * @param handed the context the web app opened with the player's press on Play.
   */
  constructor(
    private readonly workletURL: string,
    private readonly handed: AudioContext | null = null,
  ) {}

  /** Lazily created: a context made before a user gesture starts suspended. */
  #own(): AudioContext {
    return (this.#context ??= new AudioContext({ sampleRate: SAMPLE_RATE }));
  }

  /** The context speech plays on. */
  #output(): AudioContext {
    return this.handed && this.handed.state !== "closed" ? this.handed : this.#own();
  }

  /**
   * Has speech play from here on; called on the player's touches, as only
   * those may start sound. It also picks up after an interruption, such as a
   * phone call.
   */
  wake(): void {
    resume(this.#output());
  }

  /** Silences the page for good, as it goes: a handed context outlives it. */
  release(): void {
    this.discard();
    if (this.handed && this.handed.state !== "closed") void this.handed.close().catch(() => {});
  }

  async startCapture(onFrame: (pcm: ArrayBuffer) => void): Promise<void> {
    const context = this.#own();
    if (context.state !== "running") await context.resume();
    this.#worklet ??= context.audioWorklet.addModule(this.workletURL);
    await this.#worklet;
    this.#stream = await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, sampleRate: SAMPLE_RATE, echoCancellation: true },
    });

    const source = context.createMediaStreamSource(this.#stream);
    this.#capture = new AudioWorkletNode(context, "mic-capture");
    this.#capture.port.onmessage = (event: MessageEvent<ArrayBuffer>) => onFrame(event.data);
    source.connect(this.#capture);
    // Not connected to the destination: capture must not echo into playback.
  }

  stopCapture(): void {
    this.#capture?.port.close();
    this.#capture?.disconnect();
    this.#capture = null;
    this.#stream?.getTracks().forEach((track) => track.stop());
    this.#stream = null;
  }

  /**
   * While muted, frames are dropped as they come: the server stops speaking
   * from the next reply, and the one under way falls silent at once.
   */
  muted = false;

  /** Hears that speech may have started or ended; `sounding` says which. */
  onSounding: () => void = () => {};

  /** Whether speech can be heard now; what waits on a sleeping context cannot. */
  get sounding(): boolean {
    return this.#sources.size > 0 && this.#output().state === "running";
  }

  play(pcm: ArrayBuffer): void {
    if (this.muted) return;
    const samples = new Int16Array(pcm);
    if (samples.length === 0) return;
    const context = this.#output();
    // Not waited for: a sleeping context keeps what is scheduled on it.
    resume(context);

    const frame = context.createBuffer(1, samples.length, SAMPLE_RATE);
    const channel = frame.getChannelData(0);
    for (let i = 0; i < samples.length; i++) channel[i] = (samples[i] ?? 0) / 32768;

    const source = context.createBufferSource();
    source.buffer = frame;
    source.connect(context.destination);
    this.#sources.add(source);
    source.onended = () => {
      this.#sources.delete(source);
      this.onSounding();
    };

    this.#playAt = Math.max(this.#playAt, context.currentTime);
    source.start(this.#playAt);
    this.#playAt += frame.duration;
    this.onSounding();
  }

  /** Stops what is playing and drops what is queued, for a reply made again. */
  discard(): void {
    for (const source of this.#sources) source.stop();
    this.#sources.clear();
    this.#playAt = 0;
    this.onSounding();
  }
}

/** Asks a context to run; refused before the player has touched the page. */
function resume(context: AudioContext): void {
  if (context.state !== "running" && context.state !== "closed") void context.resume().catch(() => {});
}

/** Where the web app leaves the context its Play button opened, on its own window. */
const HANDED = "cglGameSound";

/** The context the web app around this page opened for it, or null: opened alone, or framed by another website. */
export function handedContext(): AudioContext | null {
  if (window.parent === window) return null;
  try {
    const host = window.parent as unknown as Record<string, AudioContext | undefined>;
    const context = host[HANDED];
    // Taken once: it closes with this page.
    delete host[HANDED];
    return context && context.state !== "closed" ? context : null;
  } catch {
    // a parent on another origin throws
    return null;
  }
}
