import { Box, Center, Divider, Loader, Paper, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, PlayGameButton, TextButton } from "@components/buttons";
import { CardTitle, HelperText, LeadText } from "@components/typography";
import { problemText } from "@/common/lib/playability";
import type { PlayOptionsResp } from "@/api/types";
import type { StartWishes } from "@/api/hooks";
import { RETRYABLE, type LaunchView } from "../hooks/usePlaybackLaunch";
import type { PlayedGame } from "../hooks/usePlayedGame";
import { usePlayChoice } from "../hooks/usePlayChoice";
import { PlayDetails } from "./PlayDetails";
import { PlayedGameIntro } from "./PlayedGameIntro";

interface LaunchPanelProps {
  view: Exclude<LaunchView, { kind: "playing" } | { kind: "advanced" }>;
  /** The game the panel is about; null while it is not known. */
  game: PlayedGame | null;
  onContinue: (id: string) => void;
  onStartAnew: () => void;
  onTryAgain: () => void;
  /** Starts the game with what the player picked: the defaults, unless they adjusted the details. */
  onPlay: (wishes: StartWishes) => void;
  /** Adapts the game's prompts before it starts; offered where the player may. */
  onChangePrompts: () => void;
  /** Absent for a guest, who has no game list to go back to. */
  onBack?: () => void;
}

/**
 * The platform's panel in the play route's place until the session plays:
 * the start of a new game, starting or opening, why a game cannot start or
 * go on, or continuing the game in progress or starting anew. Above it, the
 * game it is about.
 */
export function LaunchPanel({
  view,
  game,
  onContinue,
  onStartAnew,
  onTryAgain,
  onPlay,
  onChangePrompts,
  onBack,
}: LaunchPanelProps) {
  const { t } = useTranslation(["common", "playbackEngine"]);

  if (view.kind === "working") {
    return (
      <Center style={{ flex: 1 }} p="md">
        <Stack align="center" gap="sm" role="status">
          <Loader size="lg" />
          <HelperText>{t(`play.launch.${view.text}`)}</HelperText>
        </Stack>
      </Center>
    );
  }

  const back = onBack && (
    <TextButton onClick={onBack}>{t("play.launch.backToGames")}</TextButton>
  );

  const changePrompts = game?.mayPresetPrompts && (
    <TextButton size="xs" onClick={onChangePrompts}>{t("play.start.changePrompts")}</TextButton>
  );

  if (view.kind === "ready") {
    return (
      <StartPanel game={game} options={view.options} onPlay={onPlay} changePrompts={changePrompts} back={back} />
    );
  }

  if (view.kind === "resumable") {
    return (
      <Panel game={game} title={t("play.launch.inProgress")}>
        <LeadText>{t(view.startAnew ? "play.launch.inProgressHint" : "play.launch.noPlaysLeft")}</LeadText>
        <Stack gap="xs" align="stretch">
          <PlayGameButton size="md" onClick={() => onContinue(view.id)}>
            {t("play.launch.continue")}
          </PlayGameButton>
          {view.startAnew && (
            <TextButton onClick={onStartAnew}>
              {t("play.launch.startAnew")}
            </TextButton>
          )}
        </Stack>
        {view.startAnew && view.usesPlay && (
          <HelperText>{t("play.launch.startAnewUsesPlay")}</HelperText>
        )}
        {changePrompts}
        {back}
      </Panel>
    );
  }

  const reason =
    view.problem === "offline"
      ? t("play.launch.offline")
      : t(problemText(view.problem), { ns: "playbackEngine" });
  return (
    <Panel
      game={game}
      title={
        view.when === "start"
          ? t("play.launch.cannotStart")
          : t("play.launch.cannotOpen")
      }
    >
      <LeadText>{reason}</LeadText>
      {RETRYABLE.includes(view.problem) && (
        <ActionButton onClick={onTryAgain}>
          {t("play.launch.tryAgain")}
        </ActionButton>
      )}
      {back}
    </Panel>
  );
}

/**
 * Before a new game: Play, or live and turns where the key runs both,
 * starting with the defaults; the details, folded underneath, adjust them
 * for this game only.
 */
function StartPanel({
  game,
  options,
  onPlay,
  changePrompts,
  back,
}: {
  game: PlayedGame | null;
  options: PlayOptionsResp;
  onPlay: (wishes: StartWishes) => void;
  changePrompts: React.ReactNode;
  back: React.ReactNode;
}) {
  const { t } = useTranslation("common");
  const play = usePlayChoice(options);
  const { halves } = play;

  return (
    <Panel game={game} title={halves.length > 1 ? t("play.launch.chooseMode") : t("play.start.title")}>
      {halves.length > 1 && <LeadText>{t("play.launch.chooseModeHint")}</LeadText>}
      <Stack gap="xs" align="stretch">
        {halves.length > 1 ? (
          halves.map((half) => (
            <PlayGameButton key={half.mode} size="md" onClick={() => onPlay(play.wishes(half.mode))}>
              {t(`play.launch.${half.mode}`)}
            </PlayGameButton>
          ))
        ) : (
          <PlayGameButton size="md" onClick={() => onPlay(play.wishes(halves[0]?.mode))}>
            {t("play.start.play")}
          </PlayGameButton>
        )}
      </Stack>
      <PlayDetails play={play} beside={changePrompts} />
      {back}
    </Panel>
  );
}

/**
 * Centred in the page. The play layout does not scroll (the game fills the
 * screen), so on a screen too low for it the panel scrolls itself.
 */
function Panel({
  game,
  title,
  children,
}: {
  game: PlayedGame | null;
  title: string;
  children: React.ReactNode;
}) {
  return (
    <Box p="md" style={{ flex: 1, minHeight: 0, overflowY: "auto", display: "flex" }}>
      <Paper withBorder radius="md" p={{ base: "md", sm: "lg" }} shadow="sm" maw={440} w="100%" m="auto">
        <Stack gap="md">
          {game && (
            <>
              <PlayedGameIntro game={game} />
              <Divider />
            </>
          )}
          <CardTitle>{title}</CardTitle>
          {children}
        </Stack>
      </Paper>
    </Box>
  );
}
