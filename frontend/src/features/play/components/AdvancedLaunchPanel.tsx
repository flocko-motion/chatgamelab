import { Accordion, Badge, Center, Group, Loader, Paper, SegmentedControl, Stack, Textarea } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { PlayGameButton, TextButton } from "@components/buttons";
import { CardTitle, HelperText, LeadText } from "@components/typography";
import { useGamePlayOptions, type StartWishes } from "@/api/hooks";
import type { Mode } from "@/api/types";
import { useLaunchPrompts } from "../hooks/useLaunchPrompts";
import { usePlayChoice } from "../hooks/usePlayChoice";
import { PlayDetails } from "./PlayDetails";

interface AdvancedLaunchPanelProps {
  game: string;
  onStart: (prompts: Record<string, string>, wishes: StartWishes) => void;
  onBack?: () => void;
}

/**
 * The advanced settings before a session starts, for those who may adapt a
 * session's prompts: live or rounds, for a genre that has both, then that
 * half's prompts, each open to a change, the start panel's details, then
 * the start.
 */
export function AdvancedLaunchPanel({ game, onStart, onBack }: AdvancedLaunchPanelProps) {
  const { t } = useTranslation(["common", "playbackEngine"]);
  const launch = useLaunchPrompts(game);
  const play = usePlayChoice(useGamePlayOptions(game).data);

  // The play layout does not scroll (the game fills the screen), so this
  // panel scrolls itself: open prompts push the start below the fold.
  return (
    <Center style={{ flex: 1, minHeight: 0, overflowY: "auto", alignItems: "flex-start" }} p="md">
      <Paper withBorder radius="md" p={{ base: "md", sm: "lg" }} shadow="sm" maw={760} w="100%">
        <Stack gap="md">
          <CardTitle>{t("play.advanced.title")}</CardTitle>
          <HelperText>{t("play.advanced.hint")}</HelperText>
          {launch.modes.length > 1 && (
            <SegmentedControl
              value={launch.mode}
              onChange={(value) => launch.setMode(value as Mode)}
              data={launch.modes.map((mode) => ({ value: mode, label: t(`play.launch.${mode}`) }))}
              aria-label={t("play.launch.chooseMode")}
            />
          )}
          {launch.loading ? (
            <Group gap="sm" role="status">
              <Loader size="sm" />
              <HelperText>{t("play.advanced.loading")}</HelperText>
            </Group>
          ) : launch.failed ? (
            <LeadText>{t("play.advanced.unavailable")}</LeadText>
          ) : (
            <Accordion multiple variant="separated">
              {launch.prompts.map((prompt) => (
                <Accordion.Item key={prompt.name} value={prompt.name}>
                  <Accordion.Control>
                    <Group gap="xs">
                      {t(`promptNames.${prompt.name}`, { ns: "playbackEngine", defaultValue: prompt.name })}
                      {prompt.edited && (
                        <Badge size="sm" color="accent" variant="light">
                          {t("play.advanced.edited")}
                        </Badge>
                      )}
                    </Group>
                  </Accordion.Control>
                  <Accordion.Panel>
                    <Stack gap="xs">
                      <Textarea
                        label={t(`promptNames.${prompt.name}`, { ns: "playbackEngine", defaultValue: prompt.name })}
                        value={prompt.text}
                        onChange={(event) => launch.setText(prompt.name, event.currentTarget.value)}
                        autosize
                        minRows={4}
                        maxRows={18}
                        styles={{ input: { fontFamily: "var(--mantine-font-family-monospace)" } }}
                      />
                      {prompt.edited && (
                        <TextButton size="xs" onClick={() => launch.reset(prompt.name)}>
                          {t("play.advanced.reset")}
                        </TextButton>
                      )}
                    </Stack>
                  </Accordion.Panel>
                </Accordion.Item>
              ))}
            </Accordion>
          )}
          <PlayDetails play={play} />
          <Group justify="space-between" wrap="wrap">
            {onBack ? <TextButton onClick={onBack}>{t("play.launch.backToGames")}</TextButton> : <span />}
            <PlayGameButton size="md" disabled={launch.loading} onClick={() => onStart(launch.overrides(), play.wishes(launch.startMode))}>
              {t("play.advanced.start")}
            </PlayGameButton>
          </Group>
        </Stack>
      </Paper>
    </Center>
  );
}
