import { Title } from '@mantine/core';
import type { SizedTitleProps } from './types';

/**
 * CardTitle - Heading for a card component
 * 
 * USE WHEN:
 * - Card headers (Recent Activity, Quick Actions, Feature cards)
 * - Panel headings
 * 
 * DO NOT USE FOR:
 * - Page headings (use PageTitle)
 * - Section headings outside cards (use SectionTitle)
 * 
 * @example
 * <CardTitle>Recent Activity</CardTitle>
 * <CardTitle accent>Create Adventures</CardTitle>
 */

export interface CardTitleProps extends SizedTitleProps {
  accent?: boolean;
}

export function CardTitle({ children, accent = false, c, ta }: CardTitleProps) {
  return (
    <Title order={3} c={c ?? (accent ? 'accent.9' : 'gray.9')} ta={ta}>
      {children}
    </Title>
  );
}
