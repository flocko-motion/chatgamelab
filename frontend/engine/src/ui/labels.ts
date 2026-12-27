/**
 * The words of the page's own markup, said in the current language: index.html
 * holds only the elements, and this gives them their words. Words a part of
 * the page keeps current itself, such as the notice or the talk button's, are
 * set here for the start and kept by that part after.
 */
import { filled, text, type TextKey } from "../texts.js";

/** Where a text goes: an element's words, its aria-label, its aria-label and tooltip, or an input's placeholder. */
type Place = "text" | "aria" | "ariaAndTitle" | "placeholder";

const LABELS: readonly (readonly [selector: string, place: Place, key: TextKey])[] = [
  ["#back", "ariaAndTitle", "screen.back"],
  ["#settings", "ariaAndTitle", "screen.settings"],
  ["#settings .tool-label", "text", "screen.settings"],
  ["#pictures .menu-label", "text", "screen.pictures"],
  ["#text-length-row .menu-label", "text", "telling.length"],
  ["#text-style-row .menu-label", "text", "telling.style"],
  ["#theme-row .menu-label", "text", "screen.theme"],
  ["#edit-game", "ariaAndTitle", "screen.editGame"],
  ["#edit-game .tool-label", "text", "screen.editGame"],
  ["#view-game", "ariaAndTitle", "screen.viewGame"],
  ["#view-game .tool-label", "text", "screen.viewGame"],
  ["#bar-feedback", "ariaAndTitle", "screen.feedback"],
  ["#bar-feedback .tool-label", "text", "screen.feedback"],
  ["#notice-text", "text", "status.connecting"],
  ["#talk", "ariaAndTitle", "talk.pauseAction"],
  ["#typed", "placeholder", "screen.input"],
  ["#send", "ariaAndTitle", "screen.send"],
  ["#feedback", "ariaAndTitle", "screen.feedback"],
  ["#feedback .bar-label", "text", "screen.feedback"],
  ["#feedback-close", "ariaAndTitle", "screen.closeFeedback"],
  ["#split", "aria", "screen.resizePanels"],
  [".insights-graph .pane-head h2", "text", "screen.pipeline"],
  ["#insights-split", "aria", "screen.resizeInsights"],
];

/** Says the markup's words in the current language; an element the page lacks is passed over. */
export function labelPage(root: ParentNode = document): void {
  for (const [selector, place, key] of LABELS) {
    const element = root.querySelector<HTMLElement>(selector);
    if (!element) continue;
    const words = text(key);
    switch (place) {
      case "text":
        element.textContent = words;
        break;
      case "aria":
        element.setAttribute("aria-label", words);
        break;
      case "ariaAndTitle":
        element.setAttribute("aria-label", words);
        element.title = words;
        break;
      case "placeholder":
        element.setAttribute("placeholder", words);
        break;
    }
  }
}

/**
 * What the browser tab says: the game's title once the page knows it,
 * otherwise the site's name in the current language, and nothing until
 * either is known.
 */
export function pageTitle(game: string | undefined, siteName: string | undefined): string {
  if (game) return game;
  return siteName ? filled("screen.title", { siteName }) : "";
}
