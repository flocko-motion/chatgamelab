import { MantineThemeProvider } from "@mantine/core";
import type { ReactNode } from "react";
import { fieldSizes } from "@/config/fieldSizes";

/** One of the two; a field of a normal form needs no wrapper. */
type FieldSizeProps = { children: ReactNode } & (
  | {
      /** Settings pages and toolbars: 14px. */
      compact: true;
      inline?: never;
    }
  | {
      /** Inside a row of a table or list: 12px. */
      inline: true;
      compact?: never;
    }
);

const COMPACT = { components: fieldSizes("sm") };
const INLINE = { components: fieldSizes("xs") };

/**
 * The size of every text field and select inside, labels included. Without
 * it a field has the size of a normal form (16px, `config/mantineTheme.ts`).
 *
 * It reaches everything rendered inside, dialogs too: put it around the
 * fields, not around a part that opens a form of its own.
 *
 * @example
 * <FieldSize compact>
 *   <Select label={t("tier")} data={tiers} />
 * </FieldSize>
 */
export function FieldSize({ inline, children }: FieldSizeProps) {
  return <MantineThemeProvider theme={inline ? INLINE : COMPACT}>{children}</MantineThemeProvider>;
}
