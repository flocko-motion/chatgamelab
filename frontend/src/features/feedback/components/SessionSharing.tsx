import { Checkbox, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { TextWithLinks } from "@components/TextWithLinks";
import { CardTitle, HelperText } from "@components/typography";
import type { FeedbackWriting } from "../hooks/useFeedbackWriting";
import classes from "./SessionSharing.module.css";

/** Sharing the session with the feedback: a block of its own, so it doesn't read as an answer to a question. */
export function SessionSharing({ writing }: { writing: FeedbackWriting }) {
  const { t } = useTranslation("common");
  const { draft, consentText } = writing;
  const { includeSession, consent } = draft.draft;

  return (
    <Stack gap="md" className={classes.block}>
      <Stack gap={4}>
        <CardTitle>{t("feedback.player.shareTitle")}</CardTitle>
        <HelperText c="gray.7">{t("feedback.player.shareHint")}</HelperText>
      </Stack>
      <Checkbox
        label={t("feedback.player.includeSession")}
        checked={includeSession}
        onChange={(e) => draft.setIncludeSession(e.currentTarget.checked)}
      />
      {includeSession && (
        <Checkbox
          ml={{ base: 0, sm: "xl" }}
          label={<TextWithLinks size="sm">{consentText}</TextWithLinks>}
          description={t("feedback.player.consentNeeded")}
          checked={consent}
          onChange={(e) => draft.setConsent(e.currentTarget.checked)}
        />
      )}
    </Stack>
  );
}
