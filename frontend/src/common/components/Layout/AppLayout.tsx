import { AppShell, Container } from "@mantine/core";
import "./AppLayout.css";
import {
  AppHeader,
  type AppHeaderProps,
  type NavItem,
} from "./AppHeader/index";
import { AppFooter, type AppFooterProps } from "./AppFooter";
import { useResponsiveDesign } from "../../hooks/useResponsiveDesign";

export interface AppLayoutProps {
  children: React.ReactNode;
  variant?: "public" | "authenticated";
  navItems?: NavItem[];
  headerProps?: Omit<AppHeaderProps, "navItems">;
  footerProps?: AppFooterProps;
  withContainer?: boolean;
  containerSize?: "xs" | "sm" | "md" | "lg" | "xl";
  background?: string;
  transparentFooter?: boolean;
  darkMode?: boolean;
  /** Gives the page the header's room too; the header keeps its state for when it returns. */
  hideHeader?: boolean;
}

const HEADER_HEIGHT = { base: 60, sm: 80 } as const;
const FOOTER_HEIGHT = { base: 50, sm: 60 } as const;

// NOTE: the extra top padding below (+10 / +20) and the Container's py add up to
// `--app-content-inset` in AppLayout.css, which full-height pages use to size
// themselves via `--app-content-height`. Change one, change the other.

export function AppLayout({
  children,
  variant = "public",
  navItems,
  headerProps,
  footerProps,
  withContainer = true,
  containerSize = "xl",
  background = "#ffffff",
  transparentFooter = false,
  darkMode = false,
  hideHeader = false,
}: AppLayoutProps) {
  const { isMobile } = useResponsiveDesign();
  const isAuthenticated = variant === "authenticated";

  return (
    <AppShell
      header={isAuthenticated ? { height: HEADER_HEIGHT, collapsed: hideHeader } : undefined}
      footer={darkMode ? undefined : { height: { base: 0, sm: FOOTER_HEIGHT.sm } }}
      padding={darkMode ? 0 : { base: "sm", sm: "md" }}
      style={{
        background,
        minHeight: "100dvh",
      }}
    >
      {isAuthenticated && <AppHeader navItems={navItems} {...headerProps} />}

      <AppShell.Main
        pt={
          isAuthenticated
            ? hideHeader
              ? 0
              : darkMode
              ? { base: HEADER_HEIGHT.base, sm: HEADER_HEIGHT.sm }
              : { base: HEADER_HEIGHT.base + 10, sm: HEADER_HEIGHT.sm + 20 }
            : { base: "sm", sm: "md" }
        }
        pb={darkMode ? 0 : undefined}
        style={
          darkMode
            ? {
                display: "flex",
                flexDirection: "column",
                height: "100dvh",
                overflow: "hidden",
              }
            : undefined
        }
      >
        {withContainer ? (
          <Container
            size={containerSize}
            px={{ base: "sm", sm: "md", lg: "xl" }}
            py={isMobile ? "sm" : "md"}
          >
            {children}
          </Container>
        ) : (
          children
        )}
      </AppShell.Main>

      {!darkMode && (
        <AppFooter {...footerProps} transparent={transparentFooter} />
      )}
    </AppShell>
  );
}

export type { NavItem, AppHeaderProps, AppFooterProps };
