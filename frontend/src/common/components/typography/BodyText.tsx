import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * BodyText - the text of a page: paragraphs, descriptions, list and table cells
 *
 * USE WHEN:
 * - Anything a user reads that is no heading, label, hint or error
 *
 * DO NOT USE FOR:
 * - The opening text of a page or dialog (use LeadText)
 * - Text that takes the colour of what it sits in (use ItemText)
 * - Helper/muted text (use HelperText)
 *
 * @example
 * <BodyText>An educational platform for creating AI-powered games.</BodyText>
 */
export function BodyText({ c = 'gray.7', ...props }: SizedTextProps) {
  return <Text c={c} lh={1.6} {...props} size="sm" />;
}
