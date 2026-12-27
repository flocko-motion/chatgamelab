import { useTranslation } from "react-i18next";
import { useGenres } from "@/api/hooks";
import type { ServerSettingsState } from "./useServerSettings";

/** The switches of the genres' halves, live or rounds, grouped by genre, as the admin set them. */
export function useGenreSwitches({ settings, saveHalf }: ServerSettingsState) {
  const { t } = useTranslation("common");
  const { data: genres, isLoading } = useGenres();
  return {
    loading: isLoading,
    groups: (genres ?? []).map((genre) => ({
      id: genre.id,
      name: t(`games.genres.${genre.id}`, { defaultValue: genre.id }),
      halves: genre.subgenres.map((half) => ({
        id: half.id,
        name: t(`play.launch.${half.mode}`),
        on: !settings?.switchedOffHalves.includes(half.id),
        save: (on: boolean) => saveHalf(half.id, on),
      })),
    })),
  };
}
