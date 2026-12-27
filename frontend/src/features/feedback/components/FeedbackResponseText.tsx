import { Skeleton, Stack, Tabs } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { useFeedbackResponse } from "@/api/hooks";
import type { FeedbackResponseDetailView } from "@/api/types";
import { BodyText, ErrorText, HelperText, Label } from "@components/typography";
import classes from "./FeedbackResponseText.module.css";

/** One response as text: its answers, and transcript and log where the session was shared; a debug snapshot has only those two. */
export function FeedbackResponseText({ id }: { id: string }) {
  const { t } = useTranslation("common");
  const { data: response, isLoading } = useFeedbackResponse(id);

  if (isLoading) return <Skeleton height={80} radius="md" />;
  if (!response) return <ErrorText>{t("feedback.responses.loadError")}</ErrorText>;
  if (!response.sessionShared) return <Answers answers={response.answers} />;
  return (
    <Tabs defaultValue={response.form ? "answers" : "transcript"} keepMounted={false}>
      <Tabs.List>
        {response.form && (
          <Tabs.Tab value="answers">{t("feedback.responses.answers")}</Tabs.Tab>
        )}
        <Tabs.Tab value="transcript">{t("feedback.responses.transcript")}</Tabs.Tab>
        <Tabs.Tab value="log">{t("feedback.responses.log")}</Tabs.Tab>
      </Tabs.List>
      <Tabs.Panel value="answers" pt="sm">
        <Answers answers={response.answers} />
      </Tabs.Panel>
      <Tabs.Panel value="transcript" pt="sm">
        <pre className={classes.session}>{response.transcript}</pre>
      </Tabs.Panel>
      <Tabs.Panel value="log" pt="sm">
        <pre className={classes.session}>{response.log}</pre>
      </Tabs.Panel>
    </Tabs>
  );
}

function Answers({ answers }: Pick<FeedbackResponseDetailView, "answers">) {
  const { t } = useTranslation("common");
  if (answers.length === 0) return <HelperText>{t("feedback.responses.noAnswers")}</HelperText>;
  return (
    <Stack gap="sm">
      {answers.map((a) => (
        <div key={a.questionId}>
          <Label>{a.question}</Label>
          <div className={classes.answer}>
            <BodyText size="sm">{a.values.join("\n")}</BodyText>
          </div>
        </div>
      ))}
    </Stack>
  );
}
