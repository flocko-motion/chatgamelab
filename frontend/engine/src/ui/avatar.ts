/**
 * Experimental (#745): a head that speaks the character's lines, by avatarz
 * with HeadAudio reading the lips off the sound. Should it fail to load, the
 * picture and the subtitles stay as they are.
 *
 * While it is up it also plays the voice, held back a little, so the
 * lips and the sound come together. Otherwise the connection plays it itself.
 */
import type { PlaybackEngineState } from "../state.js";
import type { HeadName, Tuning } from "./avatar-tuning.js";

/** avatarz's mouth; `limit` eases every channel towards where it should be, last of all on each frame. */
interface Mouth extends Pick<Tuning, "scale" | "jawMax" | "jawGain"> {
  limit(channels: Record<string, number>, seconds: number): void;
}

/** The part of avatarz used here. */
interface Head {
  setState(state: "idle" | "listening" | "speaking"): void;
  dispose(): void;
  /** Read on every frame, so setting them takes effect at once. Not avatarz's public interface. */
  extractor: Pick<Tuning, "openRate" | "closeRate" | "softness" | "leadMs">;
  renderer: { life: { mouth: Mouth } };
}
interface Avatarz {
  createTalkingHead(options: {
    context: AudioContext;
    source: AudioNode;
    canvas: HTMLCanvasElement;
    avatarUrl: string;
    extractor: "headaudio";
    renderer: "splat";
    assets: { workletUrl: string; modelUrl: string };
    onFrame: (frame: { speaking: boolean }) => void;
  }): Promise<Head>;
}

const file = (name: string): string => new URL(`./avatar/${name}`, import.meta.url).href;

export class Avatar {
  #wanted = false;
  #loading = false;
  /** Set once it could not be loaded: it is not tried again on this page. */
  #failed = false;
  #head: Head | null = null;
  /** Whose head is up, or loading. */
  #shown: HeadName | null = null;
  #context: AudioContext | null = null;
  /** Where each connection's voice goes in; it outlives them. */
  #bus: GainNode | null = null;
  #stream: MediaStream | null = null;
  #source: MediaStreamAudioSourceNode | null = null;
  #live = false;
  #pose = "";

  /**
   * @param chosen whose head is to be up.
   * @param tuning how it moves its lips, as the sliders stand.
   * @param onPlays says whether the voice is played here, so it is not heard twice.
   */
  constructor(
    private readonly root: HTMLElement,
    private readonly layer: HTMLElement,
    private readonly chosen: () => HeadName,
    private readonly tuning: () => Tuning,
    private readonly onPlays: (here: boolean) => void,
  ) {
    // A context may only start with a touch.
    for (const touch of ["touchend", "click", "keydown"]) {
      document.addEventListener(touch, () => this.#wake(), { capture: true, passive: true });
    }
  }

  /** The character's voice, anew for each connection. */
  hear(stream: MediaStream): void {
    this.#stream = stream;
    this.#plug();
  }

  /** Puts up the head chosen, in place of the one that is up. */
  swap(): void {
    // One still loading is swapped once it is up.
    if (!this.#head || this.#shown === this.chosen()) return;
    this.#drop();
    // The panel it was chosen in stays while the new one loads.
    this.root.classList.add("avatared");
    void this.#load();
  }

  /** Takes over the sliders. A longer lead is heard at once, a shorter one at the next pause. */
  tune(): void {
    if (!this.#head) return;
    const { openRate, closeRate, softness, leadMs, scale, jawMax, jawGain } = this.tuning();
    Object.assign(this.#head.extractor, { openRate, closeRate, softness, leadMs });
    Object.assign(this.#head.renderer.life.mouth, { scale, jawMax, jawGain });
  }

  render(state: PlaybackEngineState, wanted: boolean): void {
    this.#live = state.voice === "live";
    this.#wanted = wanted && !state.over && !this.#failed;
    if (this.#wanted && !this.#head) void this.#load();
    if (!this.#wanted && this.#head) this.#drop();
  }

  async #load(): Promise<void> {
    if (this.#loading) return;
    this.#loading = true;
    const context = new AudioContext();
    const shown = this.chosen();
    this.#shown = shown;
    try {
      this.#context = context;
      this.#bus = context.createGain();
      context.onstatechange = () => this.#route();
      this.#wake();
      const { createTalkingHead } = (await import(file("avatarz.js"))) as Avatarz;
      const canvas = document.createElement("canvas");
      this.layer.replaceChildren(canvas);
      // Laid out before it loads: the renderer measures its place.
      this.layer.hidden = false;
      this.#head = await createTalkingHead({
        context,
        source: this.#bus,
        canvas,
        avatarUrl: file(`${shown}.zip`),
        extractor: "headaudio",
        renderer: "splat",
        assets: { workletUrl: file("headworklet.min.mjs"), modelUrl: file("model-en-mixed.bin") },
        onFrame: ({ speaking }) => this.#strike(speaking),
      });
      this.#head.renderer.life.mouth.limit = eased();
      this.tune();
      this.root.classList.add("avatared");
      this.#plug();
    } catch (thrown) {
      console.warn("the avatar could not be loaded", thrown);
      this.#failed = true;
      this.#drop();
    } finally {
      this.#loading = false;
    }
    // Switched off while it loaded.
    if (!this.#wanted && this.#head) this.#drop();
    this.swap();
  }

  #drop(): void {
    const drawn = [...this.layer.querySelectorAll("canvas")];
    this.#head?.dispose();
    this.#head = null;
    this.#shown = null;
    // The splat renderer fails to free its canvas (an error in the console), so
    // the graphics card is freed here, once it has stopped drawing.
    setTimeout(() => {
      for (const canvas of drawn) canvas.getContext("webgl2")?.getExtension("WEBGL_lose_context")?.loseContext();
    }, 1000);
    this.#pose = "";
    this.#source?.disconnect();
    this.#source = null;
    this.#bus = null;
    const context = this.#context;
    this.#context = null;
    if (context) {
      context.onstatechange = null;
      void context.close();
    }
    this.layer.hidden = true;
    this.layer.replaceChildren();
    this.root.classList.remove("avatared");
    this.#route();
  }

  #plug(): void {
    if (this.#head && this.#context && this.#bus && this.#stream) {
      this.#source?.disconnect();
      this.#source = this.#context.createMediaStreamSource(this.#stream);
      this.#source.connect(this.#bus);
    }
    this.#route();
  }

  /** The voice is played here only while it can be heard here. */
  #route(): void {
    this.onPlays(this.#source !== null && this.#context?.state === "running");
  }

  #wake(): void {
    if (this.#context?.state === "suspended") void this.#context.resume().catch(() => {});
  }

  #strike(speaking: boolean): void {
    const pose = !this.#live ? "idle" : speaking ? "speaking" : "listening";
    if (pose === this.#pose) return;
    this.#pose = pose;
    this.#head?.setState(pose);
  }
}

/**
 * Eases the mouth as avatarz does, on a critically damped spring, but solved
 * exactly. avatarz's own steps through it frame by frame, which below about 30
 * frames a second overshoots further each time: the mouth then snaps open and
 * shut without end, in silence too.
 */
function eased(): Mouth["limit"] {
  const STIFFNESS = 40;
  const springs = new Map<string, { at: number; speed: number }>();
  return (channels, seconds) => {
    const fade = Math.exp(-STIFFNESS * seconds);
    for (const [name, target] of Object.entries(channels)) {
      if (!/^(mouth|jaw|tongue)/.test(name)) continue;
      const spring = springs.get(name) ?? { at: target, speed: 0 };
      const off = spring.at - target;
      const drift = (spring.speed + STIFFNESS * off) * seconds;
      spring.at = target + (off + drift) * fade;
      spring.speed = (spring.speed - STIFFNESS * drift) * fade;
      springs.set(name, spring);
      channels[name] = spring.at;
    }
  };
}
