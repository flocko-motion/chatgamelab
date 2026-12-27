import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * FinePrint - the smallest text: notes, and short lines where space is tight
 *
 * USE WHEN:
 * - A source, a date, a technical detail, a note below another hint
 * - A short status or error beside an icon or in a compact editor (c="red")
 *
 * DO NOT USE FOR:
 * - Descriptions of a field or a section (use HelperText)
 * - Errors of a form or a request (use ErrorText)
 *
 * @example
 * <FinePrint>Price from {date}</FinePrint>
 */
export function FinePrint({ c = 'gray.5', ...props }: SizedTextProps) {
  return <Text c={c} {...props} size="xs" />;
}
