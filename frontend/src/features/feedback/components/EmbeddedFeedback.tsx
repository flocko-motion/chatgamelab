import { Center, Loader, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { BodyText, ErrorText, SectionTitle } from "@components/typography";
import { useEmbeddedFeedback } from "../hooks/useEmbeddedFeedback";
import { FeedbackFields } from "./FeedbackFields";

interface EmbeddedFeedbackProps {
  sessionId: string;
  /** The game's language; the browser's otherwise. */
  language?: string;
}

/**
 * The feedback form as a page of its own, with nothing around it: an embedded
 * game shows it in a layer, which closes it (frontend/engine/src/ui/feedback.ts).
 */
export function EmbeddedFeedback({ sessionId, language }: EmbeddedFeedbackProps) {
  const { t } = useTranslation("common");
  const { writing, saved, onSaved } = useEmbeddedFeedback(sessionId, language);

  if (saved) {
    return (
      <Center p="xl">
        <BodyText>{t("feedback.player.thanks")}</BodyText>
      </Center>
    );
  }
  if (writing.unavailable || (writing.feedback && !writing.form)) {
    return (
      <Center p="xl">
        <ErrorText>{t("feedback.responses.loadError")}</ErrorText>
      </Center>
    );
  }
  if (!writing.form) {
    return (
      <Center p="xl">
        <Loader />
      </Center>
    );
  }
  return (
    <Stack gap="md" px="md" pb="md" maw="40rem" mx="auto">
      <SectionTitle>{t("feedback.player.title")}</SectionTitle>
      <FeedbackFields writing={writing} trigger="button" onSaved={onSaved} />
    </Stack>
  );
}
