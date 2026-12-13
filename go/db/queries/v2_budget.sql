-- v2: the secure core's queries for key budgets (#506). core/budget*.go has
-- checked that the caller may, or reads them for its own decisions (a
-- payer's state before a turn, the owner's notifications): what a key spent
-- here is never handed to a caller as such.

-- name: V2KeySpentUSD :one
-- What a key paid from from_day to to_day, both included: every share,
-- playing and editing, a session on the day it started. Deleted shares
-- count as they did.
SELECT COALESCE(SUM(u.cost_usd), 0)::double precision AS cost_usd
FROM usage u
WHERE u.api_key_id = @api_key_id::uuid
  AND u.day >= @from_day::date AND u.day <= @to_day::date;

-- name: V2KeyBudget :one
-- A living key's budget and its owner, as the budget's mail needs them.
SELECT k.id, k.name, k.budget_economy_eur, k.budget_stop_eur, k.budget_set_at,
  k.user_id AS owner_id, COALESCE(u.email, '')::text AS owner_email, u.language AS owner_language,
  COALESCE(u.name, '')::text AS owner_name
FROM api_key k
JOIN app_user u ON u.id = k.user_id
WHERE k.id = @id::uuid AND k.deleted_at IS NULL;

-- name: V2SetKeyBudget :exec
-- The key's two amounts; a change of either is a fresh start for its
-- owner's notifications (budget_set_at).
UPDATE api_key SET
  budget_set_at = CASE
    WHEN budget_economy_eur IS DISTINCT FROM sqlc.narg(economy_eur)::int
      OR budget_stop_eur IS DISTINCT FROM sqlc.narg(stop_eur)::int THEN now()
    ELSE budget_set_at END,
  budget_economy_eur = sqlc.narg(economy_eur)::int,
  budget_stop_eur    = sqlc.narg(stop_eur)::int,
  modified_by = @modified_by::uuid, modified_at = now()
WHERE id = @id::uuid AND deleted_at IS NULL;

-- name: V2MarkBudgetMailed :many
-- Records that state was mailed for the key in month, if it was not yet:
-- once a month for economical, once for spent, and economical never after
-- spent. Answers the key when this call recorded it, so only one mail goes.
UPDATE api_key SET budget_mailed_month = @month::text, budget_mailed_state = @state::text
WHERE id = @id::uuid
  AND (budget_mailed_month IS DISTINCT FROM @month::text
       OR (budget_mailed_state = 'economical' AND @state::text = 'spent'))
RETURNING id;

-- name: V2OwnBudgetKeys :many
-- The owner's living keys that have a budget, for their notifications.
SELECT k.id, k.name, k.budget_economy_eur, k.budget_stop_eur, k.budget_set_at
FROM api_key k
WHERE k.user_id = @owner::uuid AND k.deleted_at IS NULL
  AND (k.budget_economy_eur IS NOT NULL OR k.budget_stop_eur IS NOT NULL)
ORDER BY k.created_at, k.id;
