-- Feedback (#703): forms, the responses players give with them, and where a
-- form applies.

-- A form is an organisation's, or the site's own (institution_id NULL).
-- Deleting an organisation deletes its forms.
CREATE TABLE feedback_form (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    institution_id uuid NULL REFERENCES institution(id) ON DELETE CASCADE,
    name           text NOT NULL,
    -- [{id, text, kind: text|single|multiple, options, remember}]
    questions      jsonb NOT NULL DEFAULT '[]',
    -- The form opens by itself after this many minutes of play.
    timer_minutes  integer NOT NULL DEFAULT 3 CHECK (timer_minutes > 0),
    -- The form opens when the player leaves the game.
    leave_trigger  boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now(),
    modified_at    timestamptz NOT NULL DEFAULT now(),
    -- What a workshop's reference names, so it holds only a form of the
    -- workshop's own organisation.
    CONSTRAINT feedback_form_institution_uniq UNIQUE (id, institution_id)
);
CREATE INDEX feedback_form_institution_idx ON feedback_form (institution_id);

ALTER TABLE workshop
    ADD COLUMN feedback_form_id uuid NULL,
    ADD CONSTRAINT workshop_feedback_form_fk FOREIGN KEY (feedback_form_id, institution_id)
        REFERENCES feedback_form (id, institution_id) ON DELETE SET NULL (feedback_form_id);

-- The active site form, for sessions whose workshop names none; and the two
-- texts beside every form, empty for the web app's translated default.
ALTER TABLE system_settings
    ADD COLUMN feedback_form_id      uuid NULL REFERENCES feedback_form(id) ON DELETE SET NULL,
    ADD COLUMN feedback_privacy_note text NOT NULL DEFAULT '',
    ADD COLUMN feedback_consent_text text NOT NULL DEFAULT '';

-- One response per session. It outlives the session, the game, the workshop
-- and the account: what it names are plain ids and names as they were. It
-- holds no account. session_id opens a share-link guest's session to whoever
-- holds it, so it stays in here: outside, a response is known by its id, the
-- hash of the session's (core/feedback.go).
CREATE TABLE feedback_response (
    session_id    uuid PRIMARY KEY,
    id            uuid NOT NULL UNIQUE,
    form_id       uuid NOT NULL REFERENCES feedback_form(id) ON DELETE CASCADE,
    game_id       uuid NOT NULL,
    game_name     text NOT NULL,
    workshop_id   uuid NULL,
    workshop_name text NULL,
    trigger       text NOT NULL CHECK (trigger IN ('button', 'timer', 'leaving')),
    -- [{questionId, question, kind, values}], each question worded as it was
    answers       jsonb NOT NULL DEFAULT '[]',
    -- The shared session as text; NULL when the player did not share it.
    transcript    text NULL,
    log           text NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    modified_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT feedback_response_shared_chk CHECK ((transcript IS NULL) = (log IS NULL))
);
CREATE INDEX feedback_response_form_idx ON feedback_response (form_id, created_at);
