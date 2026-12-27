import { Box, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { GameCover } from "@components/GameCover";
import { BodyText, CardTitle, HelperText, FinePrint, LeadText } from "@components/typography";
import type { PlayedGame } from "../hooks/usePlayedGame";

/**
 * What is about to be played, above the start panel's question: the game's
 * picture, title and description, where it was made, how it works and that
 * an AI makes what the player sees.
 */
export function PlayedGameIntro({ game }: { game: PlayedGame }) {
  const { t } = useTranslation("common");
  const { madeBy } = game;
  const howItWorks = t(`play.intro.howItWorks.${game.genre}`, { defaultValue: "" });

  return (
    <Stack gap="sm">
      <Box h={{ base: 160, sm: 220 }}>
        <GameCover game={game} src={game.cover} ratio="fill" />
      </Box>
      <Stack gap={4}>
        <CardTitle>{game.name}</CardTitle>
        {madeBy && (
          <HelperText>
            {t(madeBy.inWorkshop ? "play.intro.madeInWorkshop" : "play.intro.madeBy", {
              organisation: madeBy.organisation,
            })}
          </HelperText>
        )}
      </Stack>
      {game.description && <LeadText lineClamp={3}>{game.description}</LeadText>}
      {howItWorks && <BodyText>{howItWorks}</BodyText>}
      <FinePrint>{t("play.intro.aiNotice")}</FinePrint>
    </Stack>
  );
}
