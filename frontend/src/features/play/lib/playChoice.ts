import type { StartWishes, TextChoice } from "@/api/hooks";
import type { HalfOption, Mode, PlayOffer, PlayOptionsResp, TextLength, TextStyle, Tier, TierOption, Wish } from "@/api/types";

/**
 * What the player picked in the start panel's details: the key that pays,
 * by its offer's ID, and a wish holding only what differs from that key's
 * default. The key, tier and pictures hold for one game; sound starts from
 * what this browser remembers (`remembered.ts`).
 */
export interface PlayChoice {
  readonly offer: string;
  readonly wish: Wish;
}

/** The default: the first key that can pay, at its default, with what this browser remembers. */
export function defaultChoice(offers: readonly PlayOffer[], kept: Wish = {}): PlayChoice {
  return { offer: offers[0]?.option.offer ?? "", wish: kept };
}

/** The key picked, or the default where it is gone. */
export function pickedOffer(offers: readonly PlayOffer[], choice: PlayChoice): PlayOffer | undefined {
  return offers.find((o) => o.option.offer === choice.offer) ?? offers[0];
}

/** What the panel offers for a key and a choice: the tier, and what is on and may be switched. */
export interface PanelView {
  readonly tier: Tier;
  readonly tiers: readonly TierOption[];
  /** Whether pictures may be switched at the tier, and whether they are on. */
  readonly imagesAllowed: boolean;
  readonly images: boolean;
  /** Whether replies in turns may be read aloud at the tier, and whether they are. */
  readonly soundAllowed: boolean;
  readonly sound: boolean;
  /** Whether the key runs a live conversation, where push-to-talk is a choice. */
  readonly pushToTalkAllowed: boolean;
  /** The halves the key runs, live first: two buttons where there are two. */
  readonly halves: readonly HalfOption[];
}

export function panelView(offer: PlayOffer, wish: Wish): PanelView {
  const { option } = offer;
  const tier = wish.tier ?? option.default.tier;
  const allowed = option.tiers.find((t) => t.tier === tier)?.toggles;
  const imagesAllowed = !!allowed?.images;
  // Sound is whether replies are read aloud: a game in turns only, as talking live always speaks.
  const soundAllowed = !!allowed?.["audio-out"] && option.halves.some((half) => half.mode === "rounds");
  // Another tier brings every toggle it allows, as the default brings its own.
  const base = tier === option.default.tier ? option.default.toggles : allowed;
  return {
    tier,
    tiers: option.tiers,
    imagesAllowed,
    images: imagesAllowed && (wish.images ?? !!base?.images),
    soundAllowed,
    sound: soundAllowed && (wish.sound ?? !!base?.["audio-out"]),
    pushToTalkAllowed: option.halves.some((half) => half.mode === "live"),
    halves: option.halves,
  };
}

/** The text length and style the panel shows: the player's choice, "" for none, and what holds then. */
export interface TextView {
  readonly length: TextLength | "";
  readonly style: TextStyle | "";
  readonly fallback: { readonly length: TextLength; readonly style: TextStyle };
}

export function textView(text: PlayOptionsResp["text"], changed: TextChoice): TextView {
  return {
    length: changed.length ?? text.own.length ?? "",
    style: changed.style ?? text.own.style ?? "",
    fallback: { length: text.default.length ?? "normal", style: text.default.style ?? "normal" },
  };
}

/** What a start sends for the choice, in a half where the genre has one; with the text as changed; nothing to pick sends only those. */
export function wishesFor(offers: readonly PlayOffer[], choice: PlayChoice, text: TextChoice, mode?: Mode): StartWishes {
  const half = { ...(mode ? { mode } : {}), ...(Object.keys(text).length > 0 ? { text } : {}) };
  return offers.length > 0 ? { ...half, offer: choice.offer, wish: choice.wish } : half;
}
