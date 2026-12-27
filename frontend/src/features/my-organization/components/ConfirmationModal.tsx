import type { ReactNode } from "react";
import { Modal, Stack, Group, ActionIcon, Alert, UnstyledButton } from "@mantine/core";
import { IconAlertCircle } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { HelperText, LeadText } from "@components/typography";
import { useDialogAbove } from "@/common/hooks/useUnsavedChanges";

export interface ConfirmationModalProps {
  opened: boolean;
  onClose: () => void;
  title: string;
  message: string;
  warning?: string;
  warningColor?: string;
  confirmIcon: ReactNode;
  confirmColor: string;
  onConfirm: () => void;
  isLoading?: boolean;
  /** Error message to display (red alert) */
  error?: string | null;
}

export function ConfirmationModal({
  opened,
  onClose,
  title,
  message,
  warning,
  warningColor = "yellow",
  confirmIcon,
  confirmColor,
  onConfirm,
  isLoading = false,
  error,
}: ConfirmationModalProps) {
  const { t } = useTranslation("common");
  useDialogAbove(opened);

  return (
    <Modal opened={opened} onClose={onClose} title={title}>
      <Stack gap="md">
        <LeadText c="inherit">{message}</LeadText>
        {warning && (
          <Alert color={warningColor} icon={<IconAlertCircle size={16} />}>
            {warning}
          </Alert>
        )}
        {error && (
          <Alert color="red" icon={<IconAlertCircle size={16} />}>
            {error}
          </Alert>
        )}
        <Group justify="flex-end">
          <UnstyledButton onClick={onClose}>
            <HelperText component="span" c="dimmed">{t("cancel")}</HelperText>
          </UnstyledButton>
          <ActionIcon
            color={confirmColor}
            variant="filled"
            size="lg"
            onClick={onConfirm}
            loading={isLoading}
          >
            {confirmIcon}
          </ActionIcon>
        </Group>
      </Stack>
    </Modal>
  );
}
