import { useState, type ReactNode } from "react";
import { Collapse, Group, SegmentedControl, Select, Stack, Switch } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { TextButton } from "@components/buttons";
import { HelperText, Label } from "@components/typography";
import type { Tier } from "@/api/types";
import { SettingChoice } from "@components/SettingField";
import { TextLengthSelect, TextStyleSelect } from "@components/TextSettings";
import type { PlayChoiceState } from "../hooks/usePlayChoice";

/**
 * The start panel's details, folded under its buttons: which key pays,
 * where several can, the tier, pictures, sound and push-to-talk, each within
 * what the key allows, and the text length and style. Opening them is
 * optional: Play starts with the defaults.
 */
export function PlayDetails({ play, beside }: { play: PlayChoiceState; beside?: ReactNode }) {
  const { t } = useTranslation("common");
  const [open, setOpen] = useState(false);
  const { details, offer, offers } = play;
  if (!details || !offer) return beside ? <Group justify="center">{beside}</Group> : null;

  return (
    <Stack gap="xs">
      <Group gap="xs" justify="center" wrap="wrap">
        <TextButton size="xs" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
          {open ? t("play.start.hideDetails") : t("play.start.details")}
        </TextButton>
        {beside}
      </Group>
      <Collapse in={open}>
        <Stack gap="sm">
          {offers.length > 1 && (
            <Select
              label={t("play.start.key")}
              value={offer.option.offer}
              allowDeselect={false}
              onChange={(value) => value && play.pickKey(value)}
              data={offers.map((o) => ({
                value: o.option.offer,
                label: `${o.keyName} · ${t(`play.start.source.${o.source}`)}`,
              }))}
            />
          )}
          {details.tiers.length > 1 && (
            <Stack gap={4}>
              <Label>{t("play.start.tier")}</Label>
              <SegmentedControl
                value={details.tier}
                onChange={(value) => play.wish({ tier: value as Tier })}
                data={details.tiers.map((tier) => ({ value: tier.tier, label: t(`aiQualityTier.${tier.tier}`) }))}
                aria-label={t("play.start.tier")}
              />
            </Stack>
          )}
          {details.imagesAllowed && (
            <Switch
              label={t("play.start.images")}
              checked={details.images}
              onChange={(event) => play.wish({ images: event.currentTarget.checked })}
            />
          )}
          {details.soundAllowed && (
            <Switch
              label={t("play.start.sound")}
              checked={details.sound}
              onChange={(event) => play.wish({ sound: event.currentTarget.checked })}
            />
          )}
          {details.pushToTalkAllowed && (
            <Switch
              label={t("play.start.pushToTalk")}
              checked={play.pushToTalk}
              onChange={(event) => play.setPushToTalk(event.currentTarget.checked)}
            />
          )}
          {play.text && (
            <>
              <SettingChoice stored={play.text.length} onSave={(length) => play.pickText({ length })}>
                {(length, pick) => <TextLengthSelect value={length} automatic={play.text?.fallback.length} onChange={pick} />}
              </SettingChoice>
              <SettingChoice stored={play.text.style} onSave={(style) => play.pickText({ style })}>
                {(style, pick) => <TextStyleSelect value={style} automatic={play.text?.fallback.style} onChange={pick} />}
              </SettingChoice>
            </>
          )}
          <HelperText>{t(play.keepsText ? "play.start.whatIsKeptWithText" : "play.start.whatIsKept")}</HelperText>
        </Stack>
      </Collapse>
    </Stack>
  );
}
