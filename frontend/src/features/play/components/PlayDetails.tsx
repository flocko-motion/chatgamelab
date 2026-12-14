import { useState } from "react";
import { Collapse, SegmentedControl, Select, Stack, Switch } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { TextButton } from "@components/buttons";
import { HelperText, Label } from "@components/typography";
import type { Tier } from "@/api/types";
import type { PlayChoiceState } from "../hooks/usePlayChoice";

/**
 * The start panel's details, folded under its buttons: which key pays,
 * where several can, the tier, pictures, sound and push-to-talk, each within
 * what the key allows. Opening them is optional: Play starts with the defaults.
 * Nothing left to choose shows nothing.
 */
export function PlayDetails({ play }: { play: PlayChoiceState }) {
  const { t } = useTranslation("common");
  const [open, setOpen] = useState(false);
  const { details, offer, offers } = play;
  if (!details || !offer) return null;

  return (
    <Stack gap="xs">
      <TextButton size="xs" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
        {open ? t("play.start.hideDetails") : t("play.start.details")}
      </TextButton>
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
          <HelperText>{t("play.start.whatIsKept")}</HelperText>
        </Stack>
      </Collapse>
    </Stack>
  );
}
