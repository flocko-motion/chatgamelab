import type { StartWishes } from "@/api/hooks";
import type { HalfOption, Mode, PlayOffer, Tier, TierOption, Wish } from "@/api/types";

/**
 * What the player picked in the start panel's details: the key that pays,
 * by its offer's ID, and a wish holding only what they changed from that
 * key's default. It holds for one game: every new game starts from the
 * defaults again.
 */
export interface PlayChoice {
  readonly offer: string;
  readonly wish: Wish;
}

/** The toggles sound stands for: every audio toggle. */
const SOUND = ["audio-out", "audio-in", "audio-live"] as const;

/** The default: the first key that can pay, at its default. */
export function defaultChoice(offers: readonly PlayOffer[]): PlayChoice {
  return { offer: offers[0]?.option.offer ?? "", wish: {} };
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
  readonly soundAllowed: boolean;
  readonly sound: boolean;
  /** The halves the key runs, live first: two buttons where there are two. */
  readonly halves: readonly HalfOption[];
  /**
   * Whether sound stays on whatever is picked, in some half (as talking live)
   * or in every one, when there is nothing to switch.
   */
  readonly soundNeeded: "never" | "some" | "always";
}

export function panelView(offer: PlayOffer, wish: Wish): PanelView {
  const { option } = offer;
  const tier = wish.tier ?? option.default.tier;
  const allowed = option.tiers.find((t) => t.tier === tier)?.toggles;
  const imagesAllowed = !!allowed?.images;
  const soundAllowed = SOUND.some((toggle) => allowed?.[toggle]);
  // Another tier brings every toggle it allows, as the default brings its own.
  const base = tier === option.default.tier ? option.default.toggles : allowed;
  const soundByDefault = SOUND.some((toggle) => base?.[toggle]);
  const needing = option.halves.filter((half) => half.needs.some((need) => (SOUND as readonly string[]).includes(need)));
  const soundNeeded = needing.length === 0 ? "never" : needing.length === option.halves.length ? "always" : "some";
  return {
    tier,
    tiers: option.tiers,
    imagesAllowed,
    images: imagesAllowed && (wish.images ?? !!base?.images),
    soundAllowed: soundAllowed && soundNeeded !== "always",
    sound: soundAllowed && (soundNeeded === "always" || (wish.sound ?? soundByDefault)),
    halves: option.halves,
    soundNeeded,
  };
}

/**
 * Whether the details have anything to offer: more than one key, more than
 * one tier, or pictures or sound to switch. Without, only Play remains.
 */
export function hasDetails(offers: readonly PlayOffer[], choice: PlayChoice): boolean {
  const offer = pickedOffer(offers, choice);
  if (!offer) return false;
  if (offers.length > 1 || offer.option.tiers.length > 1) return true;
  const view = panelView(offer, choice.wish);
  return view.imagesAllowed || view.soundAllowed;
}

/** What a start sends for the choice, in a half where the genre has one; nothing to pick sends only the half. */
export function wishesFor(offers: readonly PlayOffer[], choice: PlayChoice, mode?: Mode): StartWishes {
  const half = mode ? { mode } : {};
  return offers.length > 0 ? { ...half, offer: choice.offer, wish: choice.wish } : half;
}
