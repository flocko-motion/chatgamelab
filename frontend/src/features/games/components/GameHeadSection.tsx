import { useRef, useState } from "react";
import { Alert, FileButton, Group, Loader, Stack, VisuallyHidden } from "@mantine/core";
import { IconAlertCircle, IconCheck, IconFileUpload, IconMessageCircle, IconTrash } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { ActionButton, DangerButton, GenericButtonWithText, TextButton } from "@components/buttons";
import { HelperText, ItemText } from "@components/typography";
import { useGameHead } from "../hooks";
import classes from "./GameHeadSection.module.css";

/**
 * The editor's talking head of a saved game's live character: how it looks
 * and moves its lips, a file for a new one, seen first and then confirmed,
 * and removing it, after asking.
 */
export function GameHeadSection({ gameId }: { gameId: string }) {
  const { t } = useTranslation("common");
  const { setPlace, ...head } = useGameHead(gameId);
  const [confirming, setConfirming] = useState(false);
  // Clears the file input, so the same file can be chosen again.
  const resetFile = useRef<() => void>(null);
  const busy = head.using || head.removing;

  if (head.loading) return <Loader size="sm" aria-label={t("games.head.loading")} />;

  let hint: string | null = t("games.head.none");
  if (head.choosing) hint = t("games.head.chosen");
  else if (head.unknown) hint = null;
  else if (head.hasHead) hint = t("games.head.own");

  const fileButton = (
    <FileButton
      accept=".ply"
      resetRef={resetFile}
      onChange={(file) => {
        resetFile.current?.();
        setConfirming(false);
        void head.choose(file);
      }}
    >
      {({ onClick }) =>
        head.choosing || head.hasHead ? (
          <GenericButtonWithText
            icon={<IconFileUpload size={16} />}
            variant="default"
            size="sm"
            onClick={onClick}
            disabled={busy}
          >
            {t("games.head.replace")}
          </GenericButtonWithText>
        ) : (
          <ActionButton onClick={onClick} disabled={busy} leftSection={<IconFileUpload size={16} />}>
            {t("games.head.choose")}
          </ActionButton>
        )
      }
    </FileButton>
  );

  return (
    <Stack gap="sm">
      <Group align="flex-start" gap="md" wrap="wrap">
        {head.present && (
          <div style={{ flex: "1 1 220px", maxWidth: 360 }} hidden={!head.showing}>
            <div className={classes.frame}>
              <div ref={setPlace} className={classes.place} role="img" aria-label={t("games.head.previewAlt")} />
              {!head.previewReady && (
                <div className={classes.loading} role="status">
                  <Loader size="sm" />
                  <VisuallyHidden>{t("games.head.loading")}</VisuallyHidden>
                </div>
              )}
            </div>
          </div>
        )}
        <Stack gap="sm" style={{ flex: "1 1 260px" }}>
          {hint && <HelperText>{hint}</HelperText>}
          {head.unseen && <HelperText>{t("games.head.noPreview")}</HelperText>}
          <Group gap="xs">
            {head.choosing && (
              <ActionButton
                onClick={head.use}
                loading={head.using}
                disabled={!head.mayUse}
                leftSection={<IconCheck size={16} />}
              >
                {t("games.head.use")}
              </ActionButton>
            )}
            {head.showing && (
              <GenericButtonWithText
                icon={<IconMessageCircle size={16} />}
                variant="default"
                size="sm"
                onClick={head.talk}
                disabled={!head.previewReady}
              >
                {t("games.head.talk")}
              </GenericButtonWithText>
            )}
            {fileButton}
            {head.choosing ? (
              <TextButton onClick={head.cancel} disabled={head.using}>
                {t("cancel")}
              </TextButton>
            ) : (
              head.hasHead && (
                <DangerButton
                  variant="outline"
                  onClick={() => setConfirming(true)}
                  loading={head.removing}
                  leftSection={<IconTrash size={16} />}
                >
                  {t("games.head.remove")}
                </DangerButton>
              )
            )}
          </Group>
        </Stack>
      </Group>

      {confirming && head.hasHead && !head.choosing && (
        <Alert color="orange" variant="light">
          <Stack gap="xs">
            <ItemText>{t("games.head.removeConfirm")}</ItemText>
            <Group gap="xs">
              <DangerButton
                onClick={() => {
                  setConfirming(false);
                  head.remove();
                }}
              >
                {t("games.head.remove")}
              </DangerButton>
              <TextButton onClick={() => setConfirming(false)}>{t("games.head.keep")}</TextButton>
            </Group>
          </Stack>
        </Alert>
      )}

      {head.error && (
        <Alert icon={<IconAlertCircle size={16} />} color="orange" variant="light">
          {head.error}
        </Alert>
      )}
    </Stack>
  );
}
