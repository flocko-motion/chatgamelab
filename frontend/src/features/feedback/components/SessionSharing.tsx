import { useId } from "react";
import { Checkbox, Input, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { TextWithLinks } from "@components/TextWithLinks";
import { HelperText } from "@components/typography";
import type { FeedbackWriting } from "../hooks/useFeedbackWriting";
import classes from "./SessionSharing.module.css";

/** Sharing the session with the feedback: a block of its own, so it doesn't read as an answer to a question. */
export function SessionSharing({ writing }: { writing: FeedbackWriting }) {
  const { t } = useTranslation("common");
  const { draft, consentText } = writing;
  const { includeSession, consent } = draft.draft;
  const titleId = useId();
  const consentNeeded = t("feedback.player.consentNeeded", { option: t("feedback.player.includeSession") });

  return (
    <Stack gap="md" className={classes.block} role="group" aria-labelledby={titleId}>
      <Stack gap={4}>
        <Input.Label id={titleId} labelElement="div" size="md">
          {t("feedback.player.shareTitle")}
        </Input.Label>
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
          description={draft.consentMissing ? undefined : consentNeeded}
          error={draft.consentMissing && consentNeeded}
          checked={consent}
          onChange={(e) => draft.setConsent(e.currentTarget.checked)}
        />
      )}
    </Stack>
  );
}
