/**
 * Puts up a talking head by avatarz and takes it down again; the player and
 * the editor's preview share it. Its files lie together in avatar/ beside the
 * page's scripts.
 */
import { bundleHead } from "../head-bundle.js";

/** avatarz's mouth; `limit` eases every channel towards where it should be, last of all on each frame. */
interface Mouth {
  limit(channels: Record<string, number>, seconds: number): void;
}

/** What moves avatarz's face and neck, called on every frame. */
interface Life {
  mouth: Mouth;
  /** Every channel of the face, 0 to 1. */
  weights: Record<string, number>;
  frame(...now: never[]): void;
  /** Each neck bone's turn, in radians. */
  neckPose(bones: string[]): Record<string, [number, number, number]>;
}

/** The part of avatarz used here. */
export interface Head {
  setState(state: "idle" | "listening" | "speaking"): void;
  dispose(): void;
  /** Not avatarz's public interface. */
  renderer: { life: Life };
}

/** The voice, and what reads the lips off it. */
export interface HeadOptions {
  context: BaseAudioContext;
  source: AudioNode;
  /** avatarz asks it for the mouth's shape on every frame. */
  extractor: object;
  onFrame: (frame: { speaking: boolean }) => void;
  /** How long the sound waits for the lips, in seconds; by default as long as the extractor takes. */
  delay?: number;
  /** Whether the face takes its mood from the sound; by default it does. */
  autoEmotion?: boolean;
}

interface Avatarz {
  createTalkingHead(
    options: HeadOptions & { avatarUrl: string; canvas: HTMLCanvasElement; renderer: "splat" },
  ): Promise<Head>;
}

/**
 * Puts a head up in a place that is laid out: the renderer measures it.
 * Rejects if it cannot be shown, and leaves the place empty.
 *
 * @param files where avatar/ is.
 * @param head the head's offset.ply.
 */
export async function putUp(files: URL, place: HTMLElement, head: ArrayBuffer, options: HeadOptions): Promise<Head> {
  const avatarUrl = await bundleURL(files, head);
  const canvas = document.createElement("canvas");
  place.replaceChildren(canvas);
  try {
    const { createTalkingHead } = (await import(new URL("avatarz.js", files).href)) as Avatarz;
    const shown = await createTalkingHead({ ...options, avatarUrl, canvas, renderer: "splat" });
    shown.renderer.life.mouth.limit = eased();
    return shown;
  } catch (thrown) {
    takeDown(null, place);
    throw thrown;
  }
}

/** Takes a head down, or what is left of one that failed, and empties its place. */
export function takeDown(head: Head | null, place: HTMLElement): void {
  const drawn = [...place.querySelectorAll("canvas")];
  head?.dispose();
  // The splat renderer fails to free its canvas (an error in the console), so
  // the graphics card is freed here, once it has stopped drawing.
  setTimeout(() => {
    for (const canvas of drawn) canvas.getContext("webgl2")?.getExtension("WEBGL_lose_context")?.loseContext();
  }, 1000);
  place.replaceChildren();
}

/** The bytes of a file; throws if it is not there. */
async function load(url: URL): Promise<ArrayBuffer> {
  const answer = await fetch(url);
  if (!answer.ok) throw new Error(`${url.pathname}: ${answer.status}`);
  return answer.arrayBuffer();
}

/**
 * The address of a head bundled with the rig. A data URL, as the renderer
 * takes only an address with a name ending in .zip, which a blob's cannot have.
 */
async function bundleURL(files: URL, head: ArrayBuffer): Promise<string> {
  const rig = await load(new URL("rig.zip", files));
  const bundle = bundleHead(new Uint8Array(rig), new Uint8Array(head));
  const encoded = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(new Blob([bundle]));
  });
  return `data:application/zip;name=/head.zip;base64${encoded.slice(encoded.indexOf(","))}`;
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
