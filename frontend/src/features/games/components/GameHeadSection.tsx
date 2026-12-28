import { useEffect, useRef } from "react";
import { Alert, Group, Loader, Radio, Stack } from "@mantine/core";
import { IconAlertCircle, IconMessageCircle, IconUserOff } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { GenericButtonWithText } from "@components/buttons";
import { HelperText } from "@components/typography";
import { HeadPreview } from "@/common/components/HeadPreview";
import { useGameHead } from "../hooks";
import classes from "./GameHeadSection.module.css";

/** The radio value for no head: no head's ID is empty. */
const NONE = "";

/**
 * The editor's talking head of a saved game's live character: one of the
 * site's heads, chosen by picture and name, or none, and how the chosen one
 * looks and moves its lips.
 */
export function GameHeadSection({ gameId, mayEdit }: { gameId: string; mayEdit: boolean }) {
  const { t } = useTranslation("common");
  const head = useGameHead(gameId);
  const row = useRef<HTMLDivElement>(null);

  // The row opens at the head the game uses, which may be far along.
  useEffect(() => {
    const chosen = row.current?.querySelector<HTMLElement>("[data-checked]");
    if (row.current && chosen)
      row.current.scrollLeft = chosen.offsetLeft - (row.current.clientWidth - chosen.offsetWidth) / 2;
  }, [head.loading]);

  if (head.loading) return <Loader size="sm" aria-label={t("games.head.loading")} />;

  return (
    <Stack gap="sm">
      <HelperText>{t("games.head.hint")}</HelperText>
      {head.known && head.choices.length === 0 && <HelperText>{t("games.head.empty")}</HelperText>}
      {head.known && head.choices.length > 0 && (
        <Radio.Group
          aria-label={t("games.head.title")}
          value={head.chosen ?? NONE}
          onChange={(id) => head.choose(id === NONE ? null : id)}
        >
          <div ref={row} className={classes.choices}>
            <Choice id={NONE} name={t("games.head.nobody")} disabled={!mayEdit || head.saving} />
            {head.choices.map((c) => (
              <Choice key={c.id} {...c} disabled={!mayEdit || head.saving} />
            ))}
          </div>
        </Radio.Group>
      )}
      {head.chosen && !head.unseen && (
        <Stack gap="xs" maw={320}>
          <HeadPreview preview={head.preview} />
          <Group>
            <GenericButtonWithText
              icon={<IconMessageCircle size={16} />}
              variant="default"
              size="sm"
              onClick={head.preview.talk}
              disabled={head.preview.state !== "ready"}
            >
              {t("games.head.talk")}
            </GenericButtonWithText>
          </Group>
        </Stack>
      )}
      {head.unseen && <HelperText>{t("games.head.noPreview")}</HelperText>}
      {head.error && (
        <Alert icon={<IconAlertCircle size={16} />} color="orange" variant="light">
          {head.error}
        </Alert>
      )}
    </Stack>
  );
}

function Choice({ id, name, picture, disabled }: { id: string; name: string; picture?: string; disabled: boolean }) {
  return (
    <Radio.Card value={id} className={classes.choice} disabled={disabled} aria-label={name}>
      {picture ? (
        <img className={classes.picture} src={picture} alt="" loading="lazy" decoding="async" />
      ) : (
        <span className={classes.picture}>
          <IconUserOff size={32} stroke={1.5} aria-hidden />
        </span>
      )}
      <span className={classes.name}>{name}</span>
    </Radio.Card>
  );
}
