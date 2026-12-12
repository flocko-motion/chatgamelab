-- v2: what stays of play and what keys paid (#502): the tables play and
-- usage, written by the core as sessions run and as editing spends
-- (core/usage.go, core/internal/sessionstore), and summed by the usage query.

-- name: V2CreatePlay :exec
-- The row a session leaves behind, made with the session. Where it is
-- played: its workshop's organisation, else the player's own (head, staff).
-- It starts when the session does, by the session's own clock, so both
-- convert its cost at the same month's exchange rate.
INSERT INTO play (session_id, started_at, game_id, workshop_id, institution_id, game_share_id)
SELECT sqlc.arg(session_id)::uuid, sqlc.arg(started_at)::timestamptz, sqlc.arg(game_id)::uuid, sqlc.narg(workshop_id)::uuid,
  COALESCE(
    (SELECT w.institution_id FROM workshop w WHERE w.id = sqlc.narg(workshop_id)::uuid),
    (SELECT r.institution_id FROM user_role r
     WHERE r.user_id = sqlc.arg(user_id)::uuid AND r.role IN ('head', 'staff') AND r.institution_id IS NOT NULL
     LIMIT 1)),
  sqlc.narg(game_share_id)::uuid;

-- name: V2CountPlayTurn :exec
-- One more input of the player's.
UPDATE play SET turns = turns + 1, last_turn_at = now() WHERE session_id = sqlc.arg(session_id)::uuid;

-- name: V2SetSessionPayer :exec
-- The share that pays for a session from here on: each resume settles it
-- anew.
UPDATE game_session SET api_key_share_id = sqlc.arg(share_id)::uuid WHERE id = sqlc.arg(id)::uuid;

-- name: V2SaveSessionUsage :exec
-- A session's running total for one model, as the engine reports it for the
-- whole session. The share paying now holds the total less what the
-- session's other shares hold, so a session that changed its payer counts
-- once. The day is the day the session started. A session without a play
-- row (begun before the table) and a share that used nothing leave no row.
WITH spent AS (
  SELECT
    (p.started_at AT TIME ZONE 'UTC')::date AS day, gs.id AS session_id, s.api_key_id, s.id AS api_key_share_id, gs.platform,
    GREATEST(sqlc.arg(input_tokens)::bigint - COALESCE(o.input_tokens, 0), 0)::bigint                             AS input_tokens,
    GREATEST(sqlc.arg(cached_input_tokens)::bigint - COALESCE(o.cached_input_tokens, 0), 0)::bigint               AS cached_input_tokens,
    GREATEST(sqlc.arg(output_tokens)::bigint - COALESCE(o.output_tokens, 0), 0)::bigint                           AS output_tokens,
    GREATEST(sqlc.arg(audio_input_tokens)::bigint - COALESCE(o.audio_input_tokens, 0), 0)::bigint                 AS audio_input_tokens,
    GREATEST(sqlc.arg(cached_audio_input_tokens)::bigint - COALESCE(o.cached_audio_input_tokens, 0), 0)::bigint   AS cached_audio_input_tokens,
    GREATEST(sqlc.arg(audio_output_tokens)::bigint - COALESCE(o.audio_output_tokens, 0), 0)::bigint               AS audio_output_tokens,
    GREATEST(sqlc.arg(audio_seconds)::double precision - COALESCE(o.audio_seconds, 0), 0)::double precision       AS audio_seconds,
    GREATEST(sqlc.arg(images)::bigint - COALESCE(o.images, 0), 0)::bigint                                         AS images,
    GREATEST(sqlc.arg(cost_usd)::double precision - COALESCE(o.cost_usd, 0), 0)::double precision                 AS cost_usd
  FROM game_session gs
  JOIN play p          ON p.session_id = gs.id
  JOIN api_key_share s ON s.id = gs.api_key_share_id
  LEFT JOIN LATERAL (
    SELECT SUM(u.input_tokens) AS input_tokens, SUM(u.cached_input_tokens) AS cached_input_tokens,
      SUM(u.output_tokens) AS output_tokens, SUM(u.audio_input_tokens) AS audio_input_tokens,
      SUM(u.cached_audio_input_tokens) AS cached_audio_input_tokens, SUM(u.audio_output_tokens) AS audio_output_tokens,
      SUM(u.audio_seconds) AS audio_seconds, SUM(u.images) AS images, SUM(u.cost_usd) AS cost_usd
    FROM usage u
    WHERE u.purpose = 'play' AND u.session_id = gs.id AND u.platform = gs.platform AND u.model = sqlc.arg(model)::text
      AND u.api_key_share_id <> s.id
  ) o ON true
  WHERE gs.id = sqlc.arg(session_id)::uuid
)
INSERT INTO usage (day, purpose, session_id, api_key_id, api_key_share_id, platform, model, model_class,
  input_tokens, cached_input_tokens, output_tokens, audio_input_tokens, cached_audio_input_tokens,
  audio_output_tokens, audio_seconds, images, cost_usd, priced, price_read)
SELECT day, 'play', session_id, api_key_id, api_key_share_id, platform, sqlc.arg(model)::text, sqlc.arg(model_class)::text,
  input_tokens, cached_input_tokens, output_tokens, audio_input_tokens, cached_audio_input_tokens,
  audio_output_tokens, audio_seconds, images, cost_usd, sqlc.arg(priced)::bool, sqlc.narg(price_read)::date
FROM spent
WHERE input_tokens > 0 OR cached_input_tokens > 0 OR output_tokens > 0 OR audio_input_tokens > 0
   OR cached_audio_input_tokens > 0 OR audio_output_tokens > 0 OR audio_seconds > 0 OR images > 0 OR cost_usd > 0
ON CONFLICT (session_id, api_key_share_id, platform, model) WHERE purpose = 'play'
DO UPDATE SET
  model_class = EXCLUDED.model_class,
  input_tokens = EXCLUDED.input_tokens, cached_input_tokens = EXCLUDED.cached_input_tokens,
  output_tokens = EXCLUDED.output_tokens, audio_input_tokens = EXCLUDED.audio_input_tokens,
  cached_audio_input_tokens = EXCLUDED.cached_audio_input_tokens, audio_output_tokens = EXCLUDED.audio_output_tokens,
  audio_seconds = EXCLUDED.audio_seconds, images = EXCLUDED.images,
  cost_usd = EXCLUDED.cost_usd, priced = EXCLUDED.priced, price_read = EXCLUDED.price_read;

-- name: V2AddEditUsage :exec
-- What a share paid outside sessions, added to its sum for today and the
-- model. The sum is priced while every part of it was, and its price is as
-- old as its oldest part's.
INSERT INTO usage (day, purpose, api_key_id, api_key_share_id, platform, model, model_class,
  input_tokens, cached_input_tokens, output_tokens, audio_input_tokens, cached_audio_input_tokens,
  audio_output_tokens, audio_seconds, images, cost_usd, priced, price_read)
SELECT (now() AT TIME ZONE 'UTC')::date, 'edit', s.api_key_id, s.id, sqlc.arg(platform)::text, sqlc.arg(model)::text, sqlc.arg(model_class)::text,
  sqlc.arg(input_tokens)::bigint, sqlc.arg(cached_input_tokens)::bigint, sqlc.arg(output_tokens)::bigint, sqlc.arg(audio_input_tokens)::bigint,
  sqlc.arg(cached_audio_input_tokens)::bigint, sqlc.arg(audio_output_tokens)::bigint, sqlc.arg(audio_seconds)::double precision, sqlc.arg(images)::bigint,
  sqlc.arg(cost_usd)::double precision, sqlc.arg(priced)::bool, sqlc.narg(price_read)::date
FROM api_key_share s WHERE s.id = sqlc.arg(share_id)::uuid
ON CONFLICT (day, api_key_share_id, platform, model) WHERE purpose = 'edit'
DO UPDATE SET
  model_class = EXCLUDED.model_class,
  input_tokens = usage.input_tokens + EXCLUDED.input_tokens,
  cached_input_tokens = usage.cached_input_tokens + EXCLUDED.cached_input_tokens,
  output_tokens = usage.output_tokens + EXCLUDED.output_tokens,
  audio_input_tokens = usage.audio_input_tokens + EXCLUDED.audio_input_tokens,
  cached_audio_input_tokens = usage.cached_audio_input_tokens + EXCLUDED.cached_audio_input_tokens,
  audio_output_tokens = usage.audio_output_tokens + EXCLUDED.audio_output_tokens,
  audio_seconds = usage.audio_seconds + EXCLUDED.audio_seconds,
  images = usage.images + EXCLUDED.images,
  cost_usd = usage.cost_usd + EXCLUDED.cost_usd,
  priced = usage.priced AND EXCLUDED.priced,
  price_read = LEAST(usage.price_read, EXCLUDED.price_read);

-- name: V2UsageSums :many
-- The usage query's sums (core/usage.go has set the gate): usage narrowed by
-- the wishes and summed per month and per value of each grouping asked for
-- (by_…); a grouping not asked for, and a value a row lacks, is ''. The
-- month is always apart, so each month's cost converts at its own exchange
-- rate. The paying organisation is the one the share belongs to, for a
-- sponsorship or a share link the share it draws from. Deleted keys and
-- shares count as they did.
--
-- The gate opens all usage (everywhere), what the caller's keys paid
-- (own_keys), what was played in their organisation (played_in_own) and what
-- the shares of their organisation paid (paid_by_own). A key shows (v.shown)
-- to whoever sees all usage, to its owner, to the organisation its share
-- belongs to, and as the site's key to an organisation it paid in. Usage of
-- a key that does not show is summed under the key and share 'other',
-- without its platform, model and paying organisation, and no wish finds it
-- by key, share or paying organisation.
SELECT
  to_char(u.day, 'YYYY-MM')::text AS month,
  COALESCE(CASE WHEN sqlc.arg(by_day)::bool THEN to_char(u.day, 'YYYY-MM-DD') END, '')::text AS day,
  COALESCE(CASE WHEN sqlc.arg(by_model)::bool AND v.shown THEN u.platform END, '')::text AS platform,
  COALESCE(CASE WHEN sqlc.arg(by_model)::bool AND v.shown THEN u.model END, '')::text AS model,
  COALESCE(CASE WHEN sqlc.arg(by_model_class)::bool THEN u.model_class END, '')::text AS model_class,
  COALESCE(CASE WHEN sqlc.arg(by_institution)::bool THEN p.institution_id::text END, '')::text AS institution_id,
  COALESCE(CASE WHEN sqlc.arg(by_paying_institution)::bool AND v.shown THEN COALESCE(src.institution_id, sh.institution_id)::text END, '')::text AS paying_institution_id,
  COALESCE(CASE WHEN sqlc.arg(by_workshop)::bool THEN p.workshop_id::text END, '')::text AS workshop_id,
  COALESCE(CASE WHEN sqlc.arg(by_game)::bool THEN p.game_id::text END, '')::text AS game_id,
  COALESCE(CASE WHEN sqlc.arg(by_game_share)::bool THEN p.game_share_id::text END, '')::text AS game_share_id,
  (CASE WHEN NOT sqlc.arg(by_api_key)::bool THEN '' WHEN v.shown THEN u.api_key_id::text ELSE 'other' END)::text AS api_key_id,
  (CASE WHEN NOT sqlc.arg(by_api_key_share)::bool THEN '' WHEN v.shown THEN u.api_key_share_id::text ELSE 'other' END)::text AS api_key_share_id,
  SUM(u.cost_usd)::double precision AS cost_usd,
  bool_and(u.priced)::bool AS priced,
  COALESCE(to_char(MIN(u.price_read), 'YYYY-MM-DD'), '')::text AS price_read,
  SUM(u.input_tokens)::bigint AS input_tokens,
  SUM(u.cached_input_tokens)::bigint AS cached_input_tokens,
  SUM(u.output_tokens)::bigint AS output_tokens,
  SUM(u.audio_input_tokens)::bigint AS audio_input_tokens,
  SUM(u.cached_audio_input_tokens)::bigint AS cached_audio_input_tokens,
  SUM(u.audio_output_tokens)::bigint AS audio_output_tokens,
  SUM(u.audio_seconds)::double precision AS audio_seconds,
  SUM(u.images)::bigint AS images
FROM usage u
JOIN api_key k               ON k.id = u.api_key_id
JOIN api_key_share sh        ON sh.id = u.api_key_share_id
LEFT JOIN api_key_share src  ON src.id = sh.source_share_id
LEFT JOIN play p             ON p.session_id = u.session_id
CROSS JOIN LATERAL (SELECT COALESCE(
     sqlc.arg(everywhere)::bool
  OR (sqlc.arg(own_keys)::bool AND k.user_id = sqlc.narg(caller)::uuid)
  OR (sqlc.arg(paid_by_own)::bool AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(own_organisation)::uuid)
  OR (sqlc.arg(played_in_own)::bool AND p.institution_id = sqlc.narg(own_organisation)::uuid AND (sh.site OR COALESCE(src.site, false))),
  false)::bool AS shown) v
WHERE
  -- gate
  (   sqlc.arg(everywhere)::bool
   OR (sqlc.arg(own_keys)::bool AND k.user_id = sqlc.narg(caller)::uuid)
   OR (sqlc.arg(played_in_own)::bool AND p.institution_id = sqlc.narg(own_organisation)::uuid)
   OR (sqlc.arg(paid_by_own)::bool AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(own_organisation)::uuid))
  -- wishes
  AND (sqlc.narg(from_day)::date IS NULL OR u.day >= sqlc.narg(from_day)::date)
  AND (sqlc.narg(to_day)::date IS NULL OR u.day <= sqlc.narg(to_day)::date)
  AND (sqlc.arg(purpose)::text = '' OR u.purpose = sqlc.arg(purpose)::text)
  AND (sqlc.narg(api_key)::uuid IS NULL OR (v.shown AND u.api_key_id = sqlc.narg(api_key)::uuid))
  AND (sqlc.narg(api_key_share)::uuid IS NULL OR (v.shown AND u.api_key_share_id = sqlc.narg(api_key_share)::uuid))
  AND (sqlc.narg(institution)::uuid IS NULL OR p.institution_id = sqlc.narg(institution)::uuid)
  AND (NOT sqlc.arg(no_institution)::bool OR p.institution_id IS NULL)
  AND (sqlc.narg(outside_institution)::uuid IS NULL OR p.institution_id IS DISTINCT FROM sqlc.narg(outside_institution)::uuid)
  AND (sqlc.narg(paying_institution)::uuid IS NULL OR (v.shown AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(paying_institution)::uuid))
  AND (NOT sqlc.arg(no_paying_institution)::bool OR (v.shown AND COALESCE(src.institution_id, sh.institution_id) IS NULL))
  AND (sqlc.narg(workshop)::uuid IS NULL OR p.workshop_id = sqlc.narg(workshop)::uuid)
  AND (NOT sqlc.arg(no_workshop)::bool OR p.workshop_id IS NULL)
  AND (sqlc.narg(game)::uuid IS NULL OR p.game_id = sqlc.narg(game)::uuid)
  AND (NOT sqlc.arg(no_game)::bool OR p.game_id IS NULL)
  AND (sqlc.narg(game_share)::uuid IS NULL OR p.game_share_id = sqlc.narg(game_share)::uuid)
  AND (NOT sqlc.arg(no_game_share)::bool OR p.game_share_id IS NULL)
GROUP BY 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12;

-- name: V2UsageSessions :many
-- The usage query's sessions and turns, grouped and gated as V2UsageSums
-- is: each session started counts once per row it falls into, with or
-- without usage. Under the gates of own keys and of what an organisation's
-- shares paid, and under a wish or a grouping by key, share, model or paying
-- organisation, a session counts where it has such usage; one without usage
-- has '' for those. A key that does not show is masked as in the sums.
WITH session AS (
  SELECT DISTINCT
    p.session_id, p.turns,
    to_char(p.started_at AT TIME ZONE 'UTC', 'YYYY-MM')::text AS month,
    COALESCE(CASE WHEN sqlc.arg(by_day)::bool THEN to_char(p.started_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') END, '')::text AS day,
    COALESCE(CASE WHEN sqlc.arg(by_model)::bool AND v.shown THEN u.platform END, '')::text AS platform,
    COALESCE(CASE WHEN sqlc.arg(by_model)::bool AND v.shown THEN u.model END, '')::text AS model,
    COALESCE(CASE WHEN sqlc.arg(by_model_class)::bool THEN u.model_class END, '')::text AS model_class,
    COALESCE(CASE WHEN sqlc.arg(by_institution)::bool THEN p.institution_id::text END, '')::text AS institution_id,
    COALESCE(CASE WHEN sqlc.arg(by_paying_institution)::bool AND v.shown THEN COALESCE(src.institution_id, sh.institution_id)::text END, '')::text AS paying_institution_id,
    COALESCE(CASE WHEN sqlc.arg(by_workshop)::bool THEN p.workshop_id::text END, '')::text AS workshop_id,
    COALESCE(CASE WHEN sqlc.arg(by_game)::bool THEN p.game_id::text END, '')::text AS game_id,
    COALESCE(CASE WHEN sqlc.arg(by_game_share)::bool THEN p.game_share_id::text END, '')::text AS game_share_id,
    (CASE WHEN NOT sqlc.arg(by_api_key)::bool OR u.id IS NULL THEN '' WHEN v.shown THEN u.api_key_id::text ELSE 'other' END)::text AS api_key_id,
    (CASE WHEN NOT sqlc.arg(by_api_key_share)::bool OR u.id IS NULL THEN '' WHEN v.shown THEN u.api_key_share_id::text ELSE 'other' END)::text AS api_key_share_id
  FROM play p
  LEFT JOIN usage u            ON u.session_id = p.session_id AND u.purpose = 'play'
  LEFT JOIN api_key k          ON k.id = u.api_key_id
  LEFT JOIN api_key_share sh   ON sh.id = u.api_key_share_id
  LEFT JOIN api_key_share src  ON src.id = sh.source_share_id
  CROSS JOIN LATERAL (SELECT COALESCE(
       sqlc.arg(everywhere)::bool
    OR (sqlc.arg(own_keys)::bool AND k.user_id = sqlc.narg(caller)::uuid)
    OR (sqlc.arg(paid_by_own)::bool AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(own_organisation)::uuid)
    OR (sqlc.arg(played_in_own)::bool AND p.institution_id = sqlc.narg(own_organisation)::uuid AND (sh.site OR COALESCE(src.site, false))),
    false)::bool AS shown) v
  WHERE
    -- gate
    (   sqlc.arg(everywhere)::bool
     OR (sqlc.arg(own_keys)::bool AND k.user_id = sqlc.narg(caller)::uuid)
     OR (sqlc.arg(played_in_own)::bool AND p.institution_id = sqlc.narg(own_organisation)::uuid)
     OR (sqlc.arg(paid_by_own)::bool AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(own_organisation)::uuid))
    -- wishes
    AND (sqlc.narg(from_day)::date IS NULL OR (p.started_at AT TIME ZONE 'UTC')::date >= sqlc.narg(from_day)::date)
    AND (sqlc.narg(to_day)::date IS NULL OR (p.started_at AT TIME ZONE 'UTC')::date <= sqlc.narg(to_day)::date)
    AND (sqlc.narg(api_key)::uuid IS NULL OR (v.shown AND u.api_key_id = sqlc.narg(api_key)::uuid))
    AND (sqlc.narg(api_key_share)::uuid IS NULL OR (v.shown AND u.api_key_share_id = sqlc.narg(api_key_share)::uuid))
    AND (sqlc.narg(institution)::uuid IS NULL OR p.institution_id = sqlc.narg(institution)::uuid)
    AND (NOT sqlc.arg(no_institution)::bool OR p.institution_id IS NULL)
    AND (sqlc.narg(outside_institution)::uuid IS NULL OR p.institution_id IS DISTINCT FROM sqlc.narg(outside_institution)::uuid)
    AND (sqlc.narg(paying_institution)::uuid IS NULL OR (v.shown AND COALESCE(src.institution_id, sh.institution_id) = sqlc.narg(paying_institution)::uuid))
    AND (NOT sqlc.arg(no_paying_institution)::bool OR (u.id IS NOT NULL AND v.shown AND COALESCE(src.institution_id, sh.institution_id) IS NULL))
    AND (sqlc.narg(workshop)::uuid IS NULL OR p.workshop_id = sqlc.narg(workshop)::uuid)
    AND (NOT sqlc.arg(no_workshop)::bool OR p.workshop_id IS NULL)
    AND (sqlc.narg(game)::uuid IS NULL OR p.game_id = sqlc.narg(game)::uuid)
    AND (sqlc.narg(game_share)::uuid IS NULL OR p.game_share_id = sqlc.narg(game_share)::uuid)
    AND (NOT sqlc.arg(no_game_share)::bool OR p.game_share_id IS NULL)
)
SELECT month, day, platform, model, model_class, institution_id, paying_institution_id, workshop_id, game_id,
  game_share_id, api_key_id, api_key_share_id,
  COUNT(*)::bigint AS sessions, COALESCE(SUM(turns), 0)::bigint AS turns
FROM session
GROUP BY 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12;

-- name: V2UsageKeys :many
-- The keys the usage query's rows name, as the caller may know them: the
-- name to whoever sees all usage (name_everywhere), to the key's owner
-- (name_own) and to the organisation a share of it belongs to
-- (name_organisation), whether it is deleted, and whether it is the site's
-- key. Shares taken back count as they did, as usage does.
SELECT k.id,
  COALESCE(CASE WHEN sqlc.arg(name_everywhere)::bool
      OR (sqlc.arg(name_own)::bool AND k.user_id = sqlc.narg(caller)::uuid)
      OR (sqlc.arg(name_organisation)::bool AND EXISTS (
            SELECT 1 FROM api_key_share s
            WHERE s.api_key_id = k.id AND s.institution_id = sqlc.narg(own_organisation)::uuid))
    THEN k.name END, '')::text AS name,
  (k.deleted_at IS NOT NULL)::bool AS deleted,
  EXISTS (SELECT 1 FROM api_key_share s WHERE s.api_key_id = k.id AND s.site)::bool AS site
FROM api_key k
WHERE k.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: V2UsageLive :many
-- Which of the organisations, workshops and games the usage query's rows
-- name still exist: the rest are deleted. play keeps their ids as they were.
SELECT i.id FROM institution i
WHERE i.id = ANY(sqlc.arg(organisations)::uuid[]) AND i.deleted_at IS NULL
UNION ALL
SELECT w.id FROM workshop w
WHERE w.id = ANY(sqlc.arg(workshops)::uuid[]) AND w.deleted_at IS NULL
UNION ALL
SELECT g.id FROM game g
WHERE g.id = ANY(sqlc.arg(games)::uuid[]) AND g.deleted_at IS NULL;
