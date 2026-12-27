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

/**
 * Extract error code from various error shapes.
 * Handles API client HttpResponse.error, direct error objects, and nested patterns.
 * Note: HttpResponse extends fetch Response which has a `type` property (e.g., "cors")
 * that we must NOT use - we only want the API error's code/type.
 */
export function extractErrorCode(error: unknown): ErrorCode | null {
  if (!error || typeof error !== "object") return null;

  // API client HttpResponse pattern: { error: { code, message, type } }
  // This is the primary pattern for API errors
  if ("error" in error && error.error && typeof error.error === "object") {
    const nested = error.error as Record<string, unknown>;
    if ("code" in nested && typeof nested.code === "string") {
      return isKnownErrorCode(nested.code) ? nested.code : null;
    }
    if ("type" in nested && typeof nested.type === "string") {
      return isKnownErrorCode(nested.type) ? nested.type : null;
    }
  }

  // Direct code property (for plain error objects, not HttpResponse)
  if ("code" in error && typeof error.code === "string") {
    return isKnownErrorCode(error.code) ? error.code : null;
  }

  // Skip direct `type` property - HttpResponse.type is "cors"/"basic" etc, not an error code

  return null;
}

/**
 * Extract any error code string from an error, even if not known.
 * Used for including unknown codes in fallback messages.
 * Note: Skips Response.type which can be "cors"/"basic" etc.
 */
export function extractRawErrorCode(error: unknown): string | null {
  if (!error || typeof error !== "object") return null;

  // API client HttpResponse pattern: { error: { code, message, type } }
  if ("error" in error && error.error && typeof error.error === "object") {
    const nested = error.error as Record<string, unknown>;
    if ("code" in nested && typeof nested.code === "string") {
      return nested.code;
    }
    if ("type" in nested && typeof nested.type === "string") {
      return nested.type;
    }
  }

  // Direct code property only (skip type - Response.type is "cors" etc)
  if ("code" in error && typeof error.code === "string") {
    return error.code;
  }

  return null;
}

/**
 * The message of an API refusal ({ error: { error, code } }), as the server
 * wrote it: for detail beside a translated text, never as the text itself.
 */
export function extractRawErrorMessage(error: unknown): string | null {
  if (!error || typeof error !== "object" || !("error" in error)) return null;
  const nested = (error as { error?: unknown }).error;
  if (nested && typeof nested === "object" && "error" in nested) {
    const message = (nested as { error?: unknown }).error;
    return typeof message === "string" ? message : null;
  }
  return null;
}
