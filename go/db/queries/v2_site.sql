-- v2: the site's settings and the backup log, read and written by the
-- secure core (core/site.go).

-- Carried over from v1 unchanged (#344); the core uses these.

-- name: V2GetLatestBackup :one
SELECT
  id,
  started_at,
  finished_at,
  success,
  filename,
  size_bytes,
  error
FROM backup_log
ORDER BY finished_at DESC
LIMIT 1;

-- name: V2GetSystemSettings :one
SELECT
  id,
  created_at,
  modified_at,
  default_ai_quality_tier,
  free_use_ai_quality_tier,
  prompt_constraint_u13,
  prompt_constraint_u13p,
  prompt_constraint_u18,
  free_use_api_key_share_id,
  branding,
  session_retention_hours,
  smtp_host,
  smtp_port,
  smtp_user,
  smtp_from,
  consent_copy_email,
  (smtp_password <> '')::bool AS smtp_password_set,
  feedback_form_id,
  feedback_privacy_note,
  feedback_consent_text,
  switched_off_halves
FROM system_settings
LIMIT 1;

-- name: V2SwitchedOffHalves :one
-- The halves of the genres no new session plays, read on every start (#738).
SELECT switched_off_halves FROM system_settings LIMIT 1;

-- name: V2SwitchHalf :exec
-- Switches one half on or off, leaving the others as they are (#738).
UPDATE system_settings
SET
  switched_off_halves = CASE WHEN @is_on::bool
    THEN array_remove(switched_off_halves, @half::text)
    ELSE array_append(array_remove(switched_off_halves, @half::text), @half::text)
  END,
  modified_at = now();

-- name: V2UpdateSiteFeedback :exec
-- The active site form (NULL: none), and the texts beside every form; empty
-- for the web app's default (#703).
UPDATE system_settings
SET
  feedback_form_id = sqlc.narg(form_id)::uuid,
  feedback_privacy_note = @privacy_note,
  feedback_consent_text = @consent_text,
  modified_at = now();

-- name: V2MailServer :one
-- The mail server a mail goes through, its password included: for sending
-- only, never shown (#621).
SELECT smtp_host, smtp_port, smtp_user, smtp_password, smtp_from, consent_copy_email
FROM system_settings
LIMIT 1;

-- name: V2UpdateMailSettings :exec
-- The mail server, all but its password (#621).
UPDATE system_settings
SET
  smtp_host = @host,
  smtp_port = @port,
  smtp_user = @username,
  smtp_from = @sender,
  consent_copy_email = @consent_copy_email,
  modified_at = now();

-- name: V2UpdateMailPassword :exec
-- The mail server's password; empty clears it (#621).
UPDATE system_settings
SET
  smtp_password = @password,
  modified_at = now();

-- name: V2UpdateSiteBranding :exec
-- Stores what the admin changed of the site's branding (#573).
UPDATE system_settings
SET
  branding = @branding,
  modified_at = now();

-- name: V2UpdateSessionRetentionHours :exec
-- How long a session not played is kept, in hours (#556).
UPDATE system_settings
SET
  session_retention_hours = @hours,
  modified_at = now();

-- name: V2SessionRetentionHours :one
-- The janitor's window, read on every pass (#556).
SELECT session_retention_hours FROM system_settings LIMIT 1;

-- name: V2UpdateDefaultAiQualityTier :exec
UPDATE system_settings
SET
  default_ai_quality_tier = $1,
  modified_at = now();

-- name: V2SetSiteFreeUseShare :exec
-- The share the site's free use pays by; NULL: none.
UPDATE system_settings
SET
  free_use_api_key_share_id = sqlc.narg(share_id)::uuid,
  modified_at = now();

-- Carried over from v1 for the core's system jobs and settings (#344).

-- name: V2UpdateFreeUseAiQualityTier :exec
UPDATE system_settings
SET
  free_use_ai_quality_tier = $1,
  modified_at = now();

-- name: V2UpdatePromptConstraintU13 :exec
UPDATE system_settings
SET
  prompt_constraint_u13 = $1,
  modified_at = now();

-- name: V2UpdatePromptConstraintU13p :exec
UPDATE system_settings
SET
  prompt_constraint_u13p = $1,
  modified_at = now();

-- name: V2UpdatePromptConstraintU18 :exec
UPDATE system_settings
SET
  prompt_constraint_u18 = $1,
  modified_at = now();
