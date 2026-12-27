import { Text } from '@mantine/core';
import type { SizedTextProps } from './types';

/**
 * ErrorText - error message text
 *
 * USE WHEN:
 * - Form validation errors
 * - API error messages
 * - Any error state communication
 *
 * DO NOT USE FOR:
 * - Warnings (use different styling)
 * - Helper text (use HelperText)
 *
 * @example
 * <ErrorText>Email is required</ErrorText>
 */
export function ErrorText({ c = 'red', ...props }: SizedTextProps) {
  return <Text c={c} {...props} size="sm" />;
}
