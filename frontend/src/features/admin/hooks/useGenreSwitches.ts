import { useTranslation } from "react-i18next";
import { useGenres } from "@/api/hooks";
import type { ServerSettingsState } from "./useServerSettings";

/** The genres' switches, grouped by genre, as the admin set them: each half, live or rounds, with its extras. */
export function useGenreSwitches({ settings, saveSwitch }: ServerSettingsState) {
  const { t } = useTranslation("common");
  const { data: genres, isLoading } = useGenres();
  const switchOf = (id: string, name: string) => ({
    id,
    name,
    on: settings?.switches[id] ?? false,
    save: (on: boolean) => saveSwitch(id, on),
  });
  return {
    loading: isLoading,
    groups: (genres ?? []).map((genre) => ({
      id: genre.id,
      name: t(`games.genres.${genre.id}`, { defaultValue: genre.id }),
      halves: genre.subgenres.map((half) => ({
        ...switchOf(half.id, t(`play.launch.${half.mode}`)),
        extras: half.extras.map((extra) =>
          switchOf(extra.id, t(`serverSettings.genres.extras.${extra.name}`, { defaultValue: extra.name })),
        ),
      })),
    })),
  };
}
