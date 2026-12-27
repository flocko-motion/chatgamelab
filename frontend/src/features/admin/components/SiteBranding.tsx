import { ActionIcon, Badge, Divider, Loader, SimpleGrid, Stack, TextInput, Tooltip } from "@mantine/core";
import { IconArrowBackUp, IconBrush } from "@tabler/icons-react";
import { Fragment } from "react";
import { useTranslation } from "react-i18next";
import { FieldSize } from "@components/FieldSize";
import { useSite } from "@/api/hooks";
import { SettingField } from "@components/SettingField";
import { Label } from "@components/typography";
import { BRANDING_GROUPS, useBrandingField, type BrandingField } from "../hooks/useBrandingField";
import { SettingsCard } from "./SettingsCard";

/** How the site presents itself (name, operator, links), for the admin. */
export function SiteBranding() {
  const { t } = useTranslation("common");
  const { isLoading } = useSite();

  return (
    <FieldSize compact>
      <SettingsCard
        icon={<IconBrush size={20} />}
        title={t("serverSettings.branding.title")}
        description={t("serverSettings.branding.description")}
      >
        {isLoading ? (
          <Loader size="sm" />
        ) : (
          BRANDING_GROUPS.map((group, i) => (
            <Fragment key={group.id}>
              {i > 0 && <Divider />}
              <Stack gap="sm">
                <Label>{t(`serverSettings.branding.groups.${group.id}`)}</Label>
                <SimpleGrid cols={{ base: 1, md: 2 }} spacing="md" verticalSpacing="sm">
                  {group.fields.map((field) => (
                    <BrandingInput key={field} field={field} />
                  ))}
                </SimpleGrid>
              </Stack>
            </Fragment>
          ))
        )}
      </SettingsCard>
    </FieldSize>
  );
}

/** One branding field: saved when it loses focus; a changed one can go back to its default. */
function BrandingInput({ field }: { field: BrandingField }) {
  const { t } = useTranslation("common");
  const { setting, default: def, changed, reset } = useBrandingField(field);

  return (
    <SettingField setting={setting}>
      {(input) => (
        <TextInput
          {...input}
          label={
            <>
              {t(`serverSettings.branding.fields.${field}`)}
              {changed && (
                <Badge ml="xs" size="xs" variant="light" color="accent">
                  {t("serverSettings.branding.changed")}
                </Badge>
              )}
            </>
          }
          placeholder={t("serverSettings.branding.hidden")}
          type={field === "supportEmail" ? "email" : field.endsWith("Url") ? "url" : "text"}
          onChange={(e) => setting.change(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") e.currentTarget.blur();
          }}
          rightSection={
            changed && (
              <Tooltip label={t("serverSettings.branding.resetTo", { value: def })} withArrow>
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  size="sm"
                  aria-label={t("serverSettings.branding.reset")}
                  // Keeps the focus in the field, so leaving it saves nothing first.
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={reset}
                >
                  <IconArrowBackUp size={16} />
                </ActionIcon>
              </Tooltip>
            )
          }
        />
      )}
    </SettingField>
  );
}
