import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * LeadText - the text that carries a page or dialog, one step above BodyText
 *
 * USE WHEN:
 * - Introducing a page, or saying what a dialog or an empty page is about
 * - The one value or question a part of the page is there for
 * - A top-level entry of the mobile menu (its sub-entries use ItemText)
 *
 * @example
 * <LeadText>Do you want to remove this workshop?</LeadText>
 */
export function LeadText({ c = 'gray.7', ...props }: SizedTextProps) {
  return <Text c={c} lh={1.6} {...props} size="md" />;
}
