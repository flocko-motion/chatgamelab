import { Loader, VisuallyHidden } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { useHeadPreview } from "@/common/hooks/useHeadPreview";
import classes from "./HeadPreview.module.css";

/**
 * HeadPreview - a talking head as it moves, in a square frame
 *
 * USE WHEN:
 * - Showing one of the site's heads, or a file to become one; it fills the
 *   width its container gives it
 *
 * @example
 * <HeadPreview preview={useHeadPreview(head)} />
 */
export function HeadPreview({ preview }: { preview: ReturnType<typeof useHeadPreview> }) {
  const { t } = useTranslation("common");
  const { setPlace, state } = preview;
  return (
    <div className={classes.frame} hidden={state === "refused" || state === "unavailable"}>
      <div ref={setPlace} className={classes.place} role="img" aria-label={t("games.head.previewAlt")} />
      {state === "loading" && (
        <div className={classes.loading} role="status">
          <Loader size="sm" />
          <VisuallyHidden>{t("games.head.loading")}</VisuallyHidden>
        </div>
      )}
    </div>
  );
}
