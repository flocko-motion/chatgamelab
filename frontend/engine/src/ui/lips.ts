/**
 * Reads the lips off a voice, for avatarz.
 *
 * HeadAudio decides anew some 60 times a second which sound it hears. As its
 * author means it to be used, it holds each one for a while and fades to the
 * next. The extractor avatarz brings does neither: it reads the raw decisions,
 * which HeadAudio's README calls "mainly for testing", and the mouth flaps.
 */

/** avatarz's mouth shapes, in its order. */
const SHAPES = ["sil", "PP", "FF", "TH", "DD", "kk", "CH", "SS", "nn", "RR", "aa", "E", "I", "O", "U"];

/** The part of HeadAudio used here. */
interface HeadAudio extends AudioNode {
  onvalue: (name: string, value: number) => void;
  onstarted: () => void;
  onended: () => void;
  loadModel(url: string): Promise<void>;
  start(): void;
  stop(): void;
  update(milliseconds: number): void;
  resetAll(): void;
}
interface HeadAudioModule {
  HeadAudio: new (context: BaseAudioContext, options: object) => HeadAudio;
}

export class Lips {
  readonly name = "headaudio-held";
  /**
   * How long the voice waits for the lips, in ms. Holding and fading take their
   * time, and lips should be a little ahead of the sound: at 200 they came
   * about 30 ms after it.
   */
  readonly latencyMs = 280;
  readonly #samples = new Float32Array(512);
  readonly #frame = { visemes: new Float32Array(SHAPES.length), jawOpen: 0, energy: 0, speaking: false, t: 0 };
  #node: HeadAudio | null = null;
  #meter: AnalyserNode | null = null;

  /** @param files where HeadAudio's files are. */
  constructor(private readonly files: URL) {}

  async start(source: AudioNode, context: BaseAudioContext): Promise<void> {
    const file = (name: string): string => new URL(name, this.files).href;
    const { HeadAudio } = (await import(file("headaudio.min.mjs"))) as HeadAudioModule;
    await context.audioWorklet.addModule(file("headworklet.min.mjs"));
    const frame = this.#frame;
    const node = new HeadAudio(context, {
      visemeMinMs: 120,
      visemeRampMs: 100,
      parameterData: { vadGateActiveDb: -40, vadGateInactiveDb: -60 },
    });
    await node.loadModel(file("model-en-mixed.bin"));
    node.onvalue = (name, value) => {
      const shape = SHAPES.indexOf(name.replace("viseme_", ""));
      if (shape >= 0) frame.visemes[shape] = value;
    };
    node.onstarted = () => void (frame.speaking = true);
    node.onended = () => void (frame.speaking = false);
    this.#meter = new AnalyserNode(context, { fftSize: this.#samples.length, smoothingTimeConstant: 0 });
    source.connect(node);
    source.connect(this.#meter);
    node.start();
    this.#node = node;
    frame.t = performance.now();
  }

  /** The mouth as it is now; avatarz asks on every frame. */
  read(): { visemes: Float32Array; jawOpen: number; energy: number; speaking: boolean; t: number } {
    const frame = this.#frame;
    const now = performance.now();
    this.#node?.update(Math.min(100, now - frame.t));
    frame.t = now;
    this.#meter?.getFloatTimeDomainData(this.#samples);
    const loudness = Math.sqrt(this.#samples.reduce((sum, x) => sum + x * x, 0) / this.#samples.length);
    // Eased, so a syllable's loudness does not flicker on the jaw.
    frame.energy += (Math.min(1, loudness * 3) - frame.energy) * 0.2;
    return frame;
  }

  reset(): void {
    this.#node?.resetAll();
    this.#frame.visemes.fill(0);
    this.#frame.speaking = false;
  }

  stop(): void {
    this.#node?.stop();
    this.#node?.disconnect();
    this.#meter?.disconnect();
    this.#node = this.#meter = null;
  }
}
