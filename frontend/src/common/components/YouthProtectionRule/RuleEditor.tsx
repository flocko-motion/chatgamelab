import { Group, Stack, Textarea } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ActionButton, CancelButton } from "@components/buttons";
import { useRuleDraft } from "@/common/hooks/useRuleDraft";
import { RuleSuggestions } from "./RuleSuggestions";

/** The longest rule the server takes. */
const MAX_LENGTH = 200;

interface RuleEditorProps {
  /** The rule as stored, empty for none. */
  saved: string;
  onSave: (rule: string) => Promise<unknown>;
  label: string;
  description: string;
  placeholder: string;
  /** Names the choice of no rule of one's own, where another rule then applies. */
  inheritLabel?: string;
}

/**
 * A youth-protection rule in the settings of an organisation or a workshop:
 * the suggestions, the text, and Save once it changed, so a click on a
 * suggestion never replaces a rule by accident.
 */
export function RuleEditor({ saved, onSave, label, description, placeholder, inheritLabel }: RuleEditorProps) {
  const { t } = useTranslation("common");
  const rule = useRuleDraft(saved, onSave);

  return (
    <Stack gap="sm">
      <Textarea
        label={label}
        description={description}
        placeholder={placeholder}
        size="sm"
        minRows={3}
        autosize
        maxLength={MAX_LENGTH}
        value={rule.value}
        onChange={(event) => rule.change(event.currentTarget.value)}
        disabled={rule.saving}
      />
      <RuleSuggestions value={rule.value} onPick={rule.change} inheritLabel={inheritLabel} disabled={rule.saving} />
      {rule.changed && (
        <Group gap="sm">
          <ActionButton size="sm" onClick={rule.save} loading={rule.saving}>
            {t("save")}
          </ActionButton>
          <CancelButton onClick={rule.discard} disabled={rule.saving}>
            {t("cancel")}
          </CancelButton>
        </Group>
      )}
    </Stack>
  );
}
