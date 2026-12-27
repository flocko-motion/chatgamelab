import { Stack, Group, TextInput, Paper } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { TextButton, DeleteIconButton } from "@components/buttons";
import { HelperText, FinePrint, ItemText } from "@components/typography";
import { useTranslation } from "react-i18next";
import { useMemo } from "react";
import { lockedUnless } from "../lib/locked";

interface StatusField {
  name: string;
  value: string;
}

interface StatusFieldsEditorProps {
  value: string;
  onChange: (value: string) => void;
  readOnly?: boolean;
  /** No adding beyond this many values; more already there stay. */
  max?: number;
  /** Says why there is no adding once max is reached. */
  maxHint?: string;
}

function parseStatusFields(jsonString: string): StatusField[] {
  if (!jsonString.trim()) return [];
  try {
    const parsed = JSON.parse(jsonString);
    if (Array.isArray(parsed)) {
      return parsed
        .filter(
          (item): item is StatusField =>
            typeof item === "object" &&
            item !== null &&
            typeof item.name === "string" &&
            typeof item.value === "string",
        )
        .map((item) => ({
          name: item.name,
          value:
            typeof item.value === "string" ? item.value : String(item.value),
        }));
    }
  } catch {
    // Invalid JSON, return empty
  }
  return [];
}

function stringifyStatusFields(fields: StatusField[]): string {
  if (fields.length === 0) return "";
  return JSON.stringify(fields);
}

export function StatusFieldsEditor({
  value,
  onChange,
  readOnly = false,
  max,
  maxHint,
}: StatusFieldsEditorProps) {
  const { t } = useTranslation("common");

  // Parse fields from value - fully controlled by parent
  const fields = useMemo(() => parseStatusFields(value), [value]);

  const handleFieldNameChange = (index: number, newName: string) => {
    const updated = [...fields];
    updated[index] = { ...updated[index], name: newName };
    onChange(stringifyStatusFields(updated));
  };

  const handleFieldValueChange = (index: number, newValue: string) => {
    const updated = [...fields];
    updated[index] = { ...updated[index], value: newValue };
    onChange(stringifyStatusFields(updated));
  };

  const handleAddField = () => {
    const updated = [...fields, { name: "", value: "" }];
    onChange(stringifyStatusFields(updated));
  };

  const handleRemoveField = (index: number) => {
    const updated = fields.filter((_, i) => i !== index);
    onChange(stringifyStatusFields(updated));
  };

  return (
    <Stack gap="xs">
      <ItemText fw={500}>
        {t("games.editFields.statusFields")}
      </ItemText>

      <FinePrint c="dimmed">
        {t("games.editFields.statusFieldsHint")}
      </FinePrint>

      <Stack gap="xs">
        {fields.length === 0 ? (
          <Paper p="sm" withBorder>
            <HelperText c="dimmed" ta="center">
              {t("games.statusFieldsEditor.noFields")}
            </HelperText>
          </Paper>
        ) : (
          fields.map((field, index) => (
            <Paper key={index} p="xs" withBorder>
              <Group gap="xs" align="flex-end" wrap="nowrap">
                <TextInput
                  placeholder={t("games.statusFieldsEditor.namePlaceholder")}
                  value={field.name}
                  onChange={(e) => handleFieldNameChange(index, e.target.value)}
                  style={{ flex: 1 }}
                  {...lockedUnless(!readOnly)}
                />
                <TextInput
                  placeholder={t("games.statusFieldsEditor.valuePlaceholder")}
                  value={field.value}
                  onChange={(e) =>
                    handleFieldValueChange(index, e.target.value)
                  }
                  style={{ flex: 1 }}
                  {...lockedUnless(!readOnly)}
                />
                {!readOnly && (
                  <DeleteIconButton
                    onClick={() => handleRemoveField(index)}
                    aria-label={t("delete")}
                  />
                )}
              </Group>
            </Paper>
          ))
        )}
        {!readOnly && max !== undefined && fields.length >= max && maxHint && (
          <HelperText ta="center">{maxHint}</HelperText>
        )}
        {!readOnly && (max === undefined || fields.length < max) && (
          <TextButton
            size="xs"
            onClick={handleAddField}
            leftSection={<IconPlus size={14} />}
          >
            {t("games.statusFieldsEditor.addField")}
          </TextButton>
        )}
      </Stack>
    </Stack>
  );
}
