// package: obj / application error types
// type:    data
// job:     defines AppError, frontend-facing error codes, and typed error constructors
// limits:  error values only; HTTP mapping lives elsewhere (-> obj http_error, api)
package obj

import "fmt"

// Common error codes that frontend can handle
const (
	ErrCodeGeneric                   = "error"
	ErrCodeValidation                = "validation_error"
	ErrCodeUnauthorized              = "unauthorized"
	ErrCodeForbidden                 = "forbidden"
	ErrCodeNotFound                  = "not_found"
	ErrCodeConflict                  = "conflict"
	ErrCodeInvalidPlatform           = "invalid_platform"
	ErrCodeInvalidInput              = "invalid_input"
	ErrCodeServerError               = "server_error"
	ErrCodeUserNotRegistered         = "user_not_registered"
	ErrCodeDuplicateName             = "duplicate_name"
	ErrCodeNameTooLong               = "name_too_long"
	ErrCodeProfaneName               = "profane_name"
	ErrCodeNoApiKey                  = "no_api_key"
	ErrCodeSponsoredApiKeyNotWorking = "sponsored_api_key_not_working"
	ErrCodeLastHead                  = "last_head"
	ErrCodePublicSlugTaken           = "public_slug_taken"
	ErrCodePublicSlugInvalid         = "public_slug_invalid"
	ErrCodePublicDescriptionTooLong  = "public_description_too_long"
	ErrCodePublicLinksInvalid        = "public_links_invalid"

	// Organisations registering themselves
	ErrCodeInstitutionAgeNotAllowed    = "institution_age_not_allowed"    // only an adult registers an organisation
	ErrCodeInstitutionNameTaken        = "institution_name_taken"         // another organisation has the name
	ErrCodeEmailBelongsToOtherAccount  = "email_belongs_to_other_account" // the email is another account's
	ErrCodeDeclarationVersionOutdated  = "declaration_version_outdated"   // the declaration changed since it was shown
	ErrCodeInstitutionConsentsRequired = "institution_consents_required"  // a consent the form asks for is missing
	ErrCodeOrganisationSuspended       = "organisation_suspended"         // the caller's organisation is suspended
	ErrCodeGuestStays                  = "guest_stays"                    // a guest's place is fixed: they accept no invite

	// AI-specific error codes
	ErrCodeAiError                  = "ai_error"
	ErrCodeInvalidJsonSchema        = "invalid_json_schema"
	ErrCodeInvalidApiKey            = "invalid_api_key"
	ErrCodeBillingNotActive         = "billing_not_active"
	ErrCodeOrgVerificationRequired  = "organization_verification_required"
	ErrCodeRateLimitExceeded        = "rate_limit_exceeded"
	ErrCodeInsufficientQuota        = "insufficient_quota"
	ErrCodeContentFiltered          = "content_filtered"
	ErrCodePreviousResponseNotFound = "previous_response_not_found"

	// Cover upload error codes
	ErrCodeCoverRefused  = "cover_refused"  // the picture does not keep to the youth-protection rule
	ErrCodeCoverUnsigned = "cover_unsigned" // the picture carries no ChatGameLab signature
	ErrCodeNotAPicture   = "not_a_picture"  // the upload is no PNG or JPEG
	ErrCodeFileTooLarge  = "file_too_large"
	ErrCodeNotAHead      = "not_a_head" // the upload is no head for a live character

	// A session shared with its feedback (api: sessionTexts)
	ErrCodeSessionNotShareable = "session_not_shareable" // the session cannot be loaded now

	// A verified page's addresses (core: checkPageURLs)
	ErrCodePageURLInvalid     = "page_url_invalid"     // the page's address is no full web address
	ErrCodeCallbackURLInvalid = "callback_url_invalid" // the callback is no full web address
	ErrCodeCallbackOffSite    = "callback_off_site"    // the callback is not on the page's site
)

// Error type constructors

// ErrValidation returns a validation AppError with the given message.
func ErrValidation(message string) *AppError {
	return NewAppError(ErrCodeValidation, message)
}

// ErrValidationf returns a validation AppError with a formatted message.
func ErrValidationf(format string, args ...any) *AppError {
	return NewAppError(ErrCodeValidation, fmt.Sprintf(format, args...))
}

// ErrUnauthorized returns an unauthorized AppError with the given message.
func ErrUnauthorized(message string) *AppError {
	return NewAppError(ErrCodeUnauthorized, message)
}

// ErrForbidden returns a forbidden AppError with the given message.
func ErrForbidden(message string) *AppError {
	return NewAppError(ErrCodeForbidden, message)
}

// ErrNotFound returns a not-found AppError with the given message.
func ErrNotFound(message string) *AppError {
	return NewAppError(ErrCodeNotFound, message)
}

// ErrConflict returns a conflict AppError with the given message.
func ErrConflict(message string) *AppError {
	return NewAppError(ErrCodeConflict, message)
}

// ErrInvalidPlatformf returns an invalid-platform AppError with a formatted message.
func ErrInvalidPlatformf(format string, args ...any) *AppError {
	return NewAppError(ErrCodeInvalidPlatform, fmt.Sprintf(format, args...))
}

// ErrInvalidInput returns an invalid-input AppError with the given message.
func ErrInvalidInput(message string) *AppError {
	return NewAppError(ErrCodeInvalidInput, message)
}

// ErrServerError returns a server-error AppError with the given message.
func ErrServerError(message string) *AppError {
	return NewAppError(ErrCodeServerError, message)
}

// ErrServerErrorf returns a server-error AppError with a formatted message.
func ErrServerErrorf(format string, args ...any) *AppError {
	return NewAppError(ErrCodeServerError, fmt.Sprintf(format, args...))
}

// ErrDuplicateNamef returns a duplicate-name AppError with a formatted message.
func ErrDuplicateNamef(format string, args ...any) *AppError {
	return NewAppError(ErrCodeDuplicateName, fmt.Sprintf(format, args...))
}

// ErrPublicSlugTaken returns an AppError for a public page link another workshop holds.
func ErrPublicSlugTaken(message string) *AppError {
	return NewAppError(ErrCodePublicSlugTaken, message)
}

// ErrPublicSlugInvalid returns an AppError for a public page link that breaks the format rules.
func ErrPublicSlugInvalid(message string) *AppError {
	return NewAppError(ErrCodePublicSlugInvalid, message)
}

// ErrPublicLinksInvalid returns an AppError for further reading the public page may not show.
func ErrPublicLinksInvalid(message string) *AppError {
	return NewAppError(ErrCodePublicLinksInvalid, message)
}

// ErrPublicDescriptionTooLong returns an AppError for an over-long public page text.
func ErrPublicDescriptionTooLong(message string) *AppError {
	return NewAppError(ErrCodePublicDescriptionTooLong, message)
}

// ErrNameTooLong returns a name-too-long AppError with the given message.
func ErrNameTooLong(message string) *AppError {
	return NewAppError(ErrCodeNameTooLong, message)
}

// ErrProfaneName returns a profane-name AppError with the given message.
func ErrProfaneName(message string) *AppError {
	return NewAppError(ErrCodeProfaneName, message)
}

// ErrAiError returns an AI-error AppError with the given message.
func ErrAiError(message string) *AppError {
	return NewAppError(ErrCodeAiError, message)
}

// ErrAiErrorf returns an AI-error AppError with a formatted message.
func ErrAiErrorf(format string, args ...any) *AppError {
	return NewAppError(ErrCodeAiError, fmt.Sprintf(format, args...))
}

// AppError is a custom error type that carries an HTTP error code.
// It implements the standard error interface while providing additional context.
type AppError struct {
	Code    string // Machine-readable error code (e.g., "not_found", "unauthorized")
	Message string // Human-readable error message
	Err     error  // Optional underlying error for wrapping
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap implements the errors.Unwrap interface for error wrapping
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError with the given code and message
func NewAppError(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}
