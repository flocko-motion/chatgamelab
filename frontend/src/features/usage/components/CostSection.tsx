import { Card, Divider, Group, Loader, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { ErrorText, HelperText, SectionTitle, EmphasisText } from "@components/typography";
import { formatDay, formatEstimate } from "@/common/lib/formatters";
import { useCostSum } from "../hooks/useCostSum";
import type { CostSection as Section } from "../lib/scope";
import { PlayCounts } from "./CostAmount";
import { CostClasses, CostLevel } from "./CostLevel";
import classes from "./Costs.module.css";

interface CostSectionProps {
  section: Section;
  month: string;
  /** The part's heading and what it covers; a page of one part has none. */
  title?: string;
  description?: string;
}

/**
 * One part of the usage page for a month: its sum in euros, marked as an
 * estimate, with how much was played; then the sum by class of model and,
 * level by level, by what it was spent on.
 */
export function CostSection({ section, month, title, description }: CostSectionProps) {
  const { t, i18n } = useTranslation("common");
  const { sum, loading, failed } = useCostSum(section.filter, month);

  return (
    <Card shadow="sm" p="lg" radius="md" withBorder>
      <Stack gap="md">
        {title && (
          <Stack gap={2}>
            <SectionTitle>{title}</SectionTitle>
            {description && <HelperText>{description}</HelperText>}
          </Stack>
        )}
        {loading ? (
          <Loader size="sm" />
        ) : failed ? (
          <ErrorText>{t("costs.errors.loadFailed")}</ErrorText>
        ) : !sum ? (
          <HelperText>{t("costs.empty")}</HelperText>
        ) : (
          <>
            <Stack gap={4}>
              <Group gap="md" align="baseline">
                <span className={classes.amount}>
                  <EmphasisText fw={700} component="span">
                    {sum.costEur === undefined ? "–" : formatEstimate(sum.costEur, sum.priced, i18n.language)}
                  </EmphasisText>
                </span>
                <PlayCounts sum={sum} />
              </Group>
              <HelperText>
                {sum.priceRead
                  ? t("costs.note", { date: formatDay(sum.priceRead, i18n.language) })
                  : t("costs.noteUndated")}
              </HelperText>
            </Stack>
            <CostClasses filter={section.filter} month={month} />
            <Divider />
            <CostLevel filter={section.filter} month={month} levels={section.levels} />
          </>
        )}
      </Stack>
    </Card>
  );
}
