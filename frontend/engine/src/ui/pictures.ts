/**
 * The pictures switch in the game's Settings during play: it paints the
 * session's state and passes the player's press on; the engine decides.
 */
import { allows, switches, type PlaybackEngineState } from "../state.js";
import { text } from "../texts.js";

export class PicturesSwitch {
  constructor(
    private readonly button: HTMLButtonElement,
    onToggle: (on: boolean) => void,
  ) {
    button.addEventListener("click", () => onToggle(button.getAttribute("aria-checked") !== "true"));
  }

  /**
   * On while the session has pictures on; it may go back on only where the
   * offer allows. Shown only where a block of the wiring makes pictures.
   */
  render(state: PlaybackEngineState): void {
    const button = this.button;
    const settled = state.settled;
    button.hidden = !settled || !switches(state, "images");
    if (!settled) return;
    const on = settled.choice.toggles.images;
    button.setAttribute("aria-checked", String(on));
    button.disabled = !on && !allows(state, "images");
    button.title = button.disabled ? text("picture.unavailable") : "";
  }
}
