/**
 * A mouth that moves as in speech without any sound: an extractor for avatarz,
 * which otherwise reads the shapes off a voice.
 */

/** avatarz's mouth shapes, in its order; "sil" is the mouth at rest. */
const SHAPES = ["sil", "PP", "FF", "TH", "DD", "kk", "CH", "SS", "nn", "RR", "aa", "E", "I", "O", "U"] as const;
type Shape = (typeof SHAPES)[number];

/** What the mouth says: each shape and how long it is held, in ms. */
const SCRIPT: readonly (readonly [Shape, number])[] = [
  ["aa", 170], ["nn", 90], ["O", 190], ["PP", 100], ["E", 150], ["SS", 110], ["I", 140], ["DD", 80], ["aa", 200],
  ["sil", 220],
  ["FF", 100], ["O", 180], ["RR", 90], ["E", 140], ["kk", 80], ["U", 180], ["PP", 100], ["aa", 210], ["nn", 90],
  ["I", 150], ["CH", 110], ["E", 170],
];

/** How fast one shape fades into the next, per second. */
const FADE = 14;
const LOUDNESS = 0.8;

export class ScriptedMouth {
  readonly name = "scripted";
  /** There is no voice to wait for the lips. */
  readonly latencyMs = 0;
  readonly #frame = { visemes: new Float32Array(SHAPES.length), jawOpen: 0, energy: 0, speaking: false, t: 0 };
  #began: number | null = null;

  /** @param now the time in ms. */
  constructor(private readonly now: () => number = () => performance.now()) {
    this.reset();
  }

  /** Says the script, from its beginning. */
  talk(): void {
    this.#began = this.now();
  }

  /** The mouth as it is now; avatarz asks on every frame. */
  read(): { visemes: Float32Array; jawOpen: number; energy: number; speaking: boolean; t: number } {
    const frame = this.#frame;
    const now = this.now();
    const share = 1 - Math.exp((-FADE * (now - frame.t)) / 1000);
    frame.t = now;
    const shape = this.#shape(now);
    frame.speaking = shape !== null;
    frame.energy += ((frame.speaking ? LOUDNESS : 0) - frame.energy) * share;
    const aim = SHAPES.indexOf(shape ?? "sil");
    frame.visemes.forEach((weight, i) => {
      frame.visemes[i] = weight + ((i === aim ? 1 : 0) - weight) * share;
    });
    return frame;
  }

  /** The mouth at rest. */
  reset(): void {
    this.#began = null;
    this.#frame.visemes.fill(0);
    this.#frame.visemes[0] = 1;
    this.#frame.energy = 0;
    this.#frame.speaking = false;
    this.#frame.t = this.now();
  }

  async start(): Promise<void> {}
  stop(): void {}

  #shape(now: number): Shape | null {
    if (this.#began === null) return null;
    let left = now - this.#began;
    for (const [shape, held] of SCRIPT) {
      if (left < held) return shape;
      left -= held;
    }
    this.#began = null;
    return null;
  }
}
