import { useEffect, useState } from "react";
import { loadHeadPreview, type HeadPreview, type HeadPreviewModule } from "../lib/headPreview";

/** refused: the bytes are no head. unavailable: no preview can be shown here, which says nothing about the bytes. */
type Outcome = { state: "ready"; preview: HeadPreview } | { state: "refused" } | { state: "unavailable" };

/**
 * Shows a head in the element that gets the ref `setPlace`, as long as both
 * are there. Each head has an element of its own inside the place, so one
 * still loading never draws over the next.
 */
export function useHeadPreview(head: ArrayBuffer | null) {
  const [place, setPlace] = useState<HTMLElement | null>(null);
  const [shown, setShown] = useState<{ head: ArrayBuffer; outcome: Outcome } | null>(null);

  useEffect(() => {
    if (!place || !head) return;
    let left = false;
    let preview: HeadPreview | null = null;
    const stage = document.createElement("div");
    stage.style.height = "100%";
    place.append(stage);
    const say = (outcome: Outcome) => {
      if (!left) setShown({ head, outcome });
    };

    const show = async () => {
      let loaded: HeadPreviewModule;
      try {
        loaded = await loadHeadPreview();
      } catch {
        return say({ state: "unavailable" });
      }
      if (left) return;
      try {
        // A copy: the preview may keep or transfer what it gets.
        const made = await loaded.previewHead(stage, head.slice(0));
        if (left) return made.dispose();
        preview = made;
        say({ state: "ready", preview });
      } catch (error) {
        say({ state: error instanceof Error && error.name === "NotAHead" ? "refused" : "unavailable" });
      }
    };
    void show();

    return () => {
      left = true;
      preview?.dispose();
      stage.remove();
      setShown(null);
    };
  }, [place, head]);

  const outcome = shown?.head === head ? shown?.outcome : undefined;
  return {
    setPlace,
    state: outcome?.state ?? "loading",
    talk: () => {
      if (outcome?.state === "ready") outcome.preview.talk();
    },
    /** A picture of the head, once it shows. */
    picture: async () => {
      if (outcome?.state !== "ready") throw new Error("no head shows");
      return outcome.preview.picture();
    },
  };
}
