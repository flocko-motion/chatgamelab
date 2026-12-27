import { Stack, Textarea } from "@mantine/core";
import { FieldSize } from "@components/FieldSize";
import { SettingField } from "@components/SettingField";
import { useSetting } from "@/common/hooks/useSettings";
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
 * the text with its own Save, so a click on a suggestion never replaces a
 * rule by accident, and the suggestions.
 */
export function RuleEditor({ saved, onSave, label, description, placeholder, inheritLabel }: RuleEditorProps) {
  const rule = useSetting({ stored: saved, onSave, savesOn: "button", normalize: (text) => text.trim() });

  return (
    <Stack gap="sm">
      <FieldSize compact>
        <SettingField setting={rule}>
          {(input) => (
            <Textarea
              {...input}
              label={label}
              description={description}
              placeholder={placeholder}
              minRows={3}
              autosize
              maxLength={MAX_LENGTH}
              onChange={(event) => rule.change(event.currentTarget.value)}
            />
          )}
        </SettingField>
      </FieldSize>
      <RuleSuggestions value={rule.value} onPick={rule.change} inheritLabel={inheritLabel} disabled={rule.saving} />
    </Stack>
  );
}
