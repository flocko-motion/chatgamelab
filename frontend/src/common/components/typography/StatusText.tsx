import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * StatusText - what an otherwise empty page is doing, or that it failed
 *
 * USE WHEN:
 * - The page only waits (signing in, signing out) and says so
 *
 * @example
 * <StatusText>Completing authentication...</StatusText>
 */
export function StatusText(props: SizedTextProps) {
  return <Text {...props} size="lg" />;
}
