import { Group } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, CancelButton } from "@components/buttons";
import { HelperText } from "@components/typography";

interface SettingSaveRowProps {
  saving: boolean;
  onSave: () => void;
  onDiscard: () => void;
}

/** "Unsaved", Cancel and Save, for a setting or a small form while it has unsaved changes. */
export function SettingSaveRow({ saving, onSave, onDiscard }: SettingSaveRowProps) {
  const { t } = useTranslation("common");
  return (
    <Group gap="xs" mt="xs" justify="flex-end">
      <HelperText>{t("settingField.unsaved")}</HelperText>
      <CancelButton size="xs" onClick={onDiscard} disabled={saving}>
        {t("cancel")}
      </CancelButton>
      <ActionButton size="xs" onClick={onSave} loading={saving}>
        {t("save")}
      </ActionButton>
    </Group>
  );
}
