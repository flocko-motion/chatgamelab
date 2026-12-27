---
id: settings-save
applies_to:
  - "frontend/src/**/*.tsx"
  - "frontend/src/**/*.ts"
excludes:
  - "frontend/src/common/components/SettingField/**"
  - "frontend/src/common/hooks/useSettings.ts"
  - "frontend/src/api/generated/**"
  - "frontend/src/i18n/**"
trigger: "adds or changes a setting, or a form or dialog that saves what the user edits"
---

# A setting shows what is unsaved and what was saved

For the user: a Save button wants to be pressed; without one, it is taken
care of.

| Where | How it saves |
|---|---|
| Ordinary setting | by itself: a switch or select at once, a text on leaving the field |
| Setting where a slip has consequences (a youth-protection rule, the public page's address) | its own Save and Cancel, shown while it has unsaved changes |
| Form or dialog (game editor, profile, key budget) | one Save for the whole form |

- **Settings use the shared parts**: `useSetting` (one setting) or
  `useSettings` (a small form with one Save) from `common/hooks/useSettings`,
  shown by `SettingField` (texts), `SettingSwitch` and `SettingChoice`
  (selects, chips) from `@components/SettingField`. A form's fields are
  `inForm`, with one `SettingSaveRow` below them. They show unsaved, saving,
  saved and failed at the setting itself.
- **A form or dialog frames what was changed**: each field sits in a
  `ChangedField` from the same place.
- **A failure shows at its setting**, with the reason, and a text is kept.
  `onSave` rejects when saving fails, and its mutation opens no error dialog
  beside that.
- **A save sends only what changed**; the server keeps the rest.
- **Leaving asks first** while something waits for its Save or could not be
  saved. The hooks see to it for navigation in the app and closing the
  browser tab. What switches a tab in component state or closes a dialog
  around settings asks `useConfirmLeave`; a form with a state of its own
  reports to `useUnsavedChanges`. A small dialog's Cancel is an answer
  already and discards without asking.

```tsx
// Bad: saves silently, a failure goes unseen
<Textarea defaultValue={rule} onBlur={(e) => update.mutate({ rule: e.currentTarget.value })} />

// Good
const rule = useSetting({ stored, onSave: (text) => update.mutateAsync({ rule: text }), savesOn: "button" });
<SettingField setting={rule}>
  {(input) => <Textarea {...input} label={…} onChange={(e) => rule.change(e.currentTarget.value)} />}
</SettingField>

<SettingSwitch label={…} stored={isPaused} onSave={(on) => update.mutateAsync({ isPaused: on })} />
```
