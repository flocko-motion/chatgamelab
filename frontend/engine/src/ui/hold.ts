/** Hears the platform's page hold the game (../hold.ts). */
import { heldBy } from "../hold.js";
import { hearPlatform, tellPlatform } from "./embed.js";

/** Calls `onHeld` as the page around the game holds it and lets it go. */
export function mountHold(onHeld: (held: boolean) => void): void {
  hearPlatform((message) => {
    const held = heldBy(message);
    if (held !== null) onHeld(held);
  });
  // The page says how it stands once the game can hear it: a form may be open already.
  tellPlatform({ type: "cgl-ready" });
}
