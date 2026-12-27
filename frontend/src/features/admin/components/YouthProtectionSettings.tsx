import { ActionIcon, Badge, Group, Textarea, Tooltip } from "@mantine/core";
import { IconArrowBackUp, IconShieldLock } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { FieldSize } from "@components/FieldSize";
import { SettingField, SettingSaveRow } from "@components/SettingField";
import { RULE_LEVELS, type ServerSettingsState } from "../hooks/useServerSettings";
import { useSiteRules } from "../hooks/useSiteRules";
import { SettingsCard } from "./SettingsCard";

/**
 * The site's youth-protection rules per age group, for the admin: each is
 * the site's default until the admin changes it, and goes back to it. One
 * Save stores them all.
 */
export function YouthProtectionSettings({ state }: { state: ServerSettingsState }) {
  const { t } = useTranslation("common");
  const form = useSiteRules(state);

  return (
    <FieldSize compact>
      <SettingsCard
        icon={<IconShieldLock size={20} />}
        title={t("serverSettings.constraints.title")}
        description={t("serverSettings.constraints.description")}
      >
        {RULE_LEVELS.map((level) => {
          const { setting, changed, reset } = form.rule(level);
          return (
            <SettingField key={level} setting={setting} inForm>
              {(input) => (
                <Textarea
                  {...input}
                  label={
                    <Group gap="xs" component="span">
                      {t(`serverSettings.constraints.${level}Label`)}
                      {changed && (
                        <Badge size="xs" variant="light" color="accent">
                          {t("serverSettings.constraints.changed")}
                        </Badge>
                      )}
                    </Group>
                  }
                  description={t(`serverSettings.constraints.${level}Hint`)}
                  minRows={3}
                  maxRows={6}
                  autosize
                  maxLength={500}
                  onChange={(event) => setting.change(event.currentTarget.value)}
                  rightSectionPointerEvents="all"
                  rightSection={
                    changed && (
                      <Tooltip label={t("serverSettings.constraints.reset")} withArrow>
                        <ActionIcon
                          variant="subtle"
                          color="gray"
                          size="sm"
                          aria-label={t("serverSettings.constraints.reset")}
                          disabled={form.saving}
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
        })}
        {form.unsaved && (
          <SettingSaveRow saving={form.saving} onSave={() => void form.save()} onDiscard={form.discard} />
        )}
      </SettingsCard>
    </FieldSize>
  );
}
