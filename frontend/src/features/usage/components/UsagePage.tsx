import { Container, Select, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { HelperText, PageTitle } from "@components/typography";
import { useUsagePage, type UsageSearch } from "../hooks/useUsagePage";
import { AreaCounts } from "./AreaCounts";
import { CostMonths } from "./CostMonths";
import { CostSection } from "./CostSection";

/**
 * How the site is used, for the scope in the address: one key, one
 * organisation, one workshop or the whole site. What lies in the area (its
 * persons, workshops and games) beside what the use of AI models cost. The
 * page shows what the server answers for the scope; a caller who may not
 * see it gets an empty page.
 */
export function UsagePage({ search }: { search: UsageSearch }) {
  const { t } = useTranslation("common");
  const page = useUsagePage(search);

  return (
    <Container size="md" py="xl">
      <Stack gap="lg">
        <Stack gap={0}>
          <PageTitle>{t("usage.title")}</PageTitle>
          <HelperText>{page.scopeTitle}</HelperText>
        </Stack>

        <Select
          label={t("costs.period")}
          data={page.monthOptions}
          value={page.month}
          onChange={page.setMonth}
          allowDeselect={false}
          maw={280}
        />

        <AreaCounts scope={page.scope} month={page.month} />

        {page.sections.map((section) => (
          <CostSection
            key={section.key}
            section={section}
            month={page.month}
            title={section.titled ? page.sectionTitle(section.key) : undefined}
            description={section.titled ? page.sectionDescription(section.key) : undefined}
          />
        ))}

        <CostMonths
          months={page.months}
          loading={page.monthsLoading}
          failed={page.monthsFailed}
          onSelect={page.setMonth}
        />
      </Stack>
    </Container>
  );
}
