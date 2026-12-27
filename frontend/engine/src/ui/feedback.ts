/**
 * The feedback button of an embedded game, where its host switches it on
 * (`data-feedback="on"`) and a form applies to the session. The form is the
 * web app's own page, loaded into a layer over the game when it is asked for;
 * reopening it shows what was saved.
 */
import type { SessionRef } from "../client.js";
import { text } from "../texts.js";

export interface FeedbackElements {
  button: HTMLButtonElement;
  layer: HTMLElement;
  close: HTMLButtonElement;
}

/**
 * Shows the button once the session has a form. `language` is asked for as
 * the form opens; `onOpen` hears the form lie over the game and go.
 */
export async function mountFeedback(
  { button, layer, close }: FeedbackElements,
  session: SessionRef,
  language: () => string,
  onOpen: (open: boolean) => void,
): Promise<void> {
  try {
    const { data } = await session.client.getApiSessionsIdFeedback(session.id);
    if (!data.form) return;
  } catch {
    // No answer, as from the engine's own server: a game without feedback.
    return;
  }

  let frame: HTMLIFrameElement | null = null;
  button.addEventListener("click", () => {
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
  });
  close.addEventListener("click", () => {
    frame?.remove();
    frame = null;
    layer.hidden = true;
    onOpen(false);
    button.focus();
  });
  button.hidden = false;
}
