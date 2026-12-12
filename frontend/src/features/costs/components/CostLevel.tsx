import { useState } from "react";
import { Box, Collapse, Group, Loader, Stack, UnstyledButton } from "@mantine/core";
import { IconChevronDown, IconChevronRight } from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { BodyText, ErrorText, HelperText } from "@components/typography";
import type { UsageQuery } from "@/api/hooks";
import type { UsageGroup } from "@/api/types";
import { useCostClasses, useCostLevel, type CostRow } from "../hooks/useCostSum";
import { CostAmount, PlayCounts } from "./CostAmount";
import classes from "./Costs.module.css";

interface CostLevelProps {
  /** What the level's rows sum together. */
  filter: UsageQuery;
  month: string;
  /** The groupings from this level down. */
  levels: UsageGroup[];
}

/**
 * One level of a sum's split: a row per value, each opening to its split
 * by class of model and to the next level. A level asks the server when it
 * is shown.
 */
export function CostLevel({ filter, month, levels }: CostLevelProps) {
  const { t } = useTranslation("common");
  const [group, ...deeper] = levels;
  const level = useCostLevel(filter, month, group);
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set());
  const toggle = (key: string) =>
    setOpen((was) => {
      const next = new Set(was);
      if (!next.delete(key)) next.add(key);
      return next;
    });

  if (level.loading) return <Loader size="sm" />;
  if (level.failed) return <ErrorText>{t("costs.errors.loadFailed")}</ErrorText>;
  if (level.rows.length === 0) return <HelperText>{t("costs.empty")}</HelperText>;

  return (
    <Stack gap={2}>
      <HelperText size="xs">{t(`costs.levels.${group}`)}</HelperText>
      {level.rows.map((row) => (
        <Box key={row.key}>
          <CostRowLine row={row} opened={open.has(row.key)} onToggle={() => toggle(row.key)} />
          {row.under && (
            <Collapse in={open.has(row.key)}>
              {open.has(row.key) && (
                <Stack gap="xs" py="xs" className={classes.under}>
                  <CostClasses filter={row.under} month={month} />
                  {deeper.length > 0 && <CostLevel filter={row.under} month={month} levels={deeper} />}
                </Stack>
              )}
            </Collapse>
          )}
        </Box>
      ))}
    </Stack>
  );
}

/** A row of a level: its name, how much was played, its cost. */
function CostRowLine({ row, opened, onToggle }: { row: CostRow; opened: boolean; onToggle: () => void }) {
  const line = (
    <Group justify="space-between" wrap="nowrap" gap="sm">
      <Group gap="xs" wrap="nowrap" className={classes.name}>
        {row.under ? (
          opened ? <IconChevronDown size={16} /> : <IconChevronRight size={16} />
        ) : (
          <Box w={16} />
        )}
        <Stack gap={0} className={classes.name}>
          <BodyText size="sm">{row.name}</BodyText>
          <PlayCounts sum={row.sum} />
        </Stack>
      </Group>
      <CostAmount sum={row.sum} />
    </Group>
  );
  return row.under ? (
    <UnstyledButton className={classes.row} data-interactive onClick={onToggle} aria-expanded={opened}>
      {line}
    </UnstyledButton>
  ) : (
    <Box className={classes.row}>{line}</Box>
  );
}

/** A sum split by class of model: text, image, text and audio, live. */
export function CostClasses({ filter, month }: { filter: UsageQuery; month: string }) {
  const { t } = useTranslation("common");
  const split = useCostClasses(filter, month);
  if (split.loading) return <Loader size="sm" />;
  if (split.failed) return <ErrorText>{t("costs.errors.loadFailed")}</ErrorText>;
  if (split.rows.length === 0) return null;
  return (
    <Stack gap={2}>
      <HelperText size="xs">{t("costs.levels.modelClass")}</HelperText>
      {split.rows.map((row) => (
        <Group key={row.key} justify="space-between" wrap="nowrap" gap="sm" px="sm">
          <BodyText size="sm">{row.name}</BodyText>
          <CostAmount sum={row.sum} />
        </Group>
      ))}
    </Stack>
  );
}
