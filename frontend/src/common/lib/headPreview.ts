import { engineRoot } from "./engineRoot";

/** A head as it shows: it can move its lips for some seconds, silently. */
export interface HeadPreview {
  talk(): void;
  /** A square PNG of the head at rest. */
  picture(): Promise<Blob>;
  dispose(): void;
}

/** What the player's preview module offers. */
export interface HeadPreviewModule {
  /** Fills the place with the head. Rejects bytes that are no head with an error named NotAHead. */
  previewHead(place: HTMLElement, head: ArrayBuffer): Promise<HeadPreview>;
}

/** Loads the preview the player's bundle brings, from the server at run time. */
export function loadHeadPreview(): Promise<HeadPreviewModule> {
  const url = new URL("playback-engine/avatar-preview.js", engineRoot()).href;
  return import(/* @vite-ignore */ url) as Promise<HeadPreviewModule>;
}
