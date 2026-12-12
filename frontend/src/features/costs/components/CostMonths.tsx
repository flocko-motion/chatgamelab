import { Box, Card, Group, Loader, Progress, Stack, UnstyledButton } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { BodyText, ErrorText, SectionTitle } from "@components/typography";
import type { CostMonth } from "../hooks/useCostsPage";
import { CostAmount } from "./CostAmount";
import classes from "./Costs.module.css";

interface CostMonthsProps {
  months: CostMonth[];
  loading: boolean;
  failed: boolean;
  onSelect: (month: string) => void;
}

/**
 * The last twelve months, one line each with a bar for its cost; choosing a
 * month shows it above.
 */
export function CostMonths({ months, loading, failed, onSelect }: CostMonthsProps) {
  const { t } = useTranslation("common");
  return (
    <Card shadow="sm" p="lg" radius="md" withBorder>
      <Stack gap="sm">
        <SectionTitle>{t("costs.months.title")}</SectionTitle>
        {loading ? (
          <Loader size="sm" />
        ) : failed ? (
          <ErrorText>{t("costs.errors.loadFailed")}</ErrorText>
        ) : (
          <Stack gap={2}>
            {months.map((m) => (
              <UnstyledButton
                key={m.month}
                className={classes.row}
                data-interactive
                data-selected={m.selected || undefined}
                aria-current={m.selected || undefined}
                onClick={() => onSelect(m.month)}
              >
                <Group justify="space-between" wrap="nowrap" gap="sm">
                  <Box className={classes.name}>
                    <BodyText size="sm" fw={m.selected ? 700 : 400}>
                      {m.label}
                    </BodyText>
                  </Box>
                  {m.sum ? <CostAmount sum={m.sum} /> : <BodyText size="sm">–</BodyText>}
                </Group>
                <Progress value={m.share} size="sm" color="accent" mt={4} aria-hidden />
              </UnstyledButton>
            ))}
          </Stack>
        )}
      </Stack>
    </Card>
  );
}
