import { Select } from '@mantine/core';
import { FieldSize } from '@components/FieldSize';

export interface FilterSelectOption<T extends string = string> {
  value: T;
  label: string;
}

export interface FilterSelectProps<T extends string = string> {
  /** The option picked; null narrows nothing. */
  value: T | null;
  onChange: (value: T | null) => void;
  options: FilterSelectOption<T>[];
  /** What is picked from, e.g. "Form": the field's label. */
  label: string;
  /** What the field says while nothing is picked, e.g. "Show all"; its clear button is called that too. */
  anyLabel: string;
}

/**
 * A filter of one option out of many, e.g. one form: a list keeps what
 * belongs to it. Typing narrows the options.
 */
export function FilterSelect<T extends string = string>({
  value,
  onChange,
  options,
  label,
  anyLabel,
}: FilterSelectProps<T>) {
  return (
    <FieldSize compact>
      <Select
        w={{ base: '100%', sm: 200 }}
        data={options}
        value={value}
        onChange={(next) => onChange(next as T | null)}
        label={label}
        placeholder={anyLabel}
        searchable
        clearable
        clearButtonProps={{ 'aria-label': anyLabel }}
        comboboxProps={{ position: 'bottom-start' }}
      />
    </FieldSize>
  );
}
