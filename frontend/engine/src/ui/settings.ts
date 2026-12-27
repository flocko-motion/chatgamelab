import { keepSpace } from "./talk.js";

/**
 * The game's Settings: a button in the game's bar that unfolds a small menu
 * of switches. It stays open while things are switched, and closes on a press
 * outside, Escape or another press of the button.
 */
export function mountSettings(button: HTMLButtonElement, menu: HTMLElement): void {
  const show = (open: boolean): void => {
    menu.hidden = !open;
    button.setAttribute("aria-expanded", String(open));
  };
  const within = (target: EventTarget | null): boolean =>
    target instanceof Node && (button.contains(target) || menu.contains(target));

  button.addEventListener("click", () => show(menu.hidden));
  document.addEventListener("pointerdown", (event) => {
    if (!within(event.target)) show(false);
  }, { capture: true });
  // A press on the web app around the game's frame only takes the focus away.
  // So does a list the menu's own select unfolds, in some browsers.
  window.addEventListener("blur", () => {
    if (!(document.activeElement instanceof HTMLSelectElement)) show(false);
  });
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || menu.hidden) return;
    if (within(document.activeElement)) button.focus();
    show(false);
  });
  keepSpace(button);
  keepSpace(menu);
  show(false);
}
