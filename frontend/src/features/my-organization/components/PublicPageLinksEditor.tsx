import { useState } from "react";
import {
  ActionIcon,
  Button,
  Card,
  Group,
  Stack,
  TextInput,
  Tooltip,
} from "@mantine/core";
import {
  IconArrowDown,
  IconArrowUp,
  IconDeviceFloppy,
  IconPlus,
  IconTrash,
} from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { FinePrint, ItemText } from "@components/typography";
import { FieldSize } from "@components/FieldSize";
import { ChangedField } from "@components/SettingField";
import type { PublicWorkshopLink } from "@/api/types";
import { useUnsavedChanges } from "@/common/hooks/useUnsavedChanges";
import { PUBLIC_LINKS_MAX } from "@/common/lib/publicWorkshop";

interface PublicPageLinksEditorProps {
  links: PublicWorkshopLink[];
  onSave: (links: PublicWorkshopLink[]) => Promise<unknown>;
}

const EMPTY: PublicWorkshopLink = { title: "", description: "", url: "" };

/** Further reading shown below the games on the public page. */
export function PublicPageLinksEditor({
  links,
  onSave,
}: PublicPageLinksEditorProps) {
  const { t } = useTranslation("common");
  const [rows, setRows] = useState<PublicWorkshopLink[]>(links);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const edit = (index: number, patch: Partial<PublicWorkshopLink>) =>
    setRows(rows.map((row, i) => (i === index ? { ...row, ...patch } : row)));

  const move = (index: number, to: number) => {
    const next = [...rows];
    [next[index], next[to]] = [next[to], next[index]];
    setRows(next);
  };

  const save = async () => {
    setSaving(true);
    try {
      await onSave(rows);
      setError(null);
    } catch {
      setError(t("myOrganization.publicPage.links.error"));
    } finally {
      setSaving(false);
    }
  };

  const changed = (index: number, key: keyof PublicWorkshopLink) =>
    (rows[index][key] ?? "") !== (links[index]?.[key] ?? "");
  const dirty = JSON.stringify(rows) !== JSON.stringify(links);
  useUnsavedChanges(dirty && !saving);

  return (
    <Stack gap="xs">
      <div>
        <ItemText fw={500}>
          {t("myOrganization.publicPage.links.title")}
        </ItemText>
        <FinePrint c="dimmed">
          {t("myOrganization.publicPage.links.hint")}
        </FinePrint>
      </div>

      {rows.map((row, index) => (
        <Card key={index} padding="xs" radius="sm" withBorder>
          <FieldSize inline>
            <Stack gap="xs">
              <Group gap="xs" wrap="nowrap" align="flex-end">
                <ChangedField changed={changed(index, "title")} grow>
                  <TextInput
                    label={t("myOrganization.publicPage.links.linkTitle")}
                    value={row.title ?? ""}
                    onChange={(e) => edit(index, { title: e.currentTarget.value })}
                  />
                </ChangedField>
                <Tooltip label={t("myOrganization.publicPage.links.up")}>
                  <ActionIcon
                    variant="subtle"
                    size="sm"
                    disabled={index === 0}
                    onClick={() => move(index, index - 1)}
                    aria-label={t("myOrganization.publicPage.links.up")}
                  >
                    <IconArrowUp size={14} />
                  </ActionIcon>
                </Tooltip>
                <Tooltip label={t("myOrganization.publicPage.links.down")}>
                  <ActionIcon
                    variant="subtle"
                    size="sm"
                    disabled={index === rows.length - 1}
                    onClick={() => move(index, index + 1)}
                    aria-label={t("myOrganization.publicPage.links.down")}
                  >
                    <IconArrowDown size={14} />
                  </ActionIcon>
                </Tooltip>
                <Tooltip label={t("myOrganization.publicPage.links.remove")}>
                  <ActionIcon
                    variant="subtle"
                    color="red"
                    size="sm"
                    onClick={() => setRows(rows.filter((_, i) => i !== index))}
                    aria-label={t("myOrganization.publicPage.links.remove")}
                  >
                    <IconTrash size={14} />
                  </ActionIcon>
                </Tooltip>
              </Group>
              <ChangedField changed={changed(index, "url")}>
                <TextInput
                  label={t("myOrganization.publicPage.links.url")}
                  placeholder="https://"
                  value={row.url ?? ""}
                  onChange={(e) => edit(index, { url: e.currentTarget.value })}
                />
              </ChangedField>
              <ChangedField changed={changed(index, "description")}>
                <TextInput
                  label={t("myOrganization.publicPage.links.linkDescription")}
                  value={row.description ?? ""}
                  onChange={(e) => edit(index, { description: e.currentTarget.value })}
                />
              </ChangedField>
            </Stack>
          </FieldSize>
        </Card>
      ))}

      {error && (
        <FinePrint c="red">
          {error}
        </FinePrint>
      )}

      <Group gap="xs">
        <Button
          size="xs"
          variant="light"
          leftSection={<IconPlus size={14} />}
          disabled={rows.length >= PUBLIC_LINKS_MAX}
          onClick={() => setRows([...rows, { ...EMPTY }])}
        >
          {t("myOrganization.publicPage.links.add")}
        </Button>
        <Button
          size="xs"
          leftSection={<IconDeviceFloppy size={14} />}
          disabled={!dirty}
          loading={saving}
          onClick={save}
        >
          {t("myOrganization.publicPage.links.save")}
        </Button>
      </Group>
    </Stack>
  );
}
