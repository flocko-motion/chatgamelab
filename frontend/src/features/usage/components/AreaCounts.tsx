import { useState } from "react";
import { Box, Card, Collapse, Divider, Group, Loader, SimpleGrid, Stack, UnstyledButton } from "@mantine/core";
import { IconChevronDown, IconChevronRight, IconKey } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { TextButton } from "@components/buttons";
import { BodyText, ErrorText, HelperText, SectionTitle } from "@components/typography";
import { useAreaCounts, useAreaPeople } from "../hooks/useArea";
import type { CostScope } from "../lib/scope";
import classes from "./Costs.module.css";

/**
 * What lies in the scope's area in a month: its persons, workshops and games,
 * and for the whole site its organisations; under them the persons by name.
 * Shown where the server answers counts for the area.
 */
export function AreaCounts({ scope, month }: { scope: CostScope; month: string }) {
  const { t } = useTranslation("common");
  const area = useAreaCounts(scope, month);
  const [peopleOpen, setPeopleOpen] = useState(false);
  if (!area.shown) return null;

  return (
    <Card shadow="sm" p="lg" radius="md" withBorder>
      <Stack gap="md">
        <Stack gap={2}>
          <SectionTitle>{t("usage.counts.title")}</SectionTitle>
          <HelperText>{area.activityNote}</HelperText>
        </Stack>
        {area.loading ? (
          <Loader size="sm" />
        ) : area.failed ? (
          <ErrorText>{t("usage.errors.loadFailed")}</ErrorText>
        ) : (
          <>
            <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="md">
              {area.groups.map((group) => (
                <Stack key={group.key} gap={2}>
                  <Group gap="xs" align="baseline" wrap="wrap">
                    <BodyText fw={600}>{group.title}</BodyText>
                    <BodyText size="sm">{group.total}</BodyText>
                  </Group>
                  {group.lines.map((line) => (
                    <HelperText key={line}>{line}</HelperText>
                  ))}
                </Stack>
              ))}
            </SimpleGrid>
            <Divider />
            <UnstyledButton
              className={classes.row}
              data-interactive
              onClick={() => setPeopleOpen((was) => !was)}
              aria-expanded={peopleOpen}
            >
              <Group gap="xs" wrap="nowrap">
                {peopleOpen ? <IconChevronDown size={16} /> : <IconChevronRight size={16} />}
                <BodyText size="sm">{t("usage.people.title")}</BodyText>
              </Group>
            </UnstyledButton>
            <Collapse in={peopleOpen}>
              {peopleOpen && <AreaPeople scope={scope} month={month} />}
            </Collapse>
          </>
        )}
      </Stack>
    </Card>
  );
}

/** The area's persons by name, the most active first, paged by the server. */
function AreaPeople({ scope, month }: { scope: CostScope; month: string }) {
  const { t } = useTranslation("common");
  const people = useAreaPeople(scope, month, true);
  if (people.loading) return <Loader size="sm" />;
  if (people.failed) return <ErrorText>{t("usage.errors.loadFailed")}</ErrorText>;
  if (people.rows.length === 0) return <HelperText>{t("usage.people.empty")}</HelperText>;

  return (
    <Stack gap={2} className={classes.under}>
      {people.rows.map((person) => (
        <Box key={person.key} className={classes.row}>
          <Group justify="space-between" wrap="nowrap" gap="sm">
            <Stack gap={0} className={classes.name}>
              <BodyText size="sm">{person.name}</BodyText>
              <Group gap="sm" wrap="wrap">
                <HelperText>{person.role}</HelperText>
                <HelperText>{person.activeDays}</HelperText>
                <HelperText>{person.lastActive}</HelperText>
              </Group>
            </Stack>
            {person.ownKey && (
              <Group gap={4} wrap="nowrap">
                <IconKey size={14} aria-hidden />
                <HelperText>{t("usage.people.ownKey")}</HelperText>
              </Group>
            )}
          </Group>
        </Box>
      ))}
      <Group justify="space-between" px="sm" pt="xs">
        <HelperText>{t("usage.people.shown", { shown: people.rows.length, total: people.total })}</HelperText>
        {people.hasMore && (
          <TextButton onClick={people.showMore} disabled={people.fetching}>
            {t("usage.people.more")}
          </TextButton>
        )}
      </Group>
    </Stack>
  );
}
