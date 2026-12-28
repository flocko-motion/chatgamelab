/**
 * Centralized route constants for navigation
 *
 * This file provides type-safe route constants that can be imported
 * throughout the application instead of hardcoding route paths.
 *
 * Usage:
 *   navigate({ to: ROUTES.DASHBOARD })
 *   <Link to={ROUTES.PROFILE}>Profile</Link>
 */

export const ROUTES = {
  // Core pages
  HOME: "/",
  LANDING: "/landing",
  DASHBOARD: "/dashboard",
  PROFILE: "/profile",
  SETTINGS: "/settings",
  API_KEYS: "/api-keys",

  // Authentication routes
  AUTH_LOGIN: "/auth/login",
  AUTH_LOGOUT: "/auth/logout",
  AUTH_REGISTER: "/auth/register",

  // Auth0 specific routes
  AUTH0_CALLBACK: "/auth/login/auth0/callback",
  AUTH0_LOGOUT_CALLBACK: "/auth/logout/auth0/callback",

  // Invite routes (public - no auth required)
  INVITES: "/invites",
  GUEST_LOGIN: "/invites/guest/$token",
  // Typed invite or re-login code (words)
  CODE: "/code",
  // Public workshop page (public - no auth required)
  PUBLIC_WORKSHOP: "/w/$slug",

  // Workshop route of a Guest in a workshop
  MY_WORKSHOP: "/my-workshop",
  MY_WORKSHOP_SETTINGS: "/my-workshop/settings",

  // Games: every game the caller sees, one list with toggles (own,
  // sponsored, public, favorites); /my-games redirects to it.
  ALL_GAMES: "/games",
  GAME_DETAIL: "/games/$gameId",
  GAME_CREATE: "/games/create",

  // Game play routes (actual gameplay)
  GAME_PLAY: "/games/$gameId/play",
  // Guest play via private share token (anonymous, no auth)
  GUEST_PLAY: "/play",

  // Sessions (kept for direct session access)
  SESSIONS: "/sessions",
  SESSION_DETAIL: "/sessions/$sessionId",

  // Room routes
  ROOMS: "/rooms",
  ROOM_CREATE: "/rooms/create",
  ROOM_DETAIL: "/rooms/$roomId",
  ROOM_JOIN: "/rooms/$roomId/join",

  // Debug routes
  DEBUG: "/debug",
  DEBUG_ERROR: "/debug/error",

  // Admin routes
  ADMIN_SERVER_SETTINGS: "/admin/server-settings",
  ADMIN_ORGANIZATIONS: "/admin/organizations",
  ADMIN_USERS: "/admin/users",
  ADMIN_FEEDBACK: "/admin/feedback",
  ADMIN_HEADS: "/admin/heads",

  // What the use of AI models cost, for a key, an organisation, a workshop
  // (in the search) or the whole site
  USAGE: "/usage",

  // Organization routes
  MY_ORGANIZATION: "/my-organization",
} as const;

// Route groups for navigation menus
/** The admins' list of verified pages on the organisations page, as an anchor. */
export const ADMIN_VERIFIED_PAGES_ANCHOR = "verified-pages";

export const NAVIGATION_GROUPS = {
  MAIN: [ROUTES.HOME, ROUTES.LANDING, ROUTES.DASHBOARD],
  AUTH: [ROUTES.AUTH_LOGIN, ROUTES.AUTH_REGISTER],
  USER: [ROUTES.PROFILE, ROUTES.SETTINGS, ROUTES.API_KEYS],
  ALL_GAMES: [ROUTES.ALL_GAMES],
  ROOMS: [ROUTES.ROOMS, ROUTES.ROOM_CREATE],
  DEBUG: [ROUTES.DEBUG],
  ADMIN: [ROUTES.ADMIN_ORGANIZATIONS, ROUTES.ADMIN_USERS, ROUTES.ADMIN_FEEDBACK, ROUTES.ADMIN_HEADS],
} as const;

// Type helpers for route params
export type RouteParams = {
  gameId: string;
  roomId: string;
};

// Helper functions for dynamic routes
export const createGameDetailRoute = (gameId: string) => `/games/${gameId}`;
export const createGamePlayRoute = (gameId: string) => `/games/${gameId}/play`;
export const createRoomDetailRoute = (roomId: string) => `/rooms/${roomId}`;
export const createRoomJoinRoute = (roomId: string) => `/rooms/${roomId}/join`;
