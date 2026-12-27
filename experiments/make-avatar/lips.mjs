// Three ways of moving the lips, to compare by eye in the viewer.
//
// HeadAudio decides anew some 60 times a second which sound it hears. As its
// author means it to be used, it holds each one for 120 ms and fades to the
// next in 100 ms (its README: visemeMinMs, visemeRampMs). The build of it that
// avatarz brings has neither: avatarz reads the raw decisions, which the README
// calls "mainly for testing", and evens them out with its own rates.
import { HeadAudio } from "./.cache/headaudio.min.mjs";

const AVATAR = "/frontend/engine/avatar/";
// avatarz's order, "sil" first.
const VISEMES = ["sil", "PP", "FF", "TH", "DD", "kk", "CH", "SS", "nn", "RR", "aa", "E", "I", "O", "U"];

export const LIPS = {
  "HeadAudio, as documented": { extractor: () => new Held(), mouth: { jawMax: 0.42, jawGain: 3.5 } },
  "avatarz's defaults": { extractor: () => "headaudio", mouth: { jawMax: 0.42, jawGain: 3.5 } },
  "as in the game (#752)": {
    extractor: () => "headaudio",
    tuning: { openRate: 4.5, closeRate: 4, softness: 0.7, leadMs: 110 },
    mouth: { jawMax: 0.6, jawGain: 3.5 },
  },
};

/** An avatarz extractor that leaves holding and fading to HeadAudio. */
class Held {
  name = "headaudio-held";
  /**
   * How long the voice waits for the lips, ms. Holding and fading take their
   * time, and lips should be a little ahead of the sound: at 200 they came
   * about 30 ms after it.
   */
  latencyMs = 280;
  #node = null;
  #meter = null;
  #samples = new Float32Array(512);
  #last = 0;
  #frame = { visemes: new Float32Array(VISEMES.length), jawOpen: 0, energy: 0, speaking: false, t: 0 };

  async start(source, context) {
    await context.audioWorklet.addModule(AVATAR + "headworklet.min.mjs");
    const node = new HeadAudio(context, {
      visemeMinMs: 120,
      visemeRampMs: 100,
      parameterData: { vadGateActiveDb: -40, vadGateInactiveDb: -60 },
    });
    await node.loadModel(AVATAR + "model-en-mixed.bin");
    node.onvalue = (name, value) => {
      this.#frame.visemes[VISEMES.indexOf(name.replace("viseme_", ""))] = value;
    };
    node.onstarted = () => { this.#frame.speaking = true; };
    node.onended = () => { this.#frame.speaking = false; };
    this.#meter = new AnalyserNode(context, { fftSize: 512, smoothingTimeConstant: 0 });
    source.connect(node);
    source.connect(this.#meter);
    node.start();
    this.#node = node;
    this.#last = performance.now();
  }

  read() {
    const now = performance.now();
    this.#node?.update(Math.min(100, now - this.#last));
    this.#last = now;
    this.#meter?.getFloatTimeDomainData(this.#samples);
    const loudness = Math.sqrt(this.#samples.reduce((sum, x) => sum + x * x, 0) / this.#samples.length);
    // Eased, so a syllable's loudness does not flicker on the jaw.
    this.#frame.energy += (Math.min(1, loudness * 3) - this.#frame.energy) * 0.2;
    this.#frame.t = now;
    return this.#frame;
  }

  reset() {
    this.#node?.resetAll();
    this.#frame.visemes.fill(0);
    this.#frame.speaking = false;
  }

  stop() {
    this.#node?.stop();
    this.#node?.disconnect();
    this.#meter?.disconnect();
    this.#node = this.#meter = null;
  }
}
