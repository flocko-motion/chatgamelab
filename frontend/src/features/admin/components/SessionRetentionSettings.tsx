import { NumberInput } from "@mantine/core";
import { IconClockHour4 } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { FieldSize } from "@components/FieldSize";
import { SettingField } from "@components/SettingField";
import { useSetting } from "@/common/hooks/useSettings";
import type { ServerSettingsState } from "../hooks/useServerSettings";
import { SettingsCard } from "./SettingsCard";

/** How long the site keeps a session not played, in hours, for the admin; 0 keeps every session. */
export function SessionRetentionSettings({ state }: { state: ServerSettingsState }) {
  const { t } = useTranslation("common");
  const hours = useSetting({
    stored: state.retentionHours,
    onSave: state.saveRetentionHours,
    savesOn: "leave",
    // Emptied, the field goes back to what is stored.
    normalize: (value) => (value === "" ? state.retentionHours : Number(value)),
  });

  return (
    <FieldSize compact>
      <SettingsCard
        icon={<IconClockHour4 size={20} />}
        title={t("serverSettings.sessionRetention.title")}
        description={t("serverSettings.sessionRetention.description")}
      >
        <SettingField setting={hours} width={160}>
          {(input) => (
            <NumberInput
              {...input}
              label={t("serverSettings.sessionRetention.label")}
              description={t("serverSettings.sessionRetention.hint")}
              min={0}
              step={1}
              allowDecimal={false}
              allowNegative={false}
              onChange={hours.change}
              inputWrapperOrder={["label", "input", "description", "error"]}
            />
          )}
        </SettingField>
      </SettingsCard>
    </FieldSize>
  );
}
