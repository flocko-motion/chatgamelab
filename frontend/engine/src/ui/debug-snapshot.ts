/**
 * The Problems tab's debug snapshot (debug-snapshot.ts): the button, the
 * consent with its two answers, and what came of it. A page without clipboard
 * access shows the text instead, selected, to copy by hand.
 */
import type { SessionRef } from "../client.js";
import { debugInfo } from "../debug-info.js";
import { copyText, handOver, STORE_MS } from "../debug-snapshot.js";
import type { PlaybackEngineState } from "../state.js";
import { text, type TextKey } from "../texts.js";

export class DebugSnapshot {
  readonly #open = button("snapshot-button");
  readonly #consent = document.createElement("div");
  readonly #consentText = document.createElement("p");
  readonly #agree = button("snapshot-button");
  readonly #decline = button("snapshot-button");
  readonly #said = document.createElement("p");
  readonly #byHand = document.createElement("textarea");
  #version: string | undefined;
  #outcome: TextKey | null = null;

  constructor(
    root: HTMLElement,
    private readonly session: SessionRef,
    private readonly state: () => PlaybackEngineState,
    /** The address of the site's privacy policy, where it has one. */
    private readonly privacyURL: () => string | undefined,
  ) {
    void session.client.getApiVersion().then((answer) => {
      this.#version = answer.data.version;
    }).catch(() => {});

    const answers = document.createElement("div");
    answers.className = "snapshot-answers";
    answers.append(this.#agree, this.#decline);
    this.#consent.className = "snapshot-consent";
    this.#consent.hidden = true;
    this.#consent.append(this.#consentText, answers);
    this.#said.className = "snapshot-said";
    this.#said.id = "snapshot-said";
    this.#said.setAttribute("role", "status");
    this.#byHand.className = "debug-text";
    this.#byHand.setAttribute("aria-labelledby", this.#said.id);
    this.#byHand.rows = 8;
    this.#byHand.readOnly = true;
    this.#byHand.hidden = true;
    root.append(this.#open, this.#consent, this.#said, this.#byHand);

    this.#open.addEventListener("click", () => this.#ask(this.#consent.hidden));
    this.#agree.addEventListener("click", () => void this.#handOver(true));
    this.#decline.addEventListener("click", () => void this.#handOver(false));
    this.relabel();
  }

  relabel(): void {
    this.#open.textContent = text("insights.snapshotCreate");
    this.#agree.textContent = text("insights.snapshotAgree");
    this.#decline.textContent = text("insights.snapshotDecline");
    this.#said.textContent = this.#outcome ? text(this.#outcome) : "";
    this.#consentText.replaceChildren(text("insights.snapshotConsent"), ...this.#privacyPolicy());
  }

  /** Shows the consent afresh, or puts it away. */
  #ask(shown: boolean): void {
    this.#outcome = null;
    this.#byHand.hidden = true;
    this.relabel();
    this.#consent.hidden = !shown;
    this.#open.setAttribute("aria-expanded", String(shown));
  }

  async #handOver(agreed: boolean): Promise<void> {
    this.#busy(true);
    const { client, id } = this.session;
    const handed = await handOver(
      agreed
        ? async () => (await client.putApiSessionsIdSnapshot(id, { signal: AbortSignal.timeout(STORE_MS) })).data.id
        : null,
      (snapshot) => this.#describe(snapshot),
      (words) => copyText(words, navigator.clipboard),
    );
    this.#busy(false);
    this.#ask(false);
    if (handed.copied) {
      this.#outcome = handed.stored ? "insights.snapshotCreated" : "insights.snapshotNone";
    } else {
      this.#outcome = handed.stored ? "insights.snapshotCreatedByHand" : "insights.snapshotNoneByHand";
      this.#byHand.value = handed.text;
      this.#byHand.hidden = false;
      this.#byHand.select();
    }
    this.relabel();
  }

  #busy(waiting: boolean): void {
    for (const each of [this.#open, this.#agree, this.#decline]) each.disabled = waiting;
    this.#said.textContent = waiting ? text("insights.loading") : "";
  }

  #describe(snapshot: string | null): string {
    return debugInfo(this.state(), {
      snapshot,
      version: this.#version,
      browser: navigator.userAgent,
      view: `${innerWidth}×${innerHeight} of ${screen.width}×${screen.height}`,
      now: new Date(),
    });
  }

  /** Where the site's privacy policy is, its address as a link; nothing where it has none. */
  #privacyPolicy(): (string | HTMLElement)[] {
    const address = this.privacyURL();
    if (!address || !/^https?:\/\//i.test(address)) return [];
    const link = document.createElement("a");
    link.href = address;
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    link.textContent = address;
    const [before = "", after = ""] = text("insights.snapshotPrivacy").split("{{url}}");
    return [` ${before}`, link, after];
  }
}

function button(className: string): HTMLButtonElement {
  const element = document.createElement("button");
  element.type = "button";
  element.className = className;
  return element;
}
