import type { TextProps, TitleProps } from '@mantine/core';
import type { ReactNode } from 'react';

/**
 * What a text component takes: anything but a size. The size belongs to the
 * intent, so each component has one of its own.
 */
export interface SizedTextProps extends Omit<TextProps, 'size' | 'fz' | 'lh' | 'inherit' | 'variant' | 'gradient'> {
  children: ReactNode;
  component?: 'span' | 'p' | 'div';
  'aria-live'?: 'polite' | 'assertive';
}

/** What a heading takes beside its text. */
export interface SizedTitleProps extends Pick<TitleProps, 'c' | 'ta'> {
  children: ReactNode;
}
