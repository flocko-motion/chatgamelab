import { createFileRoute } from '@tanstack/react-router';
import { Stack } from '@mantine/core';
import { useTranslation } from 'react-i18next';
import { PageTitle } from '@components/typography';

import { ProfileView } from '@/features/profile';

export const Route = createFileRoute("/profile")({
  component: ProfilePage,
});

function ProfilePage() {
  const { t } = useTranslation('auth');

  return (
    <Stack gap="xl">
      <PageTitle c="inherit">{t('profile.title')}</PageTitle>
      <ProfileView />
    </Stack>
  );
}
