import {
  Modal,
  Stack,
  Group,
  Select,
  Alert,
  Badge,
  rem,
} from "@mantine/core";
import {
  IconAlertCircle,
  IconHeartFilled,
  IconCheck,
} from "@tabler/icons-react";
import { useMediaQuery } from "@mantine/hooks";
import { useTranslation } from "react-i18next";
import { useState } from "react";
import { FinePrint, HelperText, ItemText } from "@components/typography";
import { ActionButton, CancelButton, DangerButton } from "@components/buttons";
import { useApiKeys, useInstitutionApiKeys, useSponsorGame, useRemoveGameSponsor } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";
import type { GameView, KeyShareView } from "@/api/types";

interface SponsorGameModalProps {
  game: Pick<GameView, "id" | "name" | "publicSponsoredApiKeyShareId"> | null;
  opened: boolean;
  onClose: () => void;
}

export function SponsorGameModal({
  game,
  opened,
  onClose,
}: SponsorGameModalProps) {
  const { t } = useTranslation("common");
  const isMobile = useMediaQuery("(max-width: 48em)");
  const { backendUser } = useAuth();
  const institutionId = backendUser?.role?.institution?.id;
  const { data: apiKeys, isLoading: personalKeysLoading } = useApiKeys();
  const { data: institutionKeys, isLoading: instKeysLoading } = useInstitutionApiKeys(institutionId ?? "");
  const keysLoading = personalKeysLoading || instKeysLoading;
  const sponsorGame = useSponsorGame();
  const removeSponsor = useRemoveGameSponsor();

  const [selectedShareId, setSelectedShareId] = useState<string | null>(null);
  const [step, setStep] = useState<"select" | "confirm">("select");

  const isSponsored = !!game?.publicSponsoredApiKeyShareId;

  // The owner's own-use shares and the keys given to their organisation,
  // where the server says the caller may draw a sponsorship from them.
  // Deduplicate by share ID.
  const personalShares = (apiKeys?.shares ?? []).filter((s) => s.self);
  const eligibleKeys: KeyShareView[] = [];
  const seenShareIds = new Set<string>();

  for (const share of [...personalShares, ...(institutionKeys ?? [])]) {
    if (!share.id || !share.mayShare) continue;
    if (seenShareIds.has(share.id)) continue;
    if (share.apiKey.lastUsageSuccess === false) continue;
    seenShareIds.add(share.id);
    eligibleKeys.push(share);
  }

  const selectedShare = eligibleKeys.find((s) => s.id === selectedShareId);

  const handleClose = () => {
    setSelectedShareId(null);
    setStep("select");
    onClose();
  };

  const handleNext = () => {
    if (selectedShareId) {
      setStep("confirm");
    }
  };

  const handleBack = () => {
    setStep("select");
  };

  const handleConfirm = async () => {
    if (!game?.id || !selectedShareId) return;
    try {
      await sponsorGame.mutateAsync({
        gameId: game.id,
        shareId: selectedShareId,
      });
      handleClose();
    } catch {
      // Error handled by mutation
    }
  };

  const handleRemoveSponsor = async () => {
    if (!game?.id) return;
    try {
      await removeSponsor.mutateAsync(game.id);
      handleClose();
    } catch {
      // Error handled by mutation
    }
  };

  const personalItems = eligibleKeys
    .filter((s) => !s.institution)
    .map((share) => ({
      value: share.id!,
      label: `${share.apiKey?.name ?? "Unknown"} (${share.apiKey?.platform ?? "?"})`,
    }));
  const orgItems = eligibleKeys
    .filter((s) => !!s.institution)
    .map((share) => ({
      value: share.id!,
      label: `${share.apiKey?.name ?? "Unknown"} (${share.apiKey?.platform ?? "?"})`,
    }));

  const selectData = [
    ...(personalItems.length > 0 ? [{ group: t("games.sponsor.sourcePersonal"), items: personalItems }] : []),
    ...(orgItems.length > 0 ? [{ group: t("games.sponsor.sourceOrg"), items: orgItems }] : []),
  ];

  return (
    <Modal
      opened={opened}
      onClose={handleClose}
      title={t("games.sponsor.title")}
      size={isMobile ? "100%" : rem(500)}
      fullScreen={isMobile}
      centered={!isMobile}
    >
      <Stack gap="md">
        {isSponsored && step === "select" && (
          <Alert icon={<IconCheck size={16} />} color="green" variant="light">
            <Stack gap="xs">
              <ItemText>{t("games.sponsor.currentlySponsored")}</ItemText>
              <DangerButton
                onClick={handleRemoveSponsor}
                loading={removeSponsor.isPending}
              >
                {t("games.sponsor.removeSponsor")}
              </DangerButton>
            </Stack>
          </Alert>
        )}

        {step === "select" && (
          <>
            <HelperText c="dimmed">
              {t("games.sponsor.description")}
            </HelperText>

            {keysLoading ? (
              <HelperText c="dimmed">
                {t("games.sponsor.loadingKeys")}
              </HelperText>
            ) : eligibleKeys.length === 0 ? (
              <Alert
                icon={<IconAlertCircle size={16} />}
                color="yellow"
                variant="light"
              >
                {t("games.sponsor.noEligibleKeys")}
              </Alert>
            ) : (
              <Select
                label={t("games.sponsor.selectKey")}
                placeholder={t("games.sponsor.selectKeyPlaceholder")}
                data={selectData}
                value={selectedShareId}
                onChange={setSelectedShareId}
                searchable={selectData.length > 5}
              />
            )}

            <Group justify="flex-end" mt="md" gap="sm">
              <CancelButton onClick={handleClose}>{t("cancel")}</CancelButton>
              <ActionButton
                onClick={handleNext}
                disabled={!selectedShareId}
                size="sm"
                leftSection={<IconHeartFilled size={16} />}
              >
                {t("games.sponsor.next")}
              </ActionButton>
            </Group>
          </>
        )}

        {step === "confirm" && selectedShare && (
          <>
            <Alert
              icon={<IconAlertCircle size={16} />}
              color="blue"
              variant="light"
            >
              {t("games.sponsor.confirmExplanation")}
            </Alert>

            <Stack gap="xs">
              <Group gap="xs">
                <ItemText fw={600}>
                  {t("games.sponsor.gameName")}
                </ItemText>
                <ItemText>{game?.name}</ItemText>
              </Group>
              <Group gap="xs">
                <ItemText fw={600}>
                  {t("games.sponsor.apiKey")}
                </ItemText>
                <ItemText>{selectedShare.apiKey?.name}</ItemText>
                <Badge size="sm" variant="light">
                  {selectedShare.apiKey?.platform}
                </Badge>
              </Group>
            </Stack>

            <HelperText c="dimmed">
              {t("games.sponsor.confirmNote")}
            </HelperText>

            <FinePrint c="dimmed" fs="italic">
              {t("aiQualityTier.newSessionsOnly")}
            </FinePrint>

            <Group justify="flex-end" mt="md" gap="sm">
              <CancelButton onClick={handleBack}>
                {t("games.sponsor.back")}
              </CancelButton>
              <ActionButton
                onClick={handleConfirm}
                loading={sponsorGame.isPending}
                size="sm"
                leftSection={<IconHeartFilled size={16} />}
              >
                {t("games.sponsor.confirm")}
              </ActionButton>
            </Group>
          </>
        )}
      </Stack>
    </Modal>
  );
}
