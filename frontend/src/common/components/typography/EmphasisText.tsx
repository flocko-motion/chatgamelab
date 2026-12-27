import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * EmphasisText - a line that stands out from the text around it
 *
 * USE WHEN:
 * - A figure or statement is the point of its block: a total, a name on a
 *   profile, the claim on the landing page
 *
 * DO NOT USE FOR:
 * - Headings (use PageTitle, SectionTitle, CardTitle)
 *
 * @example
 * <EmphasisText fw={700}>{total}</EmphasisText>
 */
export function EmphasisText({ c = 'gray.7', ...props }: SizedTextProps) {
  return <Text c={c} lh={1.6} {...props} size="xl" />;
}
