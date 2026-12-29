/**
 * Experimental (#745): the game's own head speaks the character's lines, by avatarz
 * with HeadAudio reading the lips off the sound. Should it fail to load, the
 * picture and the subtitles stay as they are.
 *
 * While it is up it also plays the voice, held back a little, so the
 * lips and the sound come together. Otherwise the connection plays it itself.
 */
import { hasStandingImage, isPicture, type PlaybackEngineState } from "../state.js";
import { Lips } from "./lips.js";
import { putUp, takeDown, type Head } from "./talking-head.js";

const FILES = new URL("./avatar/", import.meta.url);

export class Avatar {
  #wanted = false;
  #loading = false;
  /** Set once it could not be loaded: it is not tried again on this page. */
  #failed = false;
  #head: Head | null = null;
  #context: AudioContext | null = null;
  /** Where each connection's voice goes in; it outlives them. */
  #bus: GainNode | null = null;
  #stream: MediaStream | null = null;
  #source: MediaStreamAudioSourceNode | null = null;
  #live = false;
  #pose = "";
  /** The scene's picture once more, over the head: it lights it in the scene's colours. */
  readonly #light = document.createElement("img");

  /**
   * @param headOfGame gets the game's head, an offset.ply, or null if it has none.
   * @param onPlays says whether the voice is played here, so it is not heard twice.
   */
  constructor(
    private readonly root: HTMLElement,
    private readonly layer: HTMLElement,
    private readonly headOfGame: () => Promise<ArrayBuffer | null>,
    private readonly onPlays: (here: boolean) => void,
  ) {
    this.#light.className = "avatar-light";
    this.#light.alt = "";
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

  render(state: PlaybackEngineState, wanted: boolean): void {
    this.#live = state.voice === "live";
    this.#wanted = wanted && !state.over && !this.#failed;
    this.#shine(hasStandingImage(state) && state.image && isPicture(state.image) ? state.image : null);
    if (this.#wanted && !this.#head) void this.#load();
    if (!this.#wanted && this.#head) this.#drop();
  }

  async #load(): Promise<void> {
    if (this.#loading) return;
    this.#loading = true;
    const context = new AudioContext();
    this.#context = context;
    context.onstatechange = () => this.#route();
    this.#wake();
    try {
      const head = await this.headOfGame();
      if (!head) throw new Error("the game has no head");
      // Laid out before it loads: the renderer measures its place.
      this.layer.hidden = false;
      this.#bus = context.createGain();
      this.#head = await putUp(FILES, this.layer, head, {
        context,
        source: this.#bus,
        extractor: new Lips(FILES),
        onFrame: ({ speaking }) => this.#strike(speaking),
      });
      this.layer.append(this.#light);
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
  }

  #drop(): void {
    takeDown(this.#head, this.layer);
    this.#head = null;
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
    this.root.classList.remove("avatared");
    this.#route();
  }

  #shine(picture: string | null): void {
    this.#light.hidden = !picture;
    if (picture && this.#light.getAttribute("src") !== picture) this.#light.src = picture;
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
