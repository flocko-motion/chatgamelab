import { useSettings } from "@/common/hooks/useSettings";
import type { RuleLevel, ServerSettingsState } from "./useServerSettings";

/** The site's youth-protection rules as one small form: edited together, saved with one Save. */
export function useSiteRules({ rules, ruleDefaults, saveRules }: ServerSettingsState) {
  const form = useSettings<Record<RuleLevel, string>>({
    stored: rules,
    onSave: saveRules,
    savesOn: "button",
    // No text is the default, as the server has it.
    normalize: (level, text) => text.trim() || ruleDefaults[level],
  });

  const rule = (level: RuleLevel) => {
    const setting = form.field(level);
    return {
      setting,
      /** Differs from the site's default. */
      changed: !!setting.value.trim() && setting.value.trim() !== ruleDefaults[level],
      /** Puts the default into the field; Save stores it. */
      reset: () => setting.change(ruleDefaults[level]),
    };
  };

  return { rule, unsaved: form.unsaved, saving: form.saving, save: form.save, discard: form.discard };
}
