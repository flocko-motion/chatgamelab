import { Radio, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { useUpdateUser } from "@/api/hooks";
import { SettingChoice } from "@components/SettingField";
import { AgeGroup } from "@/constants/ageGroup";
import { useAuth } from "@/providers/AuthProvider";

/** The caller's own age group, which decides their youth protection. */
export function AgeGroupSetting() {
  const { t } = useTranslation("auth");
  const { backendUser, refreshCaller } = useAuth();
  const updateUser = useUpdateUser({ callerShowsFailure: true });
  if (!backendUser) return null;

  const save = async (ageGroup: string) => {
    await updateUser.mutateAsync({ id: backendUser.id, request: { ageGroup } });
    await refreshCaller();
  };

  return (
    <SettingChoice stored={backendUser.ageGroup ?? ""} onSave={save}>
      {(value, pick) => (
        <Radio.Group
          label={t("ageGroup.label")}
          description={t("ageGroup.description")}
          value={value}
          onChange={pick}
        >
          <Stack gap="sm" mt="xs">
            <Radio value={AgeGroup.U13} label={t("ageGroup.u13")} description={t("ageGroup.u13Description")} />
            <Radio value={AgeGroup.U13P} label={t("ageGroup.u13p")} description={t("ageGroup.u13pDescription")} />
            <Radio value={AgeGroup.U18} label={t("ageGroup.u18")} description={t("ageGroup.u18Description")} />
          </Stack>
        </Radio.Group>
      )}
    </SettingChoice>
  );
}
