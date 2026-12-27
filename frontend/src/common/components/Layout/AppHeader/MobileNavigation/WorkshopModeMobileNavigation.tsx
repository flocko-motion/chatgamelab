import {
  Box,
  Stack,
  Divider,
  Group,
  UnstyledButton,
  useMantineTheme,
} from "@mantine/core";
import { useBranding } from "@/providers/branding";
import { useTranslation } from "react-i18next";
import { useAuth } from "../../../../../providers/AuthProvider";
import { IconLogout, IconMail } from "@tabler/icons-react";
import { FinePrint, ItemText, LeadText } from "@components/typography";
import { LanguageSwitcher } from "../../../LanguageSwitcher";
import { VersionDisplay } from "../../../VersionDisplay";
import type { NavItem } from "../types";

export interface WorkshopModeMobileNavigationProps {
  items: NavItem[];
  onExitWorkshopMode?: () => void;
  onClose: () => void;
}

/**
 * Simplified mobile navigation for staff/head/individual users in workshop mode.
 * Shows workshop nav items, workshop info, contact, and exit workshop mode.
 * Similar to the view of a Guest in a workshop but with "Leave Workshop Mode" instead of logout.
 */
export function WorkshopModeMobileNavigation({
  items,
  onExitWorkshopMode,
  onClose,
}: WorkshopModeMobileNavigationProps) {
  const { t } = useTranslation("common");
  const branding = useBranding();
  const { backendUser } = useAuth();
  const theme = useMantineTheme();

  const handleExitWorkshopMode = () => {
    onExitWorkshopMode?.();
    onClose();
  };

  const workshopName = backendUser?.role?.workshop?.name;
  const organizationName = backendUser?.role?.institution?.name;

  return (
    <Box style={{ display: "flex", flexDirection: "column", height: "100%" }}>
      <Box style={{ flex: 1, overflowY: "auto" }}>
        <Stack gap={4} p="sm">
          {/* Workshop nav items (My Workshop, Workshop Settings) */}
          {items.map((item, index) => (
            <UnstyledButton
              key={index}
              onClick={() => {
                item.onClick?.();
                onClose();
              }}
              py="sm"
              px="md"
              style={{
                borderRadius: "var(--mantine-radius-md)",
                color: theme.other.layout.text,
                display: "flex",
                alignItems: "center",
                gap: "10px",
                backgroundColor: item.active
                  ? theme.other.layout.bgActive
                  : theme.other.layout.bgSubtle,
                boxShadow: item.active
                  ? "inset 0 0 0 2px var(--mantine-color-ink-5)"
                  : "none",
              }}
            >
              {item.icon}
              <LeadText c="inherit" fw={500}>
                {item.label}
              </LeadText>
            </UnstyledButton>
          ))}
        </Stack>
      </Box>

      <Box p="sm">
        <Divider my="xs" color={theme.other.layout.lineLight} />

        {/* Workshop and Organization info */}
        <Stack gap="xs" px="md" py="sm">
          {workshopName && (
            <Group gap="xs">
              <FinePrint c="dimmed">
                {t("header.workshop")}:
              </FinePrint>
              <ItemText fw={500} c={theme.other.layout.text}>
                {workshopName}
              </ItemText>
            </Group>
          )}
          {organizationName && (
            <Group gap="xs">
              <FinePrint c="dimmed">
                {t("header.organization")}:
              </FinePrint>
              <ItemText fw={500} c={theme.other.layout.text}>
                {organizationName}
              </ItemText>
            </Group>
          )}
        </Stack>

        <Divider my="xs" color={theme.other.layout.lineLight} />

        <Stack gap={4}>
          {/* Contact */}
          {branding.contactUrl && (
          <UnstyledButton
            onClick={() => {
              window.open(branding.contactUrl, "_blank");
              onClose();
            }}
            py="sm"
            px="md"
            style={{
              borderRadius: "var(--mantine-radius-md)",
              color: theme.other.layout.text,
              display: "flex",
              alignItems: "center",
              gap: "8px",
            }}
          >
            <IconMail size={18} />
            <ItemText fw={500}>
              {t("header.contact")}
            </ItemText>
          </UnstyledButton>
          )}

          {/* Leave Workshop Mode */}
          <UnstyledButton
            onClick={handleExitWorkshopMode}
            py="sm"
            px="md"
            style={{
              borderRadius: "var(--mantine-radius-md)",
              color: theme.colors.red[6],
              display: "flex",
              alignItems: "center",
              gap: "8px",
            }}
          >
            <IconLogout size={18} />
            <ItemText fw={500}>
              {t("header.leaveWorkshopMode")}
            </ItemText>
          </UnstyledButton>
        </Stack>

        <Divider my="xs" color={theme.other.layout.lineLight} />

        <Group px="lg" justify="space-between">
          <VersionDisplay darkMode />
          <LanguageSwitcher variant="compact" />
        </Group>
      </Box>
    </Box>
  );
}
