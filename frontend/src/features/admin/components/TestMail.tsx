import { Alert, Group, Stack, TextInput } from "@mantine/core";
import { IconAlertCircle, IconCheck, IconSend } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { GenericButtonWithText } from "@components/buttons";
import { HelperText } from "@components/typography";
import type { TestMailResult, useTestMail } from "../hooks/useTestMail";

/** Sends a test mail through the stored mail settings and says how it went. */
export function TestMail({ test, disabled }: { test: ReturnType<typeof useTestMail>; disabled: boolean }) {
  const { t } = useTranslation("common");

  return (
    <Stack gap="xs">
      <Group align="flex-end" gap="sm">
        <TextInput
          style={{ flex: "1 1 16rem" }}
          label={t("serverSettings.mail.test.to")}
          description={t("serverSettings.mail.test.hint")}
          type="email"
          value={test.to}
          onChange={(e) => test.setTo(e.currentTarget.value)}
        />
        <GenericButtonWithText
          icon={<IconSend size={14} />}
          variant="default"
          size="sm"
          onClick={test.send}
          disabled={disabled || !test.to.trim()}
          loading={test.sending}
        >
          {t("serverSettings.mail.test.send")}
        </GenericButtonWithText>
      </Group>
      {test.result && !test.sending && <Result result={test.result} />}
    </Stack>
  );
}

function Result({ result }: { result: TestMailResult }) {
  const { t } = useTranslation("common");
  if ("sentTo" in result) {
    return (
      <Alert color="green" icon={<IconCheck size={16} />}>
        {t("serverSettings.mail.test.sent", { address: result.sentTo })}
      </Alert>
    );
  }
  return (
    <Alert color="red" icon={<IconAlertCircle size={16} />}>
      {result.step ? t(`serverSettings.mail.test.step.${result.step}`) : t("serverSettings.mail.test.notSent")}
      {result.reason && <HelperText>{result.reason}</HelperText>}
    </Alert>
  );
}
