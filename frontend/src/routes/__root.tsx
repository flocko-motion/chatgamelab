import { createRootRoute, Outlet, useNavigate } from "@tanstack/react-router";
import { Center, Loader, useMantineTheme } from "@mantine/core";
import {
  IconMessage,
  IconMessageCircle,
  IconHome,
  IconBuilding,
  IconUsers,
  IconCoinEuro,
  IconSchool,
  IconSettings,
  IconTools,
  IconShield,
} from "@tabler/icons-react";
import { useTranslation } from "react-i18next";
import { useEffect } from "react";
import { AppLayout, type NavItem } from "../common/components/Layout";
import { InactiveWorkshopMessage } from "../common/components/InactiveWorkshopMessage";
import { useConfirmLeave, useLeavePageGuard } from "../common/hooks/useUnsavedChanges";
import { useAuth } from "../providers/AuthProvider";
import { useWorkshopMode } from "../providers/WorkshopModeProvider";
import { OrganisationSuspendedMessage } from "../common/components/OrganisationSuspendedMessage";
import { NewAccountRegistration, DeclarationConsentPage } from "../features/organization-registration";
import { useLocation } from "@tanstack/react-router";
import { ROUTES } from "../common/routes/routes";
import { PUBLIC_WORKSHOP_PREFIX } from "../common/lib/publicWorkshop";
import { CODE_LINK_PREFIX } from "../common/lib/wordToken";
import { PlaybackHost } from "../features/play/PlaybackHost";
import { ViewGameButton } from "../features/play/components/ViewGameButton";
import { useGameNeedsRoom } from "../features/play/hooks/useGameFrame";
import { playbackTarget } from "../features/play/playback";
import {
  isAdmin,
  getUserInstitutionId,
  hasRole,
  Role,
} from "../common/lib/roles";

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const {
    isLoading,
    needsRegistration,
    registrationData,
    isAuthenticated,
    backendUser,
    isGuest,
    isWorkshopInactive,
    standing,
    logout,
  } = useAuth();
  const { isInWorkshopMode, activeWorkshopName, exitWorkshopMode } =
    useWorkshopMode();
  const { t } = useTranslation("navigation");
  const confirmLeave = useConfirmLeave();
  useLeavePageGuard();
  const location = useLocation();
  const navigate = useNavigate();
  const theme = useMantineTheme();
  const pathname = location.pathname;
  const isHomePage = pathname === ROUTES.HOME;
  // The usage page opened for the whole site, as the admin panel opens it.
  const isSiteUsage =
    pathname.startsWith(ROUTES.USAGE) &&
    !["apiKeyId", "institutionId", "workshopId"].some((scope) => scope in location.search);

  // Workshop mode: Guests OR staff/head who entered workshop mode
  const isInWorkshopUI = isGuest || isInWorkshopMode;

  // Guest play route (anonymous access via share token)
  const isGuestPlayRoute = pathname.startsWith("/play/");

  // The play routes host the playback-engine, edge to edge
  const playback = playbackTarget(pathname);
  const gameNeedsRoom = useGameNeedsRoom(playback?.kind === "session" ? playback.id : null);

  // Public routes that don't require authentication
  const isLandingPage = pathname === ROUTES.LANDING;
  const isPublicRoute =
    isHomePage ||
    isLandingPage ||
    pathname.startsWith(ROUTES.AUTH_LOGIN) ||
    pathname.startsWith(ROUTES.AUTH_REGISTER) ||
    pathname.startsWith(ROUTES.AUTH_LOGOUT) ||
    pathname.startsWith(ROUTES.INVITES) ||
    pathname === ROUTES.CODE ||
    pathname.startsWith(CODE_LINK_PREFIX) ||
    pathname.startsWith(PUBLIC_WORKSHOP_PREFIX) ||
    isGuestPlayRoute ||
    // A guest's session is reachable with its id; an account's is refused in the frame
    pathname.startsWith("/sessions/");

  // Routes that Guests are allowed to access
  const isGuestAllowedRoute =
    pathname === ROUTES.MY_WORKSHOP ||
    pathname === ROUTES.PROFILE ||
    pathname.startsWith("/sessions/") ||
    pathname.includes("/play");

  // Determine layout variant based on auth state
  const isFullyAuthenticated =
    isAuthenticated && backendUser && !needsRegistration;
  const useAuthenticatedLayout = isFullyAuthenticated && !isHomePage && !isLandingPage;

  // Redirect to homepage only if NOT authenticated (not just waiting for backend user)
  // If authenticated but backendUser is still loading, keep showing loader instead of redirecting
  const shouldRedirect =
    !isLoading && !isAuthenticated && !isPublicRoute && !needsRegistration;

  // Authenticated (e.g. Auth0 session) but backend user not available —
  // redirect to homepage instead of rendering pages without a header
  const shouldRedirectNoBackendUser =
    !isLoading && isAuthenticated && !backendUser && !needsRegistration && !isPublicRoute;

  // Redirect Guests to my-workshop if they try to access other routes
  const shouldRedirectGuest =
    !isLoading && isGuest && !isPublicRoute && !isGuestAllowedRoute;

  // Redirect workshop mode users from dashboard to my-workshop
  const shouldRedirectWorkshopMode =
    !isLoading && isInWorkshopMode && pathname === ROUTES.DASHBOARD;

  // All hooks must be called before any early returns
  useEffect(() => {
    if (shouldRedirect) {
      // Always go to / — the routing hub decides where to send the user
      navigate({ to: ROUTES.HOME });
    }
  }, [shouldRedirect, navigate]);

  // Redirect Guests to my-workshop
  useEffect(() => {
    if (shouldRedirectGuest) {
      navigate({ to: ROUTES.MY_WORKSHOP as "/" });
    }
  }, [shouldRedirectGuest, navigate]);

  // Redirect workshop mode users from dashboard to my-workshop
  useEffect(() => {
    if (shouldRedirectWorkshopMode) {
      navigate({ to: ROUTES.MY_WORKSHOP as "/" });
    }
  }, [shouldRedirectWorkshopMode, navigate]);

  // Redirect to homepage when authenticated but backend user unavailable
  useEffect(() => {
    if (shouldRedirectNoBackendUser) {
      navigate({ to: ROUTES.HOME });
    }
  }, [shouldRedirectNoBackendUser, navigate]);

  // Organization/Workshop permissions - needed early for nav items
  const userInstitutionId = getUserInstitutionId(backendUser);
  const canManageOrgApiKeys =
    hasRole(backendUser, Role.Head) || hasRole(backendUser, Role.Staff);

  // Navigation items for authenticated header
  // Workshop mode users (Guests OR staff/head in workshop mode) see "My Workshop"
  // Staff/Head in workshop mode also see "Workshop Settings" to manage workshops
  const workshopNavItems: NavItem[] = [
    {
      label: t("myWorkshop"),
      icon: <IconSchool size={18} />,
      onClick: () => navigate({ to: ROUTES.MY_WORKSHOP as "/" }),
      active:
        pathname === ROUTES.MY_WORKSHOP ||
        pathname.startsWith("/sessions/") ||
        pathname.includes("/play"),
    },
  ];

  // Add Create Game for Staff/Head in workshop mode (not for Guests)
  if (!isGuest) {
    workshopNavItems.push({
      label: t("createGame"),
      icon: <IconTools size={18} />,
      onClick: () => navigate({ to: ROUTES.GAME_CREATE as "/" }),
      active: false,
    });
  }

  // Add Workshop Settings for Staff/Head in workshop mode (not for Guests)
  if (isInWorkshopMode && !isGuest && canManageOrgApiKeys) {
    workshopNavItems.push({
      label: t("workshopSettings"),
      icon: <IconSettings size={18} />,
      onClick: () => navigate({ to: ROUTES.MY_WORKSHOP_SETTINGS as "/" }),
      active: pathname === ROUTES.MY_WORKSHOP_SETTINGS,
    });
  }

  const navItems: NavItem[] = isInWorkshopUI
    ? workshopNavItems
    : [
        {
          label: t("dashboard"),
          icon: <IconHome size={18} />,
          onClick: () => navigate({ to: ROUTES.DASHBOARD }),
          active: pathname === ROUTES.DASHBOARD,
        },
        {
          label: t("createGame"),
          icon: <IconTools size={18} />,
          onClick: () => navigate({ to: ROUTES.GAME_CREATE as "/" }),
          active: false,
        },
        {
          label: t("allGames"),
          icon: <IconMessage size={18} />,
          onClick: () => navigate({ to: ROUTES.ALL_GAMES as "/" }),
          active:
            (pathname.startsWith(ROUTES.ALL_GAMES) && pathname !== ROUTES.GAME_CREATE) ||
            pathname.startsWith(ROUTES.SESSIONS),
        },
      ];

  // Organization navigation - visible only if user has an organization and is NOT in workshop mode
  // Workshop mode users should not see organization details
  if (userInstitutionId && !isInWorkshopUI) {
    navItems.push({
      label: t("myOrganization"),
      icon: <IconBuilding size={18} />,
      onClick: () => navigate({ to: ROUTES.MY_ORGANIZATION as "/" }),
      active: pathname.startsWith(ROUTES.MY_ORGANIZATION),
    });
  }

  // Admin-only navigation items
  if (isAdmin(backendUser)) {
    navItems.push({
      label: t("adminPanel"),
      icon: <IconShield size={18} />,
      active:
        pathname.startsWith(ROUTES.ADMIN_SERVER_SETTINGS) ||
        pathname.startsWith(ROUTES.ADMIN_ORGANIZATIONS) ||
        pathname.startsWith(ROUTES.ADMIN_USERS) ||
        pathname.startsWith(ROUTES.ADMIN_FEEDBACK) ||
        isSiteUsage,
      children: [
        {
          label: t("serverSettings"),
          icon: <IconSettings size={18} />,
          onClick: () => navigate({ to: ROUTES.ADMIN_SERVER_SETTINGS as "/" }),
          active: pathname.startsWith(ROUTES.ADMIN_SERVER_SETTINGS),
        },
        {
          label: t("manageOrganizations"),
          icon: <IconBuilding size={18} />,
          onClick: () => navigate({ to: ROUTES.ADMIN_ORGANIZATIONS as "/" }),
          active: pathname.startsWith(ROUTES.ADMIN_ORGANIZATIONS),
        },
        {
          label: t("manageUsers"),
          icon: <IconUsers size={18} />,
          onClick: () => navigate({ to: ROUTES.ADMIN_USERS as "/" }),
          active: pathname.startsWith(ROUTES.ADMIN_USERS),
        },
        {
          label: t("orgFeedback"),
          icon: <IconMessageCircle size={18} />,
          onClick: () => navigate({ to: ROUTES.ADMIN_FEEDBACK as "/" }),
          active: pathname.startsWith(ROUTES.ADMIN_FEEDBACK),
        },
        {
          label: t("usage"),
          icon: <IconCoinEuro size={18} />,
          onClick: () => navigate({ to: ROUTES.USAGE as "/" }),
          active: isSiteUsage,
        },
      ],
    });
  }

  // Header navigation callbacks
  // Guests have minimal access, staff/head/individual in workshop mode keep full user actions
  const headerProps = useAuthenticatedLayout
    ? isInWorkshopUI
      ? {
          isGuest: isGuest, // Guests show minimal header
          isInWorkshopMode: isInWorkshopMode, // Staff/head/individual in workshop mode
          workshopName: activeWorkshopName,
          onExitWorkshopMode: isInWorkshopMode
            ? async () => {
                if (!(await confirmLeave())) return;
                await exitWorkshopMode();
                const destination = hasRole(backendUser, Role.Individual)
                  ? ROUTES.DASHBOARD
                  : ROUTES.MY_ORGANIZATION;
                navigate({ to: destination as "/" });
              }
            : undefined,
          // Staff/head/individual in workshop mode keep access to profile/settings/api-keys
          ...(isInWorkshopMode && {
            onSettingsClick: () => navigate({ to: ROUTES.SETTINGS }),
            onProfileClick: () => navigate({ to: ROUTES.PROFILE }),
            onApiKeysClick: () => navigate({ to: ROUTES.API_KEYS }),
          }),
        }
      : {
          onSettingsClick: () => navigate({ to: ROUTES.SETTINGS }),
          onProfileClick: () => navigate({ to: ROUTES.PROFILE }),
          onApiKeysClick: () => navigate({ to: ROUTES.API_KEYS }),
        }
    : undefined;

  // Play routes: one layout and one host for all of them, which comes to a
  // session on the platform's launch panel before the frame mounts. Guests
  // get the header with logo, Contact and Language. Checked before auth
  // loading; the host waits for it before launching. The game fills the
  // screen, so the phone's tab bar stays away: it would cover the controls.
  if (playback && !shouldRedirect && !shouldRedirectGuest) {
    return (
      <AppLayout
        variant="authenticated"
        background="#e8e8ec"
        darkMode={true}
        withContainer={false}
        hideHeader={gameNeedsRoom}
        navItems={isFullyAuthenticated ? navItems : []}
        headerProps={
          isFullyAuthenticated
            ? {
                ...headerProps,
                withoutTabBar: true,
                // A running session's game, to look at or edit; not for
                // players who are not signed in.
                pageAction:
                  playback.kind === "session" ? (
                    <ViewGameButton sessionId={playback.id} />
                  ) : undefined,
              }
            : { isSignedOut: true }
        }
      >
        <PlaybackHost target={playback} />
      </AppLayout>
    );
  }

  // A visitor of a public workshop page who is not logged in gets the signed-out
  // header on a light page, also while auth is still initializing.
  if (
    pathname.startsWith(PUBLIC_WORKSHOP_PREFIX) &&
    !isFullyAuthenticated &&
    !needsRegistration
  ) {
    return (
      <AppLayout
        variant="authenticated"
        background={theme.other.colors.bgLandingGradient}
        navItems={[]}
        headerProps={{
          isSignedOut: true,
        }}
      >
        <Outlet />
      </AppLayout>
    );
  }

  // Show loading state while auth is initializing
  if (isLoading) {
    return (
      <AppLayout variant="public">
        <Center h="50vh">
          <Loader size="lg" />
        </Center>
      </AppLayout>
    );
  }

  // Show inactive workshop message for Guests
  if (isWorkshopInactive) {
    return (
      <AppLayout variant="public">
        <InactiveWorkshopMessage onLogout={logout} />
      </AppLayout>
    );
  }

  // The members of a suspended organisation see only why; a head whose
  // organisation lacks the consent gives it
  if (standing.institutionSuspension && !isPublicRoute) {
    const consentWanted = standing.institutionSuspension === "consent";
    return (
      <AppLayout variant="public">
        {consentWanted && standing.mayConsentForInstitution ? (
          <DeclarationConsentPage onLogout={logout} />
        ) : (
          <OrganisationSuspendedMessage consentWanted={consentWanted} onLogout={logout} />
        )}
      </AppLayout>
    );
  }

  // Show registration form if user needs to complete registration
  if (needsRegistration && registrationData) {
    return (
      <>
        <AppLayout
          variant="public"
          background={theme.other.colors.bgRegistrationGradient}
        >
          <NewAccountRegistration registrationData={registrationData} />
        </AppLayout>
      </>
    );
  }

  // Show loading while redirecting
  if (shouldRedirect) {
    return (
      <AppLayout variant="public">
        <Center h="50vh">
          <Loader size="lg" />
        </Center>
      </AppLayout>
    );
  }

  // Authenticated but no backend user — show loader while redirecting to homepage
  if (shouldRedirectNoBackendUser) {
    return (
      <AppLayout variant="public">
        <Center h="50vh">
          <Loader size="lg" />
        </Center>
      </AppLayout>
    );
  }

  return (
    <>
      <AppLayout
        variant={useAuthenticatedLayout ? "authenticated" : "public"}
        navItems={useAuthenticatedLayout ? navItems : undefined}
        background={theme.other.colors.bgLandingGradient}
        transparentFooter={isHomePage || isLandingPage}
        headerProps={headerProps}
      >
        <Outlet />
      </AppLayout>
    </>
  );
}
