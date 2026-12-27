import { Title } from '@mantine/core';
import type { SizedTitleProps } from './types';

/**
 * PageTitle - Main heading for a page
 * 
 * USE WHEN:
 * - Top-level heading on a page (Settings, Dashboard, Profile)
 * - One per page maximum
 * 
 * DO NOT USE FOR:
 * - Section headings within a page (use SectionTitle)
 * - Card headings (use CardTitle)
 * 
 * @example
 * <PageTitle>Settings</PageTitle>
 */

export type PageTitleProps = SizedTitleProps;

export function PageTitle({ children, c, ta }: PageTitleProps) {
  return (
    <Title order={1} c={c ?? 'gray.9'} ta={ta}>
      {children}
    </Title>
  );
}
