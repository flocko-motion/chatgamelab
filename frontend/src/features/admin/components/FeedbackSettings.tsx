import { Group, Loader, Stack, Textarea } from "@mantine/core";
import { IconForms, IconMessageCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { FieldSize } from "@components/FieldSize";
import { SettingChoice, SettingField } from "@components/SettingField";
import { FeedbackForms, FeedbackFormSelect, SITE_FORM_LIST } from "@/features/feedback";
import { FEEDBACK_TEXTS, useActiveFeedbackForm, useFeedbackText, type FeedbackText } from "../hooks/useFeedbackSettings";
import { useServerSettings } from "../hooks/useServerSettings";
import { SettingsCard } from "./SettingsCard";

/** The site's feedback, for the admin: its forms, the active one, and the texts beside every form. */
export function FeedbackSettings() {
  const { t } = useTranslation("common");
  const state = useServerSettings();
  const activeForm = useActiveFeedbackForm(state);

  if (state.loading) {
    return (
      <Group justify="center" py="xl">
        <Loader />
      </Group>
    );
  }

  return (
    <Stack gap="lg">
      <FieldSize compact>
        <SettingsCard
          icon={<IconMessageCircle size={20} />}
          title={t("serverSettings.feedback.title")}
          description={t("serverSettings.feedback.description")}
        >
          <SettingChoice stored={activeForm.formId} onSave={activeForm.save}>
            {(formId, pick) => (
              <FeedbackFormSelect
                label={t("serverSettings.feedback.activeForm")}
                description={t("serverSettings.feedback.activeFormHint")}
                filter="site"
                value={formId}
                onChange={pick}
              />
            )}
          </SettingChoice>
          {FEEDBACK_TEXTS.map((key) => (
            <FeedbackTextField key={key} name={key} stored={state.settings?.feedback?.[key] ?? ""} />
          ))}
        </SettingsCard>
      </FieldSize>

      <SettingsCard
        icon={<IconForms size={20} />}
        title={t("serverSettings.feedback.forms")}
        description={t("serverSettings.feedback.formsHint")}
      >
        <FeedbackForms preset={SITE_FORM_LIST} activeId={activeForm.formId ?? undefined} compact />
      </SettingsCard>
    </Stack>
  );
}

/** One text beside every form: saved when it loses focus. */
function FeedbackTextField({ name, stored }: { name: FeedbackText; stored: string }) {
  const { t } = useTranslation("common");
  const { setting, defaultText } = useFeedbackText(name, stored);
  return (
    <SettingField setting={setting}>
      {(input) => (
        <Textarea
          {...input}
          label={t(`serverSettings.feedback.${name}`)}
          description={t(`serverSettings.feedback.${name}Hint`)}
          placeholder={defaultText}
          onChange={(e) => setting.change(e.currentTarget.value)}
          autosize
          minRows={2}
        />
      )}
    </SettingField>
  );
}
