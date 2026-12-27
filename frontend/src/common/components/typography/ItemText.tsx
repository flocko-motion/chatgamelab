import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * ItemText - a line of the interface in the colour of what it sits in
 *
 * USE WHEN:
 * - A menu entry, a name, a value, the message inside an alert
 * - The name of a group of settings above its fields
 *
 * DO NOT USE FOR:
 * - Paragraphs (use BodyText)
 * - The title of an item in a list or grid (use ItemTitle)
 *
 * @example
 * <ItemText fw={500}>{t("header.settings")}</ItemText>
 */
export function ItemText(props: SizedTextProps) {
  return <Text {...props} size="sm" />;
}
