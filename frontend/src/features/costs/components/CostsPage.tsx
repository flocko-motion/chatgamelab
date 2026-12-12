import { Container, Select, Stack } from "@mantine/core";
import { useTranslation } from "react-i18next";
import { HelperText, PageTitle } from "@components/typography";
import { useCostsPage, type CostsSearch } from "../hooks/useCostsPage";
import { CostMonths } from "./CostMonths";
import { CostSection } from "./CostSection";

/**
 * What the use of AI models cost, for the scope in the address: one key, one
 * organisation, one workshop or the whole site. The page shows what the
 * server answers for the scope; a caller who may not see it gets an empty
 * page.
 */
export function CostsPage({ search }: { search: CostsSearch }) {
  const { t } = useTranslation("common");
  const page = useCostsPage(search);

  return (
    <Container size="md" py="xl">
      <Stack gap="lg">
        <Stack gap={0}>
          <PageTitle>{t("costs.title")}</PageTitle>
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
