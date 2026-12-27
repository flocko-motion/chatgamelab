import { useEffect } from "react";
import { useBranding } from "@/providers/branding";
import {
  Alert,
  Anchor,
  Button,
  Card,
  Center,
  Container,
  Flex,
  Loader,
  SimpleGrid,
  Spoiler,
  Stack,
} from "@mantine/core";
import {
  IconCopy,
  IconDownload,
  IconLogin,
  IconPlayerPlay,
  IconSparkles,
  IconWorldOff,
} from "@tabler/icons-react";
import { Link, useNavigate } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { CardTitle, FinePrint, HelperText, LeadText, PageTitle, SubsectionTitle } from "@components/typography";
import { usePublicWorkshop, usePublicWorkshopGameFile } from "@/api/hooks";
import type {
  PublicWorkshopGame,
  PublicWorkshopLink,
} from "@/api/types";
import { useAuth } from "@/providers/AuthProvider";
import { ROUTES } from "@/common/routes/routes";
import { useCopyGameIntent } from "@/common/hooks/useCopyGameIntent";
import { publicWorkshopPath } from "@/common/lib/publicWorkshop";
import { buildShareUrl } from "@/common/lib/url";
import { takeReturnTo } from "@/common/lib/returnTo";
import { GameEditor } from "@/features/games/components/editor/GameEditor";
import { downloadGameFile } from "@/features/games/lib";

interface PublicWorkshopPageProps {
  slug: string;
  /** From ?copy=<id>: the "Kopieren" link opens this page in a new tab. */
  copyGameId?: string;
}

/**
 * The page a workshop shows the world at /w/<slug>. It never names who made a
 * game; the server leaves creators out of the response.
 */
export function PublicWorkshopPage({
  slug,
  copyGameId,
}: PublicWorkshopPageProps) {
  const { t } = useTranslation("common");
  const navigate = useNavigate();
  const { isAuthenticated, backendUser } = useAuth();
  const copy = useCopyGameIntent(publicWorkshopPath(slug));

  // Back from login or registration: the visitor has arrived. Waiting for
  // backendUser matters — a new account is authenticated at Auth0 before the
  // registration form appears, and that form still needs the remembered path.
  useEffect(() => {
    if (backendUser) takeReturnTo();
  }, [backendUser]);

  const { data: page, isLoading, isError } = usePublicWorkshop(slug);
  const gameFile = usePublicWorkshopGameFile();

  const handleDownload = async (game: PublicWorkshopGame) => {
    if (!game.id) return;
    try {
      downloadGameFile(await gameFile.mutateAsync({ slug, gameId: game.id }), game.name);
    } catch {
      // Nothing to download.
    }
  };

  // Back from login or registration with a game to copy: open its dialogue once.
  useEffect(() => {
    if (page && copy.ready) copy.resume();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- consumed once
  }, [page, copy.ready, slug]);

  // Arrived through the "Kopieren" link in a fresh tab. The parameter is
  // dropped from the address first, so a reload does not repeat the dialogue.
  useEffect(() => {
    if (!copyGameId || !page || !copy.ready) return;
    void navigate({ to: ".", search: {}, replace: true });
    void copy.start(copyGameId);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- consumed once
  }, [copyGameId, page, copy.ready]);

  if (isLoading) {
    return (
      <Center h="50vh">
        <Loader size="lg" />
      </Center>
    );
  }

  if (isError || !page) {
    return (
      <Container size="xs" py="xl">
        <Card shadow="sm" padding="xl" radius="md" withBorder>
          <Stack gap="md" align="center" ta="center">
            <IconWorldOff size={40} color="var(--mantine-color-gray-5)" />
            <CardTitle c="inherit">{t("publicWorkshop.unavailable.title")}</CardTitle>
            <HelperText c="dimmed">
              {t("publicWorkshop.unavailable.message")}
            </HelperText>
            <Button component={Link} to={ROUTES.HOME} variant="light">
              {t("publicWorkshop.unavailable.home")}
            </Button>
          </Stack>
        </Card>
      </Container>
    );
  }

  const games = page.games ?? [];

  return (
    <Container size="md" py="xl">
      <Stack gap="xl">
        <Stack gap="xs">
          <PageTitle c="inherit">{page.name}</PageTitle>
          <AboutSite />
          {page.description && (
            <LeadText c="inherit" style={{ whiteSpace: "pre-line" }}>{page.description}</LeadText>
          )}
        </Stack>

        <Stack gap="sm">
          <CardTitle c="inherit">{t("publicWorkshop.gamesTitle")}</CardTitle>
          {games.length === 0 ? (
            <Alert color="gray" variant="light">
              {t("publicWorkshop.noGames")}
            </Alert>
          ) : (
            <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md">
              {games.map((game) => (
                <PublicGameCard
                  key={game.id}
                  game={game}
                  isAuthenticated={isAuthenticated}
                  playAvailable={page.playAvailable ?? false}
                  copyUrl={buildShareUrl(
                    `${publicWorkshopPath(slug)}?copy=${game.id}`,
                  )}
                  onDownload={() => handleDownload(game)}
                />
              ))}
            </SimpleGrid>
          )}
        </Stack>

        <FurtherReading links={page.links ?? []} />

        <CallToAction />
      </Stack>

      <GameEditor
        opened={copy.modal.opened}
        onClose={copy.modal.close}
        onCreate={copy.modal.onCreate}
        createLoading={copy.modal.createLoading}
        initialData={copy.modal.initialData}
      />
    </Container>
  );
}

/** One line on what the site is, for visitors who have never heard of it. */
function AboutSite() {
  const { t } = useTranslation("common");
  const branding = useBranding();

  return (
    <Stack gap={2}>
      <HelperText c="dimmed">
        {t("publicWorkshop.about.oneLiner")}
      </HelperText>
      <Spoiler
        maxHeight={0}
        showLabel={t("publicWorkshop.about.more")}
        hideLabel={t("publicWorkshop.about.less")}
        styles={{ control: { fontSize: "var(--mantine-font-size-sm)" } }}
      >
        <HelperText c="dimmed" mt="xs">
          {t("publicWorkshop.about.details")}{" "}
          <Anchor
            href={branding.websiteUrl}
            target="_blank"
            rel="noopener noreferrer"
            size="sm"
          >
            {t("publicWorkshop.about.link")}
          </Anchor>
        </HelperText>
      </Spoiler>
    </Stack>
  );
}

/** Links the workshop's leaders added, shown below the games. */
function FurtherReading({ links }: { links: PublicWorkshopLink[] }) {
  const { t } = useTranslation("common");

  if (links.length === 0) return null;

  return (
    <Stack gap="sm">
      <CardTitle c="inherit">{t("publicWorkshop.links.title")}</CardTitle>
      <Stack gap="xs">
        {links.map((link) => (
          <Card key={link.url} withBorder radius="md" padding="md">
            <Anchor
              href={link.url}
              target="_blank"
              rel="noopener noreferrer"
              fw={500}
            >
              {link.title}
            </Anchor>
            {link.description && (
              <HelperText c="dimmed">
                {link.description}
              </HelperText>
            )}
          </Card>
        ))}
      </Stack>
    </Stack>
  );
}

/** Closing invitation to build a game of one's own. */
function CallToAction() {
  const { t } = useTranslation("common");

  return (
    <Card withBorder radius="md" padding="lg">
      <Stack gap="xs" align="center" ta="center">
        <IconSparkles size={28} />
        <CardTitle c="inherit">{t("publicWorkshop.cta.title")}</CardTitle>
        <HelperText c="dimmed">
          {t("publicWorkshop.cta.text")}
        </HelperText>
        <Button component={Link} to={ROUTES.AUTH_REGISTER} mt="xs">
          {t("publicWorkshop.cta.button")}
        </Button>
      </Stack>
    </Card>
  );
}

interface PublicGameCardProps {
  game: PublicWorkshopGame;
  isAuthenticated: boolean;
  /** False when the workshop has no key: no game here can be played. */
  playAvailable: boolean;
  /** This page with ?copy=<id>, opened in a new tab. */
  copyUrl: string;
  onDownload: () => void;
}

function PublicGameCard({
  game,
  isAuthenticated,
  playAvailable,
  copyUrl,
  onDownload,
}: PublicGameCardProps) {
  const { t } = useTranslation("common");
  const play = game.play;
  const exhausted = !!play && (play.remaining ?? 0) <= 0;

  return (
    <Card shadow="sm" padding="lg" radius="md" withBorder>
      <Stack gap="sm" h="100%">
        <SubsectionTitle c="inherit">{game.name}</SubsectionTitle>
        {game.description && (
          <HelperText c="dimmed" style={{ whiteSpace: "pre-line" }}>
            {game.description}
          </HelperText>
        )}
        <Stack gap={4} mt="auto">
          {play && (
            <>
              {exhausted ? (
                <Button leftSection={<IconPlayerPlay size={16} />} disabled>
                  {t("publicWorkshop.play")}
                </Button>
              ) : (
                <Button
                  component="a"
                  href={buildShareUrl(`/play/${play.token}`)}
                  target="_blank"
                  rel="noopener noreferrer"
                  leftSection={<IconPlayerPlay size={16} />}
                >
                  {t("publicWorkshop.play")}
                </Button>
              )}
              <FinePrint c="dimmed" ta="center">
                {exhausted
                  ? t("publicWorkshop.playExhausted")
                  : t("publicWorkshop.playRemaining", {
                      remaining: play.remaining,
                      limit: play.limit,
                    })}
              </FinePrint>
            </>
          )}
          {!playAvailable && (
            <>
              <Button leftSection={<IconPlayerPlay size={16} />} disabled>
                {t("publicWorkshop.play")}
              </Button>
              <FinePrint c="dimmed" ta="center">
                {t("publicWorkshop.playNoKey")}
              </FinePrint>
            </>
          )}
          {/* Side by side while both fit, else one full-width row each. */}
          <Flex gap="xs" wrap="wrap">
            <Button
              variant="light"
              leftSection={<IconDownload size={16} />}
              onClick={onDownload}
              style={{ flex: "1 1 auto" }}
            >
              {t("publicWorkshop.download")}
            </Button>
            <Button
              variant="light"
              component="a"
              href={copyUrl}
              target="_blank"
              rel="noopener noreferrer"
              leftSection={
                isAuthenticated ? (
                  <IconCopy size={16} />
                ) : (
                  <IconLogin size={16} />
                )
              }
              style={{ flex: "1 1 auto" }}
            >
              {isAuthenticated
                ? t("publicWorkshop.copy")
                : t("publicWorkshop.copyLogin")}
            </Button>
          </Flex>
        </Stack>
      </Stack>
    </Card>
  );
}
