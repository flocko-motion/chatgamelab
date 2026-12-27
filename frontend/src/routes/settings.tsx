import { createFileRoute } from '@tanstack/react-router';
import { Stack } from '@mantine/core';
import { useTranslation } from 'react-i18next';
import { LeadText, PageTitle } from '@components/typography';

import { SettingsForm } from '@/features/settings';

export const Route = createFileRoute("/settings")({
  component: SettingsPage,
});

function SettingsPage() {
  const { t } = useTranslation('auth');

  return (
    <Stack gap="xl">
      <Stack gap="xs">
        <PageTitle c="inherit">{t('settings.title')}</PageTitle>
        <LeadText c="dimmed">{t('settings.subtitle')}</LeadText>
      </Stack>

      <SettingsForm />
    </Stack>
  );
}
