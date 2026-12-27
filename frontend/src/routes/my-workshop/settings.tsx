import { createFileRoute } from "@tanstack/react-router";
import { Container, Stack, Alert } from "@mantine/core";
import { IconAlertCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { HelperText, SectionTitle } from "@components/typography";
import { useAuth } from "@/providers/AuthProvider";
import { useWorkshopMode } from "@/providers/WorkshopModeProvider";
import { getUserInstitutionId, Role, hasRole } from "@/common/lib/roles";
import { SingleWorkshopSettings } from "@/features/my-organization/components/SingleWorkshopSettings";

export const Route = createFileRoute("/my-workshop/settings")({
  component: WorkshopSettingsPage,
});

function WorkshopSettingsPage() {
  const { t } = useTranslation();
  const { backendUser } = useAuth();
  const { isInWorkshopMode, activeWorkshopId, activeWorkshopName } =
    useWorkshopMode();

  const institutionId = getUserInstitutionId(backendUser);
  const isHead = hasRole(backendUser, Role.Head);
  const isStaff = hasRole(backendUser, Role.Staff);
  const canManageWorkshops = isHead || isStaff;

  // Not in workshop mode
  if (!isInWorkshopMode || !activeWorkshopId) {
    return (
      <Container size="xl" py="xl">
        <Alert
          icon={<IconAlertCircle size={16} />}
          title={t("error")}
          color="yellow"
        >
          {t("myWorkshop:settings.notInWorkshopMode")}
        </Alert>
      </Container>
    );
  }

  // No organization
  if (!institutionId) {
    return (
      <Container size="xl" py="xl">
        <Alert
          icon={<IconAlertCircle size={16} />}
          title={t("myOrganization.noOrganization")}
          color="yellow"
        >
          {t("myOrganization.noOrganizationDescription")}
        </Alert>
      </Container>
    );
  }

  // Not authorized
  if (!canManageWorkshops) {
    return (
      <Container size="xl" py="xl">
        <Alert
          icon={<IconAlertCircle size={16} />}
          title={t("error")}
          color="red"
        >
          {t("myOrganization.workshops.notAuthorized")}
        </Alert>
      </Container>
    );
  }

  return (
    <Container size="xl" py="xl">
      <Stack gap="lg">
        {/* Header */}
        <Stack gap={0}>
          <SectionTitle c="inherit">{t("myWorkshop:settings.title")}</SectionTitle>
          {activeWorkshopName && (
            <HelperText c="dimmed">
              {activeWorkshopName}
            </HelperText>
          )}
        </Stack>

        {/* Single workshop settings */}
        <SingleWorkshopSettings
          key={activeWorkshopId}
          workshopId={activeWorkshopId}
          institutionId={institutionId}
          institutionName={backendUser?.role?.institution?.name}
        />
      </Stack>
    </Container>
  );
}
