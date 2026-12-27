import { Title } from '@mantine/core';
import type { SizedTitleProps } from './types';

/**
 * SectionTitle - Heading for a section within a page
 * 
 * USE WHEN:
 * - Grouping related content (Features, Recent Activity, Quick Actions)
 * - Visual separation of page areas
 * 
 * DO NOT USE FOR:
 * - Top-level page heading (use PageTitle)
 * - Card headings (use CardTitle)
 * 
 * @example
 * <SectionTitle>Settings</SectionTitle>
 */

export interface SectionTitleProps extends SizedTitleProps {
  accent?: boolean;
}

export function SectionTitle({ children, accent = false, c, ta }: SectionTitleProps) {
  return (
    <Title order={2} c={c ?? (accent ? 'accent.9' : 'gray.9')} ta={ta}>
      {children}
    </Title>
  );
}
