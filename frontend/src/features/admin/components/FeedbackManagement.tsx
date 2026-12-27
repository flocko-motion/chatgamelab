import { Container, Stack, Tabs } from "@mantine/core";
import { IconMessageCircle, IconSettings } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { PageTitle } from "@components/typography";
import { FeedbackResponses } from "@/features/feedback";
import { useFeedbackTabs } from "../hooks/useFeedbackTabs";
import { FeedbackSettings } from "./FeedbackSettings";

/** The admins' feedback: every response, the site's and every organisation's, and the site's forms and texts. */
export function FeedbackManagement() {
  const { t } = useTranslation(["common", "navigation"]);
  const { tab, setTab } = useFeedbackTabs();
  return (
    <Container size="xl" py="xl">
      <Stack gap="lg">
        <PageTitle>{t("navigation:orgFeedback")}</PageTitle>
        <Tabs value={tab} onChange={setTab} keepMounted={false}>
          <Tabs.List>
            <Tabs.Tab value="responses" leftSection={<IconMessageCircle size={16} />}>
              {t("feedback.forms.responses")}
            </Tabs.Tab>
            <Tabs.Tab value="settings" leftSection={<IconSettings size={16} />}>
              {t("settings")}
            </Tabs.Tab>
          </Tabs.List>
          <Tabs.Panel value="responses" pt="lg">
            <FeedbackResponses scope="all" />
          </Tabs.Panel>
          <Tabs.Panel value="settings" pt="lg">
            <FeedbackSettings />
          </Tabs.Panel>
        </Tabs>
      </Stack>
    </Container>
  );
}
