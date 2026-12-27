import { Chip, Group, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { BodyText } from "@components/typography";
import { useRuleSuggestions } from "@/common/hooks/useRuleSuggestions";

interface RuleSuggestionsProps {
  value: string;
  onPick: (rule: string) => void;
  /** Names the choice of no rule of one's own, where another rule then applies. */
  inheritLabel?: string;
  disabled?: boolean;
}

/** The suggested youth-protection rules by age, one click each: the text goes into the field beside them. */
export function RuleSuggestions({ value, onPick, inheritLabel, disabled }: RuleSuggestionsProps) {
  const { t } = useTranslation("auth");
  const suggestions = useRuleSuggestions();
  const choices = [...(inheritLabel ? [{ label: inheritLabel, text: "" }] : []), ...suggestions];
  if (choices.length === 0) return null;

  return (
    <Stack gap="xs">
      <BodyText size="sm" fw={500}>
        {t("organizationRegistration.youthProtection.suggestionsLabel")}
      </BodyText>
      <Group gap="xs">
        {choices.map((s) => (
          <Chip key={s.label} size="xs" checked={value === s.text} disabled={disabled} onChange={() => onPick(s.text)}>
            {s.label}
          </Chip>
        ))}
      </Group>
    </Stack>
  );
}
