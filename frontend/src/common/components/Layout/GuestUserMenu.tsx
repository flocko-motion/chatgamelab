import {
  Group,
  Stack,
  UnstyledButton,
  useMantineTheme,
  Popover,
  Divider,
  Box,
} from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { useModals } from "@mantine/modals";
import {
  IconDoorExit,
  IconSchool,
  IconBuilding,
  IconUser,
} from "@tabler/icons-react";
import { useNavigate } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { FinePrint, ItemText } from "@components/typography";
import { useAuth } from "../../../providers/AuthProvider";
import { UserAvatar } from "../UserAvatar";
import { ROUTES } from "@/common/routes/routes";

interface GuestUserMenuProps {
  workshopName?: string;
  organizationName?: string;
}

/**
 * Simplified user menu for a Guest in a workshop.
 * Shows name, workshop, organization info, the profile link and logout.
 */
export function GuestUserMenu({
  workshopName,
  organizationName,
}: GuestUserMenuProps) {
  const { t } = useTranslation("common");
  const { t: tAuth } = useTranslation("auth");
  const { logout, backendUser } = useAuth();
  const theme = useMantineTheme();
  const modals = useModals();
  const [opened, { close, toggle }] = useDisclosure(false);
  const navigate = useNavigate();

  const userName = backendUser?.name || tAuth("guest.role");

  const handleLeaveWorkshop = () => {
    close();
    modals.openConfirmModal({
      title: tAuth("guest.leaveConfirm.title"),
      children: (
        <ItemText>{tAuth("guest.leaveConfirm.message")}</ItemText>
      ),
      labels: {
        confirm: tAuth("guest.leaveConfirm.confirm"),
        cancel: t("cancel"),
      },
      confirmProps: { color: "red" },
      onConfirm: async () => {
        await logout();
      },
    });
  };

  return (
    <Popover
      opened={opened}
      onClose={close}
      position="bottom-end"
      withArrow
      shadow="md"
      width={280}
    >
      <Popover.Target>
        <UnstyledButton onClick={toggle} aria-label={t("header.openUserMenu")} style={{ borderRadius: 999 }}>
          <UserAvatar name={userName} size="md" ring />
        </UnstyledButton>
      </Popover.Target>

      <Popover.Dropdown p="md">
        <Stack gap="sm">
          {/* User info section */}
          <Group gap="sm" wrap="nowrap">
            <UserAvatar name={userName} size="lg" />
            <Box style={{ flex: 1, minWidth: 0 }}>
              <ItemText fw={600} truncate>
                {userName}
              </ItemText>
              <FinePrint c="dimmed">
                {tAuth("guest.role")}
              </FinePrint>
            </Box>
          </Group>

          <Divider />

          {/* Workshop info */}
          {workshopName && (
            <Group gap="xs" wrap="nowrap">
              <IconSchool
                size={16}
                style={{ color: theme.colors.accent[6], flexShrink: 0 }}
              />
              <Box style={{ flex: 1, minWidth: 0 }}>
                <FinePrint c="dimmed">
                  {tAuth("guest.workshop")}
                </FinePrint>
                <ItemText fw={500} truncate>
                  {workshopName}
                </ItemText>
              </Box>
            </Group>
          )}

          {/* Organization info */}
          {organizationName && (
            <Group gap="xs" wrap="nowrap">
              <IconBuilding
                size={16}
                style={{ color: theme.colors.violet[6], flexShrink: 0 }}
              />
              <Box style={{ flex: 1, minWidth: 0 }}>
                <FinePrint c="dimmed">
                  {tAuth("guest.organization")}
                </FinePrint>
                <ItemText fw={500} truncate>
                  {organizationName}
                </ItemText>
              </Box>
            </Group>
          )}

          <Divider />

          <UnstyledButton
            onClick={() => {
              close();
              navigate({ to: ROUTES.PROFILE });
            }}
            py="xs"
            px="sm"
            style={{
              borderRadius: "var(--mantine-radius-sm)",
              display: "flex",
              alignItems: "center",
              gap: 8,
              transition: "background-color 150ms ease",
            }}
            styles={{
              root: {
                "&:hover": {
                  backgroundColor: theme.other.layout.bgHover,
                },
              },
            }}
          >
            <IconUser size={16} />
            <ItemText fw={500}>
              {t("header.profile")}
            </ItemText>
          </UnstyledButton>

          {/* Leave workshop button */}
          <UnstyledButton
            onClick={handleLeaveWorkshop}
            py="xs"
            px="sm"
            style={{
              borderRadius: "var(--mantine-radius-sm)",
              display: "flex",
              alignItems: "center",
              gap: 8,
              color: theme.colors.red[6],
              transition: "background-color 150ms ease",
            }}
            styles={{
              root: {
                "&:hover": {
                  backgroundColor: theme.colors.red[0],
                },
              },
            }}
          >
            <IconDoorExit size={16} />
            <ItemText fw={500}>
              {tAuth("guest.leaveWorkshop")}
            </ItemText>
          </UnstyledButton>
        </Stack>
      </Popover.Dropdown>
    </Popover>
  );
}
