import { useState } from "react";
import { Alert, Card, Container, Group, Loader, Modal, SimpleGrid, Stack } from "@mantine/core";
import { IconAlertCircle, IconPlus } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { ActionButton, DangerButton, DeleteIconButton, EditIconButton, TextButton } from "@components/buttons";
import { BodyText, HelperText, ItemTitle, PageTitle } from "@components/typography";
import type { Avatar } from "@/api/hooks";
import { useHeads } from "../hooks/useHeads";
import { HeadModal } from "./HeadModal";
import classes from "./HeadsManagement.module.css";

/** The site's talking heads: an admin uploads, renames, replaces and deletes them; every game can use them. */
export function HeadsManagement() {
  const { t } = useTranslation(["common", "navigation"]);
  const heads = useHeads();
  // The head being edited, or "new" for one being uploaded.
  const [editing, setEditing] = useState<Avatar | "new" | null>(null);
  const [deleting, setDeleting] = useState<Avatar | null>(null);
  const closeDeleting = () => {
    setDeleting(null);
    heads.forgetRemoval();
  };

  return (
    <Container size="xl" py="xl">
      <Stack gap="lg">
        <Group justify="space-between" align="flex-start">
          <PageTitle>{t("navigation:heads")}</PageTitle>
          <ActionButton onClick={() => setEditing("new")} leftSection={<IconPlus size={16} />}>
            {t("heads.upload")}
          </ActionButton>
        </Group>
        <HelperText>{t("games.head.hint")}</HelperText>
        {heads.loading && <Loader size="sm" />}
        {heads.empty && <BodyText>{t("games.head.empty")}</BodyText>}
        {heads.error && (
          <Alert icon={<IconAlertCircle size={16} />} color="orange" variant="light">
            {heads.error}
          </Alert>
        )}
        <SimpleGrid cols={{ base: 1, xs: 2, sm: 3, lg: 5 }}>
          {heads.heads.map((head) => (
            <Card key={head.id} withBorder padding="sm">
              <Card.Section>
                <img className={classes.picture} src={head.picture} alt="" loading="lazy" decoding="async" />
              </Card.Section>
              <Stack gap={4} pt="sm">
                <ItemTitle>{head.name}</ItemTitle>
                {/* The server tells the number to whoever may manage heads. */}
                {typeof head.games === "number" && (
                  <Group justify="space-between" wrap="nowrap">
                    <HelperText>{t("heads.games", { number: head.games })}</HelperText>
                    <Group gap={4} wrap="nowrap">
                      <EditIconButton onClick={() => setEditing(head)} aria-label={`${t("edit")}: ${head.name}`} />
                      <DeleteIconButton onClick={() => setDeleting(head)} aria-label={`${t("delete")}: ${head.name}`} />
                    </Group>
                  </Group>
                )}
              </Stack>
            </Card>
          ))}
        </SimpleGrid>
      </Stack>

      {editing && <HeadModal avatar={editing === "new" ? null : editing} onClose={() => setEditing(null)} />}
      <Modal opened={!!deleting} onClose={closeDeleting} title={deleting?.name} centered>
        {deleting && (
          <Stack>
            <BodyText>{t("games.head.removeConfirm")}</BodyText>
            <HelperText>{t("heads.games", { number: deleting.games ?? 0 })}</HelperText>
            {heads.removeError && (
              <Alert icon={<IconAlertCircle size={16} />} color="orange" variant="light">
                {heads.removeError}
              </Alert>
            )}
            <Group justify="flex-end">
              <TextButton onClick={closeDeleting}>{t("games.head.keep")}</TextButton>
              <DangerButton onClick={() => heads.remove(deleting, closeDeleting)} loading={heads.removing}>
                {t("games.head.remove")}
              </DangerButton>
            </Group>
          </Stack>
        )}
      </Modal>
    </Container>
  );
}
