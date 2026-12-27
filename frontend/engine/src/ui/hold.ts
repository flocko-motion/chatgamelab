/**
 * Hears the platform's page hold the game (../hold.ts). Only a parent on the
 * page's own origin is heard; another website cannot hold a game it frames.
 */
import { heldBy } from "../hold.js";
import { tellPlatform } from "./embed.js";

/** Calls `onHeld` as the page around the game holds it and lets it go. */
export function mountHold(onHeld: (held: boolean) => void): void {
  window.addEventListener("message", (event) => {
    if (window.parent === window || event.source !== window.parent || event.origin !== window.location.origin) return;
    const held = heldBy(event.data);
    if (held !== null) onHeld(held);
  });
  // The page says how it stands once the game can hear it: a form may be open already.
  tellPlatform({ type: "cgl-ready" });
}
