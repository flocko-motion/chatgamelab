import { useState } from "react";
import type { StartWishes } from "@/api/hooks";
import type { Mode, PlayOffer, Wish } from "@/api/types";
import { defaultChoice, hasDetails, panelView, pickedOffer, wishesFor, type PlayChoice } from "../lib/playChoice";
import { remember, remembered } from "../lib/remembered";

/** What this browser remembers as a wish: sound, where a choice was made. */
function keptWish(): Wish {
  const sound = remembered("sound");
  return sound === undefined ? {} : { sound };
}

/**
 * What the player picks before a new game, from the keys that can pay: the
 * defaults until they adjust the details. The key, tier and pictures hold
 * for this start only; sound and push-to-talk start from what this browser
 * remembers, and a change to them is remembered for the next game.
 */
export function usePlayChoice(offers: readonly PlayOffer[] | undefined) {
  const [picked, setPicked] = useState<PlayChoice | null>(null);
  const [pushToTalk, setPushToTalk] = useState(() => remembered("pushToTalk") ?? false);
  const list = offers ?? [];
  const choice = picked ?? defaultChoice(list, keptWish());
  const offer = pickedOffer(list, choice);
  const view = offer ? panelView(offer, choice.wish) : null;
  return {
    offers: list,
    offer,
    /** What the details offer now; null where nothing is left to choose. */
    details: view && hasDetails(list, choice) ? view : null,
    /** The halves the key runs, live first: two buttons where there are two. */
    halves: view?.halves ?? [],
    /** Another key starts from its own default, with what this browser remembers. */
    pickKey: (id: string) => setPicked({ offer: id, wish: keptWish() }),
    wish: (change: Partial<Wish>) => {
      if (change.sound !== undefined) remember("sound", change.sound);
      setPicked({ ...choice, wish: { ...choice.wish, ...change } });
    },
    /** Push-to-talk in a live conversation: the playback-engine reads it from this browser. */
    pushToTalk,
    setPushToTalk: (on: boolean) => {
      remember("pushToTalk", on);
      setPushToTalk(on);
    },
    /** What a start sends: the half pressed and the choice. */
    wishes: (mode?: Mode): StartWishes => wishesFor(list, choice, mode),
  };
}

export type PlayChoiceState = ReturnType<typeof usePlayChoice>;
