/**
 * The pictures switch in the header during play: it paints the session's
 * state and passes the player's press on; the engine decides.
 */
import { allows, switches, type PlaybackEngineState } from "../state.js";
import { text } from "../texts.js";

export class PicturesSwitch {
  constructor(
    private readonly button: HTMLButtonElement,
    onToggle: (on: boolean) => void,
  ) {
    button.addEventListener("click", () => onToggle(button.getAttribute("aria-pressed") !== "true"));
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
    button.setAttribute("aria-pressed", String(on));
    button.disabled = !on && !allows(state, "images");
    button.title = text(button.disabled ? "picture.unavailable" : on ? "picture.stop" : "picture.again");
    // The label goes at a phone's width, so the button names itself.
    button.setAttribute("aria-label", button.title);
  }
}
