import { ApiError, ConnectionLostError, ServerError } from "@/api/types";

/**
 * Centralized backend error codes.
 * These match the error codes defined in the Go backend.
 */
export const ErrorCodes = {
  GENERIC: "error",
  VALIDATION: "validation_error",
  UNAUTHORIZED: "unauthorized",
  FORBIDDEN: "forbidden",
  NOT_FOUND: "not_found",
  CONFLICT: "conflict",
  INVALID_PLATFORM: "invalid_platform",
  INVALID_INPUT: "invalid_input",
  SERVER_ERROR: "server_error",
  USER_NOT_REGISTERED: "user_not_registered",
  DUPLICATE_NAME: "duplicate_name",
  NAME_TOO_LONG: "name_too_long",
  PROFANE_NAME: "profane_name",
  // Public workshop page link and text
  PUBLIC_SLUG_TAKEN: "public_slug_taken",
  PUBLIC_SLUG_INVALID: "public_slug_invalid",
  PUBLIC_DESCRIPTION_TOO_LONG: "public_description_too_long",
  // Auth-related error codes
  AUTH_WORKSHOP_INACTIVE: "auth_workshop_inactive",
  // Site-wide lock after too many guessed invite/re-login codes (server: tokenlock)
  TOKEN_LOCKED: "token_locked",
  // A guest's place is fixed: a guest accepts no invite (server: core.AcceptInvite)
  GUEST_STAYS: "guest_stays",
  // Organisations registering themselves
  INSTITUTION_AGE_NOT_ALLOWED: "institution_age_not_allowed",
  INSTITUTION_NAME_TAKEN: "institution_name_taken",
  EMAIL_BELONGS_TO_OTHER_ACCOUNT: "email_belongs_to_other_account",
  DECLARATION_VERSION_OUTDATED: "declaration_version_outdated",
  INSTITUTION_CONSENTS_REQUIRED: "institution_consents_required",
  // The caller's organisation is suspended: by an admin, or for want of a consent
  ORGANISATION_SUSPENDED: "organisation_suspended",
  // The site's updates (server: schemaf's /api/updates)
  UPDATER_NOT_ENABLED: "updater_not_enabled",
  VERSION_NOT_AVAILABLE: "version_not_available",
  INSTALL_RUNNING: "install_running",
  CHECK_RUNNING: "check_running",
  CHECK_TOO_SOON: "check_too_soon",
  // A verified page's addresses (server: core.checkPageURLs)
  PAGE_URL_INVALID: "page_url_invalid",
  CALLBACK_URL_INVALID: "callback_url_invalid",
  CALLBACK_OFF_SITE: "callback_off_site",
  // An uploaded file is no head for a live character (server: avatar.Parse)
  NOT_A_HEAD: "not_a_head",
  // Giving feedback in a session: the form was edited meanwhile, or the session cannot go along now
  FEEDBACK_FORM_CHANGED: "feedback_form_changed",
  SESSION_NOT_SHAREABLE: "session_not_shareable",
  // AI-related error codes
  INVALID_API_KEY: "invalid_api_key",
  NO_API_KEY: "no_api_key",
  INVALID_JSON_SCHEMA: "invalid_json_schema",
  ORG_VERIFICATION_REQUIRED: "organization_verification_required",
  BILLING_NOT_ACTIVE: "billing_not_active",
  RATE_LIMIT_EXCEEDED: "rate_limit_exceeded",
  INSUFFICIENT_QUOTA: "insufficient_quota",
  CONTENT_FILTERED: "content_filtered",
  PREVIOUS_RESPONSE_NOT_FOUND: "previous_response_not_found",
  AI_ERROR: "ai_error",
  // Client-side error codes (not from backend)
  NETWORK_ERROR: "network_error",
} as const;

export type ErrorCode = (typeof ErrorCodes)[keyof typeof ErrorCodes];

/**
 * Check if a value is a known error code.
 */
export function isKnownErrorCode(code: string): code is ErrorCode {
  return Object.values(ErrorCodes).includes(code as ErrorCode);
}

/** The code the API answered a failed call with, known to the web app or not; null for any other error. */
export function extractRawErrorCode(error: unknown): string | null {
  return (error instanceof ApiError && error.code) || null;
}

/** The code the API answered a failed call with, if the web app knows it. */
export function extractErrorCode(error: unknown): ErrorCode | null {
  const code = extractRawErrorCode(error);
  return code !== null && isKnownErrorCode(code) ? code : null;
}

/** What an answer without a code of its own says, by its status. */
const STATUS_CODES: Readonly<Record<number, ErrorCode>> = {
  401: ErrorCodes.UNAUTHORIZED,
  403: ErrorCodes.FORBIDDEN,
  404: ErrorCodes.NOT_FOUND,
  422: ErrorCodes.VALIDATION,
};

/**
 * The code that says what to tell the user about any error: the API's own
 * where it has a text, else the kind of failure. An unknown code stays as it
 * is, for the generic text to name.
 */
export function errorCodeOf(error: unknown): string {
  if (error instanceof ConnectionLostError) return ErrorCodes.NETWORK_ERROR;
  if (!(error instanceof ApiError)) return ErrorCodes.GENERIC;
  const known = extractErrorCode(error);
  if (known && known !== ErrorCodes.GENERIC) return known;
  if (error instanceof ServerError) return ErrorCodes.SERVER_ERROR;
  return error.code || STATUS_CODES[error.status] || ErrorCodes.GENERIC;
}

/**
 * The message of an API refusal, as the server wrote it: for detail beside a
 * translated text, never as the text itself.
 */
export function extractRawErrorMessage(error: unknown): string | null {
  return (error instanceof ApiError && error.message) || null;
}
