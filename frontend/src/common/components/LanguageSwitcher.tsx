import { Box, Select } from '@mantine/core';
import { IconCheck } from '@tabler/icons-react';
import { useLanguageSwitcher } from '@hooks/useTranslation';
import { FieldSize } from '@components/FieldSize';
import classes from './LanguageSwitcher.module.css';
import subtleClasses from './LanguageSwitcher-subtle.module.css';

const SEPARATOR = '__separator__';

interface LanguageSwitcherProps {
  /** compact: the header. subtle: on a light page of its own (landing, registration). */
  variant: 'compact' | 'subtle';
}

export function LanguageSwitcher({ variant }: LanguageSwitcherProps) {
  const { currentLanguage, availableLanguages, changeLanguage } = useLanguageSwitcher();
  const look = variant === 'compact' ? classes : subtleClasses;

  // onChange stays silent when the already-selected option is picked again, so
  // picking the language that is already shown would do nothing. That matters
  // for accounts created before the language was stored at signup: their
  // interface says German while the server still says English, and re-picking
  // German is the obvious repair. onOptionSubmit fires on every selection.
  const handleOptionSubmit = (value: string) => {
    if (value === currentLanguage.code) {
      void changeLanguage(value);
    }
  };

  return (
    <FieldSize compact>
      <Select
        data={availableLanguages
          .filter((lang) => lang.isStatic || lang.code === SEPARATOR)
          .map((lang) => ({ value: lang.code, label: lang.name, disabled: lang.code === SEPARATOR }))}
        value={currentLanguage.code}
        onChange={(value) => {
          if (!value || value === SEPARATOR) return;
          void changeLanguage(value);
        }}
        onOptionSubmit={handleOptionSubmit}
        maxDropdownHeight={400}
        classNames={{ input: look.input, dropdown: look.dropdown, option: look.option }}
        renderOption={({ option }) => {
          if (option.value === SEPARATOR) {
            return (
              <Box
                style={{
                  textAlign: 'center',
                  color: 'var(--mantine-color-gray-4)',
                  cursor: 'default',
                  userSelect: 'none',
                }}
              >
                {option.label}
              </Box>
            );
          }

          return (
            <Box style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', width: '100%' }}>
              <span style={{ fontWeight: option.value === currentLanguage.code ? 600 : 400 }}>{option.label}</span>
              {option.value === currentLanguage.code && (
                <IconCheck size={16} color="var(--mantine-color-green-5)" />
              )}
            </Box>
          );
        }}
      />
    </FieldSize>
  );
}
