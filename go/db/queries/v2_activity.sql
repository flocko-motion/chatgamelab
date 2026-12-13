-- v2: activity and what lies in an area of the usage page (#541): the days
-- accounts were active, marked by the core as it resolves a caller, and the
-- counts of persons, workshops, games and organisations in the whole site,
-- an organisation or a workshop. core/activity.go has checked that the
-- caller may see the area.

-- name: V2MarkActive :exec
-- The account was active today (UTC, as usage.day). A day already marked
-- stays as it is.
INSERT INTO account_activity (user_id, day)
VALUES (sqlc.arg(user_id)::uuid, (now() AT TIME ZONE 'UTC')::date)
ON CONFLICT DO NOTHING;

-- name: V2ActivitySince :one
-- The day activity began to be counted, YYYY-MM-DD.
SELECT COALESCE((SELECT to_char(activity_since, 'YYYY-MM-DD') FROM system_settings LIMIT 1), '')::text;

-- name: V2AreaWorkshopOrganisation :one
-- The organisation of a workshop that is not deleted, the area's gate.
SELECT w.institution_id FROM workshop w WHERE w.id = sqlc.arg(id)::uuid AND w.deleted_at IS NULL;

-- name: V2AreaPersons :many
-- The persons of an area, one row each: the whole site's every account
-- (neither id set), an organisation's head and staff, a workshop's guests.
-- An account's role is chosen as for the caller (V2ReadCaller); one still
-- registering has none (''). Per person: when the account was made, the days
-- it was active from from_day to to_day, the last day it was active, and
-- whether it has a key of its own that worked once (a row in usage, deleted
-- keys included, or a check that succeeded).
WITH person AS (
  SELECT u.id, COALESCE(u.name, '')::text AS name, u.created_at, COALESCE(r.role, '')::text AS role
  FROM app_user u
  LEFT JOIN user_role r ON r.id = (
    SELECT ur.id FROM user_role ur
    WHERE ur.user_id = u.id
    ORDER BY CASE WHEN ur.role = 'guest' THEN 1 ELSE 0 END, ur.created_at DESC
    LIMIT 1
  )
  WHERE u.deleted_at IS NULL
    AND (   (sqlc.narg(institution)::uuid IS NULL AND sqlc.narg(workshop)::uuid IS NULL)
         OR (r.role IN ('head', 'staff') AND r.institution_id = sqlc.narg(institution)::uuid)
         OR (r.role = 'guest' AND r.workshop_id = sqlc.narg(workshop)::uuid))
)
SELECT
  p.id, p.name, p.role, p.created_at,
  COALESCE((SELECT COUNT(*) FROM account_activity a
            WHERE a.user_id = p.id AND a.day >= sqlc.arg(from_day)::date AND a.day <= sqlc.arg(to_day)::date), 0)::bigint AS active_days,
  COALESCE((SELECT to_char(MAX(a.day), 'YYYY-MM-DD') FROM account_activity a WHERE a.user_id = p.id), '')::text AS last_active,
  EXISTS (
    SELECT 1 FROM api_key k
    WHERE k.user_id = p.id
      AND (k.last_usage_success IS TRUE OR EXISTS (SELECT 1 FROM usage u WHERE u.api_key_id = k.id))
  )::bool AS own_key
FROM person p
ORDER BY p.name;

-- name: V2AreaWorkshops :one
-- The workshops of the whole site (no id) or of an organisation, and those
-- of them in which a session was started from from_day to to_day.
SELECT
  COUNT(*)::bigint AS total,
  COUNT(*) FILTER (WHERE EXISTS (
    SELECT 1 FROM play p
    WHERE p.workshop_id = w.id
      AND (p.started_at AT TIME ZONE 'UTC')::date >= sqlc.arg(from_day)::date
      AND (p.started_at AT TIME ZONE 'UTC')::date <= sqlc.arg(to_day)::date))::bigint AS active
FROM workshop w
WHERE w.deleted_at IS NULL
  AND (sqlc.narg(institution)::uuid IS NULL OR w.institution_id = sqlc.narg(institution)::uuid);

-- name: V2AreaGames :one
-- The games of an area, and those of them made from from_day to to_day: the
-- whole site's every game (neither id set); an organisation's, made in one
-- of its workshops or by its head or staff while they are (as "of own
-- organisation" in V2GameCards); a workshop's, made in it.
SELECT
  COUNT(*)::bigint AS total,
  COUNT(*) FILTER (WHERE (g.created_at AT TIME ZONE 'UTC')::date >= sqlc.arg(from_day)::date
                     AND (g.created_at AT TIME ZONE 'UTC')::date <= sqlc.arg(to_day)::date)::bigint AS new
FROM game g
LEFT JOIN workshop w ON w.id = g.workshop_id
LEFT JOIN user_role cr ON cr.id = (
  SELECT ur.id FROM user_role ur
  WHERE ur.user_id = g.created_by AND ur.role IN ('head', 'staff')
  ORDER BY ur.created_at DESC
  LIMIT 1
)
WHERE g.deleted_at IS NULL
  AND (   (sqlc.narg(institution)::uuid IS NULL AND sqlc.narg(workshop)::uuid IS NULL)
       OR w.institution_id = sqlc.narg(institution)::uuid
       OR cr.institution_id = sqlc.narg(institution)::uuid
       OR g.workshop_id = sqlc.narg(workshop)::uuid);

-- name: V2AreaOrganisations :one
-- The site's organisations: all, the suspended ones (by an admin, or while
-- their newest consent entry is no consent), and those whose newest consent
-- entry is no consent to the current declaration.
SELECT
  COUNT(*)::bigint AS total,
  COUNT(*) FILTER (WHERE o.suspended_at IS NOT NULL OR institution_consent_lacking(o.id))::bigint AS suspended,
  COUNT(*) FILTER (WHERE NOT COALESCE((
    SELECT c.kind = 'consent' AND c.declaration_version = sqlc.arg(current_declaration)::text
    FROM institution_consent c
    WHERE c.institution_id = o.id
    ORDER BY c.created_at DESC
    LIMIT 1), false))::bigint AS without_consent
FROM institution o
WHERE o.deleted_at IS NULL;
