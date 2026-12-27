import { Title } from '@mantine/core';
import type { SizedTitleProps } from './types';

/**
 * SubsectionTitle - a heading below a CardTitle or SectionTitle
 *
 * USE WHEN:
 * - Naming one of several entries that each have a text of their own
 *
 * @example
 * <SubsectionTitle>{link.title}</SubsectionTitle>
 */
export function SubsectionTitle({ children, c, ta }: SizedTitleProps) {
  return (
    <Title order={4} c={c ?? 'gray.9'} ta={ta}>
      {children}
    </Title>
  );
}
