import { Container, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { PageTitle } from "@components/typography";
import { FeedbackResponses } from "./FeedbackResponses";

/** The admins' feedback: every response, the site's and every organisation's. */
export function FeedbackPage() {
  const { t } = useTranslation("navigation");
  return (
    <Container size="xl" py="xl">
      <Stack gap="lg">
        <PageTitle>{t("orgFeedback")}</PageTitle>
        <FeedbackResponses scope="all" />
      </Stack>
    </Container>
  );
}
