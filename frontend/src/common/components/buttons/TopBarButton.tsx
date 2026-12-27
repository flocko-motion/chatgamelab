import { Box } from "@mantine/core";
import type { ReactElement } from "react";
import { GenericButtonWithText } from "./GenericButtonWithText";
import { GenericIconButton } from "./GenericIconButton";

export interface TopBarButtonProps {
  /** The icon, by its size: smaller beside the text than alone. */
  icon: (size: number) => ReactElement;
  label: string;
  onClick: () => void;
}

/**
 * TopBarButton - A page's own action in the top bar: text and icon from a
 * tablet up; on a phone, where the bar is narrow, the icon.
 */
export function TopBarButton({ icon, label, onClick }: TopBarButtonProps) {
  return (
    <>
      <Box visibleFrom="sm">
        <GenericButtonWithText icon={icon(16)} variant="default" size="sm" onClick={onClick}>
          {label}
        </GenericButtonWithText>
      </Box>
      <Box hiddenFrom="sm">
        <GenericIconButton icon={icon(20)} variant="default" onClick={onClick} aria-label={label} />
      </Box>
    </>
  );
}
