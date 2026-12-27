import { useNavigate } from "@tanstack/react-router";
import {
  Alert,
  Card,
  Container,
  Group,
  Stack,
  TextInput,
} from "@mantine/core";
import { IconAlertCircle, IconArrowRight } from "@tabler/icons-react";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { HelperText, SectionTitle } from "@components/typography";
import { ActionButton } from "@/common/components/buttons/ActionButton";
import { LanguageSwitcher } from "@/common/components/LanguageSwitcher";
import { ROUTES } from "@/common/routes/routes";
import { buildShareUrl } from "@/common/lib/url";
import { guestLogin, type GuestLoginResult } from "@/providers/AuthProvider";
import {
  INVITE_WORD_COUNT,
  GUEST_WORD_COUNT,
  inviteLinkPath,
  normalizeWordToken,
  toGuestToken,
  wordCount,
} from "@/common/lib/wordToken";

/** What a failed sign-in with a code tells the Guest. */
const LOGIN_FAILURE_MESSAGE: Record<Exclude<GuestLoginResult, "ok">, string> = {
  locked: "invites.errors.tokenLocked",
  inactive: "workshop.inactive.description",
  unknown: "enterCode.unknown",
  failed: "invites.errors.loadFailed",
};

interface EnterCodePageProps {
  /** From a short link /code/<words>: submitted once on arrival. */
  initialCode?: string;
}

/** One field for both codes: 3 words join a workshop, 4 words log back in. */
export function EnterCodePage({ initialCode }: EnterCodePageProps) {
  const { t } = useTranslation("common");
  const navigate = useNavigate();
  const [input, setInput] = useState(initialCode ?? "");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const submittedInitial = useRef(false);

  const submitCode = async (raw: string) => {
    const code = normalizeWordToken(raw);
    const words = wordCount(code);
    setError(null);

    if (words === INVITE_WORD_COUNT) {
      navigate({ to: inviteLinkPath(code), replace: !!initialCode });
      return;
    }
    if (words !== GUEST_WORD_COUNT) {
      setError(t("enterCode.wrongLength"));
      return;
    }

    setSubmitting(true);
    try {
      const result = await guestLogin(toGuestToken(code));
      if (result === "ok") {
        window.location.href = buildShareUrl(ROUTES.MY_WORKSHOP);
        return;
      }
      setError(t(LOGIN_FAILURE_MESSAGE[result]));
    } finally {
      setSubmitting(false);
    }
  };

  useEffect(() => {
    if (!initialCode || submittedInitial.current) return;
    submittedInitial.current = true;
    void submitCode(initialCode);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once per arrival
  }, [initialCode]);

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    void submitCode(input);
  };

  return (
    <Container size="xs" py="xl">
      <Stack gap="xl">
        <Group justify="flex-end">
          <LanguageSwitcher variant="subtle" />
        </Group>
        <Card shadow="sm" padding="xl" radius="md" withBorder>
          <form onSubmit={handleSubmit}>
            <Stack gap="md">
              <SectionTitle>{t("enterCode.title")}</SectionTitle>
              <HelperText c="dimmed">
                {t("enterCode.description")}
              </HelperText>
              <TextInput
                value={input}
                onChange={(e) => setInput(e.currentTarget.value)}
                placeholder={t("enterCode.placeholder")}
                // eslint-disable-next-line no-restricted-syntax -- the code is the one thing on this page
                size="lg"
                autoFocus
                autoComplete="off"
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                aria-label={t("enterCode.title")}
              />
              {error && (
                <Alert color="red" icon={<IconAlertCircle size={16} />}>
                  {error}
                </Alert>
              )}
              <ActionButton
                type="submit"
                loading={submitting}
                disabled={!input.trim()}
                rightSection={<IconArrowRight size={18} />}
              >
                {t("enterCode.submit")}
              </ActionButton>
            </Stack>
          </form>
        </Card>
      </Stack>
    </Container>
  );
}
