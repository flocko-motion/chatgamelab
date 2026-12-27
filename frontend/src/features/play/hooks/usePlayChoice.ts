import { useState } from "react";
import { useSetTextPreference, type StartWishes, type TextChoice } from "@/api/hooks";
import type { Mode, PlayOptionsResp, Wish } from "@/api/types";
import { useAuth } from "@/providers/AuthProvider";
import { defaultChoice, panelView, pickedOffer, textView, wishesFor, type PlayChoice } from "../lib/playChoice";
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
 * remembers, and a change to them is remembered for the next game. The text
 * length and style are the player's preference: a change is kept on their
 * account at once, and goes with the start for a guest without one.
 */
export function usePlayChoice(options: PlayOptionsResp | undefined) {
  const [picked, setPicked] = useState<PlayChoice | null>(null);
  const [pushToTalk, setPushToTalk] = useState(() => remembered("pushToTalk") ?? false);
  const [text, setText] = useState<TextChoice>({});
  const { isAuthenticated } = useAuth();
  const { mutateAsync: keepText } = useSetTextPreference();
  const list = options?.offers ?? [];
  const choice = picked ?? defaultChoice(list, keptWish());
  const offer = pickedOffer(list, choice);
  const view = offer ? panelView(offer, choice.wish) : null;
  return {
    offers: list,
    offer,
    /** What the details offer now; null until the offers are known. */
    details: view,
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
    /** The text length and style; null until known. */
    text: options ? textView(options.text, text) : null,
    /** Rejects, with the choice as it was, when an account could not keep it. */
    pickText: async (change: TextChoice) => {
      setText((now) => ({ ...now, ...change }));
      if (!isAuthenticated) return;
      try {
        await keepText(change);
      } catch (error) {
        setText((now) => ({ ...now, ...Object.fromEntries(Object.keys(change).map((part) => [part, text[part as keyof TextChoice]])) }));
        throw error;
      }
    },
    /** Whether the text length and style are kept beyond this game. */
    keepsText: isAuthenticated,
    /** What a start sends: the half pressed and the choice. */
    wishes: (mode?: Mode): StartWishes => wishesFor(list, choice, text, mode),
  };
}

export type PlayChoiceState = ReturnType<typeof usePlayChoice>;
