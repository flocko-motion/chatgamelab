/**
 * The playback-engine embedded on another website (#340): it shows the plain
 * game, with nothing of the platform around it and no Insights, laid out by
 * the room its frame gives it (ui/embed.css). It applies the host's CSS,
 * which lands after the page's own styles; the page's
 * Content-Security-Policy keeps what that CSS loads to the platform, the
 * stylesheet's site and a verified page's. The contract a host styles
 * against is docs/embedding.md.
 */
import { handedCSS, stylesheetURL, type Framing } from "../embed.js";

/** What frames the page: the platform does on the page's own origin, another website on its own. */
export function framing(): Framing {
  if (window.parent === window) return "none";
  try {
    return window.parent.location.origin === window.location.origin ? "platform" : "website";
  } catch {
    // reading a cross-origin parent's address throws
    return "website";
  }
}

/**
 * The document that takes the whole screen for the game: the platform's own
 * around it, so what opens there over the game is seen too, else the page's.
 */
export function screenDocument(): Document {
  return framing() === "platform" ? window.parent.document : document;
}

/**
 * Tells the web app around the page what it cannot see, on its own origin
 * only: `cgl-picture`, whether an enlarged picture wants the whole screen,
 * `cgl-leave`, that the player leaves the game, `cgl-feedback`, that the
 * player asks for the feedback form, `cgl-game`, for the game in the editor,
 * `cgl-speaking`, whether the narrator is speaking (../speaking.ts), and
 * `cgl-ready`, that the page hears it (./hold.ts). Its side is
 * features/play/hooks: useGameFrame.ts and useTellGame.ts.
 */
export function tellPlatform(
  message:
    | { type: "cgl-picture"; open: boolean }
    | { type: "cgl-speaking"; speaking: boolean }
    | { type: "cgl-leave" | "cgl-feedback" | "cgl-game" | "cgl-ready" },
): void {
  if (framing() !== "platform") return;
  window.parent.postMessage(message, window.location.origin);
}

/**
 * Hears what the platform's page says. Only a parent on the page's own origin
 * is heard; another website has no say over a game it frames.
 */
export function hearPlatform(onMessage: (data: unknown) => void): void {
  window.addEventListener("message", (event) => {
    if (window.parent === window || event.source !== window.parent || event.origin !== window.location.origin) return;
    onMessage(event.data);
  });
}

/** Sets the page up for a host website, if one frames it, and applies the host's stylesheet. */
export function mountEmbed(params: URLSearchParams): void {
  const sheet = stylesheetURL(params);
  if (sheet) {
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = sheet;
    document.head.append(link);
  }
  if (framing() !== "website") return;
  document.body.dataset["embedded"] = "";
  listenForCSS();
  // The loader hands its CSS over once the page says it is ready.
  window.parent.postMessage({ type: "cgl-ready" }, "*");
}

/**
 * Takes CSS the host page posts, replacing what it posted before. Only the
 * parent frame is heard; who may be the parent is the page's
 * frame-ancestors.
 */
function listenForCSS(): void {
  let block: HTMLStyleElement | null = null;
  window.addEventListener("message", (event) => {
    if (event.source !== window.parent) return;
    const css = handedCSS(event.data);
    if (css === null) return;
    block ??= document.head.appendChild(document.createElement("style"));
    block.dataset["host"] = "";
    block.textContent = css;
  });
}
