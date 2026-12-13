import { useState } from "react";
import type { StartWishes } from "@/api/hooks";
import type { Mode, PlayOffer, Wish } from "@/api/types";
import { defaultChoice, hasDetails, panelView, pickedOffer, wishesFor, type PlayChoice } from "../lib/playChoice";

/**
 * What the player picks before a new game, from the keys that can pay: the
 * defaults until they adjust the details. Held for this start only, so the
 * next game starts from the defaults again.
 */
export function usePlayChoice(offers: readonly PlayOffer[] | undefined) {
  const [picked, setPicked] = useState<PlayChoice | null>(null);
  const list = offers ?? [];
  const choice = picked ?? defaultChoice(list);
  const offer = pickedOffer(list, choice);
  const view = offer ? panelView(offer, choice.wish) : null;
  return {
    offers: list,
    offer,
    /** What the details offer now; null where nothing is left to choose. */
    details: view && hasDetails(list, choice) ? view : null,
    /** The halves the key runs, live first: two buttons where there are two. */
    halves: view?.halves ?? [],
    /** Another key starts from its own default. */
    pickKey: (id: string) => setPicked({ offer: id, wish: {} }),
    wish: (change: Partial<Wish>) => setPicked({ ...choice, wish: { ...choice.wish, ...change } }),
    /** What a start sends: the half pressed and the choice. */
    wishes: (mode?: Mode): StartWishes => wishesFor(list, choice, mode),
  };
}

export type PlayChoiceState = ReturnType<typeof usePlayChoice>;
