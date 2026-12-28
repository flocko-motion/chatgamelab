/**
 * Shows a head (an offset.ply) in the web app, for the admin who uploads it and
 * in the game editor. A bundle of its own, which the web app loads by URL.
 */
import { checkHead } from "../head-bundle.js";
import { ScriptedMouth } from "../scripted-mouth.js";
import { putUp, takeDown, type Head } from "./talking-head.js";

const FILES = new URL("./avatar/", import.meta.url);

export interface HeadPreview {
  /** Moves the lips for about three seconds as in speech, without a sound. */
  talk(): void;
  /** A square picture of the head, looking straight ahead at rest: a PNG, see-through around it. */
  picture(): Promise<Blob>;
  /** Takes the head down and frees the graphics card. */
  dispose(): void;
}

/**
 * Shows a head in a place, filling it. Rejects with NotAHead for bytes that
 * are no head, before anything is loaded, and with another error if the
 * preview cannot run; the place is then left as it was.
 */
export async function previewHead(place: HTMLElement, head: ArrayBuffer): Promise<HeadPreview> {
  checkHead(new Uint8Array(head));
  const layer = document.createElement("div");
  layer.style.cssText = "position: relative; width: 100%; height: 100%;";
  place.append(layer);
  // avatarz wants a sound to listen to. This context makes none, so it needs
  // no touch to start and no closing.
  const context = new OfflineAudioContext(1, 1, 44100);
  const mouth = new ScriptedMouth();
  let talking = false;
  try {
    const shown = await putUp(FILES, layer, head, {
      context,
      source: context.createGain(),
      extractor: mouth,
      delay: 0,
      autoEmotion: false,
      onFrame: ({ speaking }) => {
        if (speaking === talking) return;
        talking = speaking;
        shown.setState(speaking ? "speaking" : "idle");
      },
    });
    let up = true;
    return {
      talk: () => mouth.talk(),
      picture: () => portrait(shown, layer),
      dispose: () => {
        if (!up) return;
        up = false;
        takeDown(shown, layer);
        layer.remove();
      },
    };
  } catch (thrown) {
    layer.remove();
    throw thrown;
  }
}

/** A picture's width and height, in pixels. */
const PICTURE = 256;

/** Holds the head still, face relaxed, takes its picture and lets it go on. */
async function portrait(head: Head, layer: HTMLElement): Promise<Blob> {
  const { life } = head.renderer;
  const { frame, neckPose } = life;
  life.frame = () => {};
  life.neckPose = (bones) => Object.fromEntries(bones.map((bone) => [bone, [0, 0, 0]]));
  for (const channel of Object.keys(life.weights)) life.weights[channel] = 0;
  try {
    await wait(500); // until it shows
    for (let tries = 0; tries < 10; tries++) {
      const picture = await afterDrawing(() => copyOf(layer));
      if (picture) return await pngOf(picture);
    }
    throw new Error("the head could not be pictured");
  } finally {
    life.frame = frame;
    life.neckPose = neckPose;
  }
}

const wait = (ms: number) => new Promise((done) => setTimeout(done, ms));

/**
 * Runs `read` right after the head was drawn. A WebGL canvas can only be read
 * in the frame it is drawn in; from between two frames, where the head's own
 * drawing is already in line for the next, this comes after it.
 */
async function afterDrawing<T>(read: () => T): Promise<T> {
  await wait(0);
  return new Promise((resolve, reject) =>
    requestAnimationFrame(() => {
      try {
        resolve(read());
      } catch (thrown) {
        reject(thrown);
      }
    }),
  );
}

/** The middle of what the layer shows; null while nothing is drawn. */
function copyOf(layer: HTMLElement): HTMLCanvasElement | null {
  const drawn = [...layer.querySelectorAll("canvas")].find((canvas) => canvas.style.display !== "none");
  if (!drawn) return null;
  const side = Math.min(drawn.width, drawn.height);
  const copy = document.createElement("canvas");
  copy.width = copy.height = PICTURE;
  const to = copy.getContext("2d")!;
  to.imageSmoothingQuality = "high";
  to.drawImage(drawn, (drawn.width - side) / 2, (drawn.height - side) / 2, side, side, 0, 0, PICTURE, PICTURE);
  const middle = to.getImageData(PICTURE / 2, PICTURE / 2, 1, 1).data;
  return middle[3] === 0 ? null : copy;
}

function pngOf(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("no picture"))), "image/png"),
  );
}
