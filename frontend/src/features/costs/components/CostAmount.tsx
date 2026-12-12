import { Group } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { BodyText, HelperText } from "@components/typography";
import type { UsageSum } from "@/api/types";
import { formatEstimate } from "@/common/lib/formatters";
import classes from "./Costs.module.css";

/**
 * A row's cost in euros, in the language's number format, marked as an
 * estimate: `~`, or `≥` when a model in it had no price. A dash while the
 * site knows no exchange rate.
 */
export function CostAmount({ sum }: { sum: UsageSum }) {
  const { i18n } = useTranslation("common");
  return (
    <span className={classes.amount}>
      <BodyText size="sm" fw={600} component="span">
        {sum.costEur === undefined ? "–" : formatEstimate(sum.costEur, sum.priced, i18n.language)}
      </BodyText>
    </span>
  );
}

/** How much was played: the sessions started and the players' turns. */
export function PlayCounts({ sum }: { sum: UsageSum }) {
  const { t } = useTranslation("common");
  return (
    <Group gap="sm" wrap="wrap">
      <HelperText>{t("costs.sessions", { count: sum.sessions })}</HelperText>
      <HelperText>{t("costs.turns", { count: sum.turns })}</HelperText>
    </Group>
  );
}
