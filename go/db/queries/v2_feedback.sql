-- v2: the secure core's queries for feedback (#703): forms, and the
-- responses players give with them. core/feedback*.go has checked that the
-- caller may, or opens the gates here.

-- name: V2FeedbackForms :many
-- The forms the caller may see, for a list or for one form (id set): their
-- organisation's, or every one. A form without an organisation is the site's.
SELECT f.id, f.institution_id, o.name AS organisation_name, f.name, f.questions,
  f.timer_minutes, f.leave_trigger, f.created_at, f.modified_at,
  (SELECT count(*) FROM feedback_response r WHERE r.form_id = f.id)::int AS response_count,
  COALESCE(
     (@edit_organisation::bool AND f.institution_id = sqlc.narg(own_organisation)::uuid)
  OR (@edit_site::bool         AND f.institution_id IS NULL), false)::bool   AS may_edit,
  COALESCE(
     (@delete_organisation::bool AND f.institution_id = sqlc.narg(own_organisation)::uuid)
  OR (@delete_site::bool         AND f.institution_id IS NULL), false)::bool AS may_delete
FROM feedback_form f
LEFT JOIN institution o ON o.id = f.institution_id
WHERE (sqlc.narg(id)::uuid IS NULL OR f.id = sqlc.narg(id)::uuid)
  -- gate
  AND (  (@card_organisation::bool AND f.institution_id = sqlc.narg(own_organisation)::uuid)
      OR  @card_everywhere::bool )
ORDER BY LOWER(f.name), f.id;

-- name: V2CreateFeedbackForm :one
INSERT INTO feedback_form (institution_id, name, questions, timer_minutes, leave_trigger)
VALUES (sqlc.narg(institution_id)::uuid, @name, @questions, @timer_minutes, @leave_trigger)
RETURNING id;

-- name: V2UpdateFeedbackForm :exec
UPDATE feedback_form
SET name = @name, questions = @questions, timer_minutes = @timer_minutes,
    leave_trigger = @leave_trigger, modified_at = now()
WHERE id = @id;

-- name: V2DeleteFeedbackForm :exec
-- Its responses go with it; a workshop or the site that named it names none.
DELETE FROM feedback_form WHERE id = @id;

-- name: V2FeedbackSession :one
-- What giving feedback in a session reads: whose session it is, whether an
-- organisation it concerns is suspended (the one it is played under, as in
-- V2SessionFacts, or the form's), and the form that applies: the one it was
-- answered with already, else its workshop's, else the site's. Through a
-- share or embed link, its workshop is the link's, or the shared game's.
SELECT s.user_id, (u.private_share_id IS NOT NULL)::bool AS link_guest,
  g.id AS game_id, g.name AS game_name, w.id AS workshop_id, w.name AS workshop_name,
  EXISTS (SELECT 1 FROM institution o
    WHERE o.id IN (COALESCE(sw.institution_id, gs.institution_id), f.institution_id)
      AND (o.suspended_at IS NOT NULL OR institution_consent_lacking(o.id)))::bool AS organisation_suspended,
  f.id AS form_id, f.name AS form_name, f.questions, f.timer_minutes, f.leave_trigger,
  st.feedback_privacy_note, st.feedback_consent_text
FROM game_session s
JOIN app_user u          ON u.id = s.user_id
JOIN game g              ON g.id = s.game_id
CROSS JOIN system_settings st
LEFT JOIN game_share gs  ON gs.id = s.game_share_id
LEFT JOIN workshop w     ON w.deleted_at IS NULL AND w.id = CASE
  WHEN s.game_share_id IS NOT NULL THEN COALESCE(gs.workshop_id, g.workshop_id)
  ELSE s.workshop_id END
LEFT JOIN workshop sw    ON sw.id = s.workshop_id
LEFT JOIN feedback_response r ON r.session_id = s.id
LEFT JOIN feedback_form f ON f.id = COALESCE(r.form_id, w.feedback_form_id, st.feedback_form_id)
WHERE s.id = @id;

-- name: V2SessionFeedback :one
-- The response given in a session, for its player.
SELECT answers, form_id, (transcript IS NOT NULL)::bool AS session_shared, created_at, modified_at
FROM feedback_response WHERE session_id = @session_id;

-- name: V2SaveFeedback :exec
-- One response per session: saving again replaces what it says, a session no
-- longer shared included. The form, game and workshop it was given with stay.
INSERT INTO feedback_response (session_id, id, form_id, game_id, game_name, workshop_id, workshop_name,
  trigger, answers, transcript, log)
VALUES (@session_id, @id, @form_id, @game_id, @game_name, sqlc.narg(workshop_id)::uuid, sqlc.narg(workshop_name)::text,
  @trigger, @answers, sqlc.narg(transcript)::text, sqlc.narg(log)::text)
ON CONFLICT (session_id) DO UPDATE SET
  trigger = EXCLUDED.trigger, answers = EXCLUDED.answers,
  transcript = EXCLUDED.transcript, log = EXCLUDED.log, modified_at = now();

-- name: V2FeedbackResponses :many
-- The responses the caller may see, newest first: those to their
-- organisation's forms, or every one. Wishes narrow it: forms, workshops
-- (a response matches every one named). Without answers and shared texts:
-- those come with one response (V2FeedbackResponseTexts).
SELECT r.id, r.form_id, f.name AS form_name, f.institution_id, o.name AS organisation_name,
  r.game_id, r.game_name, r.workshop_id, r.workshop_name, r.trigger,
  (r.transcript IS NOT NULL)::bool AS session_shared, r.created_at, r.modified_at,
  COALESCE(
     (@delete_organisation::bool AND f.institution_id = sqlc.narg(own_organisation)::uuid)
  OR  @delete_everywhere::bool, false)::bool AS may_delete
FROM feedback_response r
JOIN feedback_form f    ON f.id = r.form_id
LEFT JOIN institution o ON o.id = f.institution_id
WHERE (sqlc.narg(id)::uuid IS NULL OR r.id = sqlc.narg(id)::uuid)
  -- wishes
  AND r.form_id = ALL(@forms::uuid[])
  AND (cardinality(@workshops::uuid[]) = 0 OR (r.workshop_id IS NOT NULL AND r.workshop_id = ALL(@workshops::uuid[])))
  -- gate
  AND (  (@card_organisation::bool AND f.institution_id = sqlc.narg(own_organisation)::uuid)
      OR  @card_everywhere::bool )
ORDER BY r.created_at DESC, r.id;

-- name: V2FeedbackResponseTexts :one
-- What one response says, for a caller V2FeedbackResponses showed it to.
SELECT answers, transcript, log FROM feedback_response WHERE id = @id;

-- name: V2DeleteFeedbackResponses :execrows
DELETE FROM feedback_response WHERE id = ANY(@ids::uuid[]);
