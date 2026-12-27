import { Group, Loader, Stack } from "@mantine/core";
import { IconCategory } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { SettingSwitch } from "@components/SettingField";
import { Label } from "@components/typography";
import { useGenreSwitches } from "../hooks/useGenreSwitches";
import type { ServerSettingsState } from "../hooks/useServerSettings";
import { SettingsCard } from "./SettingsCard";

/** Which halves of the genres the site offers for new games and sessions, and which extras of them, for the admin: a switch each. */
export function GenreSettings({ state }: { state: ServerSettingsState }) {
  const { t } = useTranslation("common");
  const { groups, loading } = useGenreSwitches(state);

  return (
    <SettingsCard
      icon={<IconCategory size={20} />}
      title={t("serverSettings.genres.title")}
      description={t("serverSettings.genres.description")}
    >
      {loading ? (
        <Loader size="sm" />
      ) : (
        groups.map((genre) => (
          <Stack key={genre.id} gap="xs" role="group" aria-label={genre.name}>
            <Label>{genre.name}</Label>
            <Group gap="xl" align="flex-start">
              {genre.halves.map((half) => (
                <Stack key={half.id} gap="xs">
                  <SettingSwitch label={half.name} stored={half.on} onSave={half.save} />
                  {half.extras.map((extra) => (
                    <SettingSwitch key={extra.id} label={extra.name} stored={extra.on} onSave={extra.save} />
                  ))}
                </Stack>
              ))}
            </Group>
          </Stack>
        ))
      )}
    </SettingsCard>
  );
}
