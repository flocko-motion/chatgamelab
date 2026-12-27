import {
  useApiKeys,
  useSetSystemFreeUseKey,
  useSystemSettings,
  useUpdateSystemSettings,
} from "@/api/hooks";

/** The site's age groups with a youth-protection rule of their own. */
export const RULE_LEVELS = ["u13", "u13p", "u18"] as const;
export type RuleLevel = (typeof RULE_LEVELS)[number];

const RULE_FIELD = {
  u13: "promptConstraintU13",
  u13p: "promptConstraintU13p",
  u18: "promptConstraintU18",
} as const;

/**
 * The site's settings for the admin: AI tiers, the free-use key, the
 * youth-protection rules and how long sessions are kept, with the admin's own
 * keys to choose the free-use key from.
 */
export function useServerSettings() {
  const { data: settings, isLoading: settingsLoading } = useSystemSettings();
  const { data: apiKeys, isLoading: keysLoading } = useApiKeys();
  const setFreeUseKey = useSetSystemFreeUseKey();
  const update = useUpdateSystemSettings();

  const keyOptions = (apiKeys?.apiKeys ?? []).map((key) => ({
    value: key.id!,
    label: `${key.name || ""} (${key.platform || ""})`,
  }));

  const byLevel = (value: (level: RuleLevel) => string | null | undefined) =>
    Object.fromEntries(RULE_LEVELS.map((level) => [level, value(level) ?? ""])) as Record<RuleLevel, string>;

  return {
    loading: settingsLoading || keysLoading,
    /** The youth-protection rules as they apply, and the site's defaults. */
    rules: byLevel((level) => settings?.[RULE_FIELD[level]]),
    ruleDefaults: byLevel((level) => settings?.promptConstraintDefaults?.[level]),
    /** Saves the rules given; the default text gives back the default. */
    saveRules: (rules: Partial<Record<RuleLevel, string>>) =>
      update.mutateAsync(
        Object.fromEntries(Object.entries(rules).map(([level, text]) => [RULE_FIELD[level as RuleLevel], text])),
      ),
    /** How long a session not played is kept, in hours; 0: for good. */
    retentionHours: (settings?.sessionRetentionHours ?? 48) as number | string,
    saveRetentionHours: (hours: number | string) => update.mutateAsync({ sessionRetentionHours: Number(hours) }),
    /** Sets a switch of the genres, a half's or an extra's, for new sessions. */
    saveSwitch: (id: string, on: boolean) => update.mutateAsync({ switches: { [id]: on } }),
    settings,
    keyOptions,
    hasFreeUseKey: !!settings?.freeUseApiKeyId,
    setFreeUseKey,
    update,
  };
}

export type ServerSettingsState = ReturnType<typeof useServerSettings>;
