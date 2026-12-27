import { Stack, Textarea } from "@mantine/core";
import { IconForms, IconMessageCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { ErrorText } from "@components/typography";
import { FeedbackForms, FeedbackFormSelect, SITE_FORM_LIST } from "@/features/feedback";
import { FEEDBACK_TEXTS, useFeedbackSettings } from "../hooks/useFeedbackSettings";
import type { ServerSettingsState } from "../hooks/useServerSettings";
import { SettingsCard } from "./SettingsCard";

/** The site's feedback, for the admin: its forms, the active one, and the texts beside every form. */
export function FeedbackSettings({ state }: { state: ServerSettingsState }) {
  const { t } = useTranslation("common");
  const feedback = useFeedbackSettings(state);

  return (
    <Stack gap="lg">
      <SettingsCard
        icon={<IconMessageCircle size={20} />}
        title={t("serverSettings.feedback.title")}
        description={t("serverSettings.feedback.description")}
        busy={feedback.saving}
      >
        <FeedbackFormSelect
          label={t("serverSettings.feedback.activeForm")}
          description={t("serverSettings.feedback.activeFormHint")}
          filter="site"
          value={feedback.activeFormId ?? null}
          onChange={feedback.setActiveForm}
          disabled={feedback.saving}
        />
        {FEEDBACK_TEXTS.map((key) => (
          <Textarea
            key={`${key}-${feedback.text(key)}`}
            label={t(`serverSettings.feedback.${key}`)}
            description={t(`serverSettings.feedback.${key}Hint`)}
            placeholder={feedback.defaultText(key)}
            defaultValue={feedback.text(key)}
            onBlur={(e) => feedback.setText(key, e.currentTarget.value)}
            size="sm"
            autosize
            minRows={2}
          />
        ))}
        {feedback.failed && <ErrorText>{t("serverSettings.feedback.saveFailed")}</ErrorText>}
      </SettingsCard>

      <SettingsCard
        icon={<IconForms size={20} />}
        title={t("serverSettings.feedback.forms")}
        description={t("serverSettings.feedback.formsHint")}
      >
        <FeedbackForms preset={SITE_FORM_LIST} activeId={feedback.activeFormId} compact />
      </SettingsCard>
    </Stack>
  );
}
