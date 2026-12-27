import { CopyButton, UnstyledButton } from '@mantine/core';
import { useTranslation } from 'react-i18next';
import { ItemText } from '@components/typography';
import { useVersion } from '../../api/hooks';

interface VersionDisplayProps {
  darkMode?: boolean;
}

/** The release the server runs, copied by a click or tap; frontend and server ship together. */
export function VersionDisplay({ darkMode = false }: VersionDisplayProps) {
  const { t } = useTranslation('common');
  const { data } = useVersion();
  if (!data?.version) return null;
  const version = data.version === 'dev' ? data.version : `v${data.version}`;

  return (
    <CopyButton value={version}>
      {({ copied, copy }) => (
        <UnstyledButton onClick={copy} title={t('copyVersion')} aria-label={`${t('copyVersion')}: ${version}`}>
          <ItemText c={darkMode ? 'gray.6' : 'dimmed'} span aria-live="polite">
            {copied ? t('share.copied') : version}
          </ItemText>
        </UnstyledButton>
      )}
    </CopyButton>
  );
}
