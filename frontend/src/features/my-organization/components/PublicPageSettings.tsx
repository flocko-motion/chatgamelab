import { useState } from "react";
import {
  Alert,
  Anchor,
  Button,
  Card,
  Group,
  Stack,
  TextInput,
  Textarea,
} from "@mantine/core";
import {
  IconAlertTriangle,
  IconDeviceFloppy,
  IconExternalLink,
  IconQrcode,
  IconWorld,
} from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { FinePrint, ItemText } from "@components/typography";
import type { WorkshopView } from "@/api/types";
import { FieldSize } from "@components/FieldSize";
import { SettingField, SettingSwitch } from "@components/SettingField";
import { PublicPageQrOverlay } from "@components/share";
import { buildShareUrl } from "@/common/lib/url";
import {
  PUBLIC_DESCRIPTION_MAX_LENGTH,
  PUBLIC_SLUG_MAX_LENGTH,
  PUBLIC_WORKSHOP_PREFIX,
  publicWorkshopPath,
} from "@/common/lib/publicWorkshop";
import { usePublicPage } from "../hooks/usePublicPage";
import type { WorkshopSettingsChange } from "../hooks/useWorkshopSettings";
import { ConfirmationModal } from "./ConfirmationModal";
import { PublicPageLinksEditor } from "./PublicPageLinksEditor";

interface PublicPageSettingsProps {
  workshop: WorkshopView;
  /** Saves what changed of the workshop; rejects when it fails. */
  onSave: (change: WorkshopSettingsChange) => Promise<unknown>;
}

/** The "Öffentliche Seite" section of the workshop settings. */
export function PublicPageSettings({ workshop, onSave }: PublicPageSettingsProps) {
  const { t } = useTranslation("common");
  const { address, description, confirmation } = usePublicPage(workshop, onSave);
  const [shareOpen, setShareOpen] = useState(false);
  const savedSlug = workshop.publicSlug ?? "";
  const url = buildShareUrl(publicWorkshopPath(savedSlug));

  return (
    <Card
      padding="md"
      radius="md"
      withBorder
      bg="var(--mantine-color-blue-0)"
      style={{ borderColor: "var(--mantine-color-blue-3)" }}
    >
      <Stack gap="sm">
        <Group gap="xs">
          <IconWorld size={16} color="var(--mantine-color-blue-7)" />
          <ItemText fw={600} c="blue.8">
            {t("myOrganization.publicPage.title")}
          </ItemText>
        </Group>
        <FinePrint c="dimmed">
          {t("myOrganization.publicPage.description")}
        </FinePrint>
        <Alert
          color="yellow"
          variant="light"
          icon={<IconAlertTriangle size={16} />}
          p="xs"
        >
          <FinePrint c="inherit">{t("games.privacyHint")}</FinePrint>
        </Alert>

        <SettingSwitch
          label={t("myOrganization.publicPage.enabled")}
          description={t("myOrganization.publicPage.enabledHint")}
          stored={workshop.public || false}
          onSave={(on) => onSave({ public: on })}
        />

        <FieldSize compact>
          <SettingField setting={address} onSave={confirmation.request}>
            {(input) => (
              <TextInput
                {...input}
                label={t("myOrganization.publicPage.link")}
                description={t("myOrganization.publicPage.linkHint")}
                inputWrapperOrder={["label", "input", "description", "error"]}
                leftSection={
                  <FinePrint c="dimmed" pl={8} style={{ whiteSpace: "nowrap" }}>
                    {PUBLIC_WORKSHOP_PREFIX}
                  </FinePrint>
                }
                leftSectionWidth={32}
                maxLength={PUBLIC_SLUG_MAX_LENGTH}
                onChange={(e) => address.change(e.currentTarget.value)}
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
              />
            )}
          </SettingField>

          <SettingField setting={description}>
            {(input) => (
              <Textarea
                {...input}
                label={t("myOrganization.publicPage.text")}
                description={t("myOrganization.publicPage.textHint")}
                minRows={3}
                maxRows={10}
                autosize
                maxLength={PUBLIC_DESCRIPTION_MAX_LENGTH}
                onChange={(e) => description.change(e.currentTarget.value)}
              />
            )}
          </SettingField>
        </FieldSize>

        <PublicPageLinksEditor
          links={workshop.publicLinks ?? []}
          onSave={(links) => onSave({ publicLinks: links })}
          key={`public-links-${workshop.id}-${JSON.stringify(workshop.publicLinks ?? [])}`}
        />

        <Group gap="sm">
          <Button
            size="xs"
            variant="light"
            leftSection={<IconQrcode size={16} />}
            onClick={() => setShareOpen(true)}
            disabled={!savedSlug}
          >
            {t("myOrganization.publicPage.showLink")}
          </Button>
          {workshop.public && savedSlug && (
            <FinePrint component="span">
              <Anchor href={url} target="_blank" rel="noopener" inherit>
                <Group gap={4}>
                  <IconExternalLink size={14} />
                  {t("myOrganization.publicPage.open")}
                </Group>
              </Anchor>
            </FinePrint>
          )}
        </Group>
        {!workshop.public && (
          <FinePrint c="dimmed">
            {t("myOrganization.publicPage.offHint")}
          </FinePrint>
        )}
      </Stack>

      <ConfirmationModal
        opened={confirmation.opened}
        onClose={confirmation.close}
        onConfirm={confirmation.confirm}
        title={t("myOrganization.publicPage.changeLinkTitle")}
        message={t("myOrganization.publicPage.changeLinkMessage", { url: confirmation.url })}
        warning={t("myOrganization.publicPage.changeLinkWarning")}
        confirmIcon={<IconDeviceFloppy size={16} />}
        confirmColor="blue"
      />

      <PublicPageQrOverlay
        opened={shareOpen}
        onClose={() => setShareOpen(false)}
        slug={savedSlug}
      />
    </Card>
  );
}
