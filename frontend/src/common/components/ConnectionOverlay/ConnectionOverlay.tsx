import { useEffect, useRef } from "react";
import { Card, Stack } from "@mantine/core";
import { IconCloudOff, IconWifiOff } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useConnection } from "@/api/hooks";
import { ActionButton } from "@components/buttons";
import { ErrorText, LeadText, SectionTitle } from "@components/typography";
import classes from "./ConnectionOverlay.module.css";

/**
 * Covers the whole app while the server can't be reached, and closes by
 * itself. A modal <dialog>: the browser puts it above everything, Mantine's
 * modals and the game's frame included, and takes the page behind it out of
 * reach for pointer and keyboard, while it stays mounted as it is.
 *
 * Mount once, before the providers of other modals.
 */
export function ConnectionOverlay() {
  const { t } = useTranslation("common");
  const { state, checking, checkFailed, retry } = useConnection();
  const dialog = useRef<HTMLDialogElement>(null);
  const away = state !== "online";

  // Escape closes neither the overlay nor a modal of the page behind it. Those
  // listen on the window too, so this listener has to be there before theirs.
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape" || !dialog.current?.open) return;
      event.preventDefault();
      event.stopImmediatePropagation();
    };
    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () => window.removeEventListener("keydown", onKeyDown, { capture: true });
  }, []);

  useEffect(() => {
    if (!away) return;
    const overlay = dialog.current;
    overlay?.showModal();
    return () => overlay?.close();
  }, [away]);

  // A browser may close a dialog against its cancel handler (back pressed twice).
  const onClose = () => {
    if (away && !dialog.current?.open) dialog.current?.showModal();
  };

  const Icon = state === "unavailable" ? IconCloudOff : IconWifiOff;
  return (
    <dialog
      ref={dialog}
      className={classes.overlay}
      aria-labelledby="connection-title"
      aria-describedby="connection-message"
      // Other ways to dismiss a dialog, such as a phone's back gesture.
      onCancel={(event) => event.preventDefault()}
      onClose={onClose}
    >
      {away && (
        <Card className={classes.panel} shadow="md" padding="xl" radius="md">
          <Stack align="center" gap="md">
            <Icon size={48} color="var(--mantine-color-gray-6)" aria-hidden />
            <div id="connection-title">
              <SectionTitle ta="center">{t("connection.title")}</SectionTitle>
            </div>
            <div id="connection-message">
              <LeadText ta="center" c="dimmed">
                {t(`connection.${state}`)}
              </LeadText>
            </div>
            <div role="status">{checkFailed && <ErrorText>{t("connection.stillAway")}</ErrorText>}</div>
            <ActionButton onClick={retry} loading={checking}>
              {t("connection.retry")}
            </ActionButton>
          </Stack>
        </Card>
      )}
    </dialog>
  );
}
