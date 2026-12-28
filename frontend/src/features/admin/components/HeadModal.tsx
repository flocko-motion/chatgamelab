import { useRef } from "react";
import { Alert, FileButton, Group, Modal, Stack, TextInput } from "@mantine/core";
import { IconAlertCircle, IconFileUpload, IconMessageCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { ActionButton, GenericButtonWithText, TextButton } from "@components/buttons";
import { HelperText } from "@components/typography";
import type { Avatar } from "@/api/hooks";
import { HeadPreview } from "@/common/components/HeadPreview";
import { useHeadForm } from "../hooks/useHeadForm";

/** Uploads a head for the site, or renames and replaces one. */
export function HeadModal({ avatar, onClose }: { avatar: Avatar | null; onClose: () => void }) {
  const { t } = useTranslation("common");
  const form = useHeadForm(avatar, onClose);
  // Clears the file input, so the same file can be chosen again.
  const resetFile = useRef<() => void>(null);

  return (
    <Modal opened onClose={onClose} title={avatar?.name ?? t("heads.upload")} centered>
      <Stack>
        <TextInput label={t("name")} value={form.name} onChange={(e) => form.setName(e.currentTarget.value)} required />
        {form.hasHead && <HeadPreview preview={form.preview} />}
        {form.unseen && <HelperText>{`${t("games.head.noPreview")} ${t("heads.needsPreview")}`}</HelperText>}
        <Group gap="xs">
          <FileButton
            accept=".ply"
            resetRef={resetFile}
            onChange={(file) => {
              resetFile.current?.();
              void form.choose(file);
            }}
          >
            {({ onClick }) => (
              <GenericButtonWithText
                icon={<IconFileUpload size={16} />}
                variant="default"
                size="sm"
                onClick={onClick}
                disabled={form.saving}
              >
                {form.hasHead ? t("games.head.replace") : t("games.head.choose")}
              </GenericButtonWithText>
            )}
          </FileButton>
          {form.hasHead && (
            <GenericButtonWithText
              icon={<IconMessageCircle size={16} />}
              variant="default"
              size="sm"
              onClick={form.preview.talk}
              disabled={form.preview.state !== "ready"}
            >
              {t("games.head.talk")}
            </GenericButtonWithText>
          )}
        </Group>
        {form.error && (
          <Alert icon={<IconAlertCircle size={16} />} color="orange" variant="light">
            {form.error}
          </Alert>
        )}
        <Group justify="flex-end">
          <TextButton onClick={onClose} disabled={form.saving}>
            {t("cancel")}
          </TextButton>
          <ActionButton onClick={() => void form.save()} loading={form.saving} disabled={!form.maySave}>
            {t("save")}
          </ActionButton>
        </Group>
      </Stack>
    </Modal>
  );
}
