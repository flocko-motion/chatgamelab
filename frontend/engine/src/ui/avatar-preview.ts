/**
 * Shows an uploaded head (an offset.ply) in the web app's game editor. A
 * bundle of its own, which the editor loads by URL.
 */
import { checkHead } from "../head-bundle.js";
import { ScriptedMouth } from "../scripted-mouth.js";
import { putUp, takeDown } from "./talking-head.js";

const FILES = new URL("./avatar/", import.meta.url);

export interface HeadPreview {
  /** Moves the lips for about three seconds as in speech, without a sound. */
  talk(): void;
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
