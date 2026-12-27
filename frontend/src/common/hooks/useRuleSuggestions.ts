import { useTranslation } from "react-i18next";
import { useDeclaration } from "@/api/hooks";

/** The label of a suggestion, worded so organisations of children find theirs. */
function suggestionLabelKey(minAge: number): string {
  if (minAge >= 18) return "organizationRegistration.youthProtection.suggestionAdults";
  if (minAge >= 14) return "organizationRegistration.youthProtection.suggestionTeens";
  return "organizationRegistration.youthProtection.suggestionChildren";
}

export interface RuleSuggestion {
  readonly label: string;
  readonly text: string;
}

/** The suggested youth-protection rules: the default from 13 and the age levels. None until the server answers. */
export function useRuleSuggestions(): readonly RuleSuggestion[] {
  const { t } = useTranslation("auth");
  const { data } = useDeclaration();
  if (!data) return [];
  return [
    ...(data.defaultPromptConstraint
      ? [{ text: data.defaultPromptConstraint, label: t("organizationRegistration.youthProtection.defaultOption") }]
      : []),
    ...data.youthProtectionSuggestions.map((s) => ({
      text: s.text,
      label: t(suggestionLabelKey(s.minAge), { age: s.minAge }),
    })),
  ];
}
