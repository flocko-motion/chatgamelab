/**
 * The game's feedback button, shown where a form applies to the session.
 * Where it sits and what opens the form is ../embed.ts's decision. The web
 * app runs the form itself; elsewhere the form is the web app's own page,
 * loaded into a layer over the game when it is asked for, and reopening it
 * shows what was saved.
 */
import type { SessionRef } from "../client.js";
import { text } from "../texts.js";
import { keepSpace } from "./talk.js";

/** Shows the button once the session has a form; `open` opens it. */
export async function mountFeedback(button: HTMLButtonElement, session: SessionRef, open: () => void): Promise<void> {
  try {
    const { data } = await session.client.getApiSessionsIdFeedback(session.id);
    if (!data.form) return;
  } catch {
    // No answer, as from the engine's own server: a game without feedback.
    return;
  }
  button.addEventListener("click", open);
  keepSpace(button);
  button.hidden = false;
}

export interface FeedbackLayer {
  /** What opens the form, and has the focus again once it is gone. */
  button: HTMLButtonElement;
  layer: HTMLElement;
  close: HTMLButtonElement;
}

/**
 * The form in a layer over the game; returns what opens it. `language` is
 * asked for as it opens; `onOpen` hears it lie over the game and go.
 */
export function feedbackLayer(
  { button, layer, close }: FeedbackLayer,
  session: SessionRef,
  language: () => string,
  onOpen: (open: boolean) => void,
): () => void {
  let frame: HTMLIFrameElement | null = null;
  close.addEventListener("click", () => {
    frame?.remove();
    frame = null;
    layer.hidden = true;
    onOpen(false);
    button.focus();
  });
  return () => {
    if (frame) return;
    frame = document.createElement("iframe");
    const page = new URL(`/sessions/${encodeURIComponent(session.id)}/feedback`, window.location.origin);
    page.searchParams.set("lang", language());
    frame.src = page.toString();
    frame.title = text("screen.feedback");
    layer.append(frame);
    layer.hidden = false;
    close.focus();
    onOpen(true);
  };
}
