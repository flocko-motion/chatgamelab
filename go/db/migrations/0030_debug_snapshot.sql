-- Debug snapshots (#714): a session as text, for the site's admin to look into
-- a problem. One is a feedback_response without a form, beside the session's
-- response, and always holds transcript and log. Its id is random, as its
-- player hands it on; without a form it is no organisation's.
ALTER TABLE feedback_response
    DROP CONSTRAINT feedback_response_pkey,
    DROP CONSTRAINT feedback_response_id_key,
    DROP CONSTRAINT feedback_response_trigger_check;

ALTER TABLE feedback_response
    ALTER COLUMN session_id SET NOT NULL,
    ALTER COLUMN form_id DROP NOT NULL,
    ALTER COLUMN id SET DEFAULT gen_random_uuid(),
    ADD PRIMARY KEY (id),
    ADD CONSTRAINT feedback_response_trigger_check
        CHECK (trigger IN ('button', 'timer', 'leaving', 'snapshot')),
    ADD CONSTRAINT feedback_response_snapshot_chk
        CHECK ((form_id IS NULL) = (trigger = 'snapshot')),
    ADD CONSTRAINT feedback_response_snapshot_texts_chk
        CHECK (trigger <> 'snapshot' OR transcript IS NOT NULL);

-- A session has one response and one snapshot.
CREATE UNIQUE INDEX feedback_response_session_uniq ON feedback_response (session_id) WHERE form_id IS NOT NULL;
CREATE UNIQUE INDEX feedback_response_snapshot_uniq ON feedback_response (session_id) WHERE form_id IS NULL;
