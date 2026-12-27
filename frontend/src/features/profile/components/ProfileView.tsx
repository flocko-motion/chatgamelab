import {
  Card,
  Group,
  SimpleGrid,
  Stack,
  ThemeIcon,
  Badge,
  Skeleton,
} from "@mantine/core";
import {
  IconBuilding,
  IconChartBar,
  IconDeviceGamepad2,
  IconMessage,
  IconPlayerPlay,
  IconSchool,
  IconShieldCheck,
  IconShieldStar,
  IconTrophy,
} from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { CardTitle, EmphasisText, FinePrint, HelperText, LeadText, SectionTitle } from "@components/typography";

import { useAuth } from "@/providers/AuthProvider";
import { AgeGroupSetting } from "@/common/components/AgeGroupSetting";
import { UserAvatar } from "@/common/components/UserAvatar";
import { useUserStats } from "@/api/hooks";
import {
  isAdmin,
  getUserRole,
  getRoleColor,
  useTranslateRole,
} from "@/common/lib/roles";
import { GuestCodeCard } from "./GuestCodeCard";

export function ProfileView() {
  const { t } = useTranslation("auth");
  const { backendUser, isGuest } = useAuth();
  const { data: stats, isLoading: statsLoading } = useUserStats();

  const translateRole = useTranslateRole(t("profile.noRole"));

  if (!backendUser) {
    return null;
  }

  const userIsAdmin = isAdmin(backendUser);
  const userRole = getUserRole(backendUser);
  const hasOrganization = !!backendUser.role?.institution;

  // Format member since date
  const memberSince = backendUser.meta?.createdAt
    ? new Date(backendUser.meta.createdAt).toLocaleDateString()
    : "-";

  // Statistics from API
  const statItems = [
    {
      label: t("profile.gamesPlayed"),
      value: stats?.gamesPlayed ?? 0,
      icon: IconPlayerPlay,
    },
    {
      label: t("profile.gamesCreated"),
      value: stats?.gamesCreated ?? 0,
      icon: IconDeviceGamepad2,
    },
    {
      label: t("profile.messagesSent"),
      value: stats?.messagesSent ?? 0,
      icon: IconMessage,
    },
    {
      label: t("profile.totalPlaysOnGames"),
      value: stats?.totalPlaysOnGames ?? 0,
      icon: IconTrophy,
    },
  ];

  const userInfoCard = (
    <Card shadow="sm" padding="xl" radius="md" withBorder>
      <Group gap="lg" align="flex-start">
        <UserAvatar name={backendUser.name || "User"} seed={backendUser.id} size="xl" />

        <Stack gap="xs" style={{ flex: 1 }}>
          <Group gap="sm" align="center">
            <SectionTitle>{backendUser.name}</SectionTitle>
            {userIsAdmin && (
              <Badge
                variant="filled"
                color="red"
                size="lg"
                leftSection={<IconShieldStar size={14} />}
              >
                Admin
              </Badge>
            )}
          </Group>
          {backendUser.email && (
            <HelperText c="dimmed">
              {backendUser.email}
            </HelperText>
          )}
          <HelperText c="dimmed">
            {t("profile.memberSince")}: {memberSince}
          </HelperText>
        </Stack>
      </Group>
    </Card>
  );

  const statisticsCard = (
    <Card shadow="sm" padding="xl" radius="md" withBorder>
      <Stack gap="md">
        <Group gap="sm">
          <ThemeIcon variant="light" size="lg" color="accent">
            <IconChartBar size={20} />
          </ThemeIcon>
          <CardTitle>{t("profile.statisticsSection")}</CardTitle>
        </Group>

        <SimpleGrid cols={{ base: 2, sm: 4 }} spacing="md">
          {statItems.map((stat) => (
            <Card key={stat.label} padding="md" radius="md" bg="gray.0">
              <Stack gap="xs" align="center" ta="center">
                <ThemeIcon variant="light" size="xl" color="accent" radius="xl">
                  <stat.icon size={24} />
                </ThemeIcon>
                {statsLoading ? (
                  <Skeleton height={28} width={40} />
                ) : (
                  <EmphasisText c="inherit" fw={700}>
                    {stat.value}
                  </EmphasisText>
                )}
                <FinePrint c="dimmed">
                  {stat.label}
                </FinePrint>
              </Stack>
            </Card>
          ))}
        </SimpleGrid>
      </Stack>
    </Card>
  );

  // Guests see no age group: it would let them loosen their own youth protection (spec, Jugendschutz).
  if (isGuest) {
    return (
      <Stack gap="xl">
        <GuestCodeCard />
        {userInfoCard}
        <Card shadow="sm" padding="xl" radius="md" withBorder>
          <Stack gap="md">
            <Group gap="sm">
              <ThemeIcon variant="light" size="lg" color="accent">
                <IconSchool size={20} />
              </ThemeIcon>
              <CardTitle>{t("profile.workshopSection")}</CardTitle>
            </Group>
            <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md">
              <Stack gap="xs">
                <HelperText c="dimmed">
                  {t("guest.workshop")}
                </HelperText>
                <LeadText c="inherit" fw={500}>{backendUser.role?.workshop?.name ?? "-"}</LeadText>
              </Stack>
              <Stack gap="xs">
                <HelperText c="dimmed">
                  {t("profile.organization")}
                </HelperText>
                <LeadText c="inherit" fw={500}>
                  {backendUser.role?.institution?.name ??
                    t("profile.noOrganization")}
                </LeadText>
              </Stack>
            </SimpleGrid>
          </Stack>
        </Card>
        {statisticsCard}
      </Stack>
    );
  }

  return (
    <Stack gap="xl">
      {userInfoCard}

      {/* Organization & Role Card */}
      <Card shadow="sm" padding="xl" radius="md" withBorder>
        <Stack gap="md">
          <Group gap="sm">
            <ThemeIcon variant="light" size="lg" color="accent">
              <IconBuilding size={20} />
            </ThemeIcon>
            <CardTitle>{t("profile.organizationSection")}</CardTitle>
          </Group>

          <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md">
            <Stack gap="xs">
              <HelperText c="dimmed">
                {t("profile.organization")}
              </HelperText>
              <LeadText c="inherit" fw={500}>
                {hasOrganization
                  ? backendUser.role?.institution?.name
                  : t("profile.noOrganization")}
              </LeadText>
            </Stack>

            <Stack gap="xs">
              <HelperText c="dimmed">
                {t("profile.role")}
              </HelperText>
              {userRole !== undefined ? (
                <Badge
                  variant={userIsAdmin ? "filled" : "light"}
                  color={getRoleColor(backendUser.role?.role)}
                  size="lg"
                >
                  {translateRole(backendUser.role?.role)}
                </Badge>
              ) : (
                <LeadText c="inherit" fw={500}>{t("profile.noRole")}</LeadText>
              )}
            </Stack>
          </SimpleGrid>
        </Stack>
      </Card>

      {/* Age Group Card */}
      <Card shadow="sm" padding="xl" radius="md" withBorder>
        <Stack gap="md">
          <Group gap="sm">
            <ThemeIcon variant="light" size="lg" color="accent">
              <IconShieldCheck size={20} />
            </ThemeIcon>
            <CardTitle>{t("profile.ageGroupSection")}</CardTitle>
          </Group>
          <AgeGroupSetting />
        </Stack>
      </Card>

      {statisticsCard}
    </Stack>
  );
}
