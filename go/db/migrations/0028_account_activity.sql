-- Activity (#541): the days an account was active, one row per account and
-- day on which it made at least one signed-in request. Nothing else: no
-- route, no time, no count. Marked by the core as it resolves the caller
-- (core/activity.go); gone with the account. The day is the UTC day, as
-- usage.day is, so activity and cost match month by month.
CREATE TABLE account_activity (
    user_id uuid NOT NULL REFERENCES app_user(id) ON DELETE CASCADE,
    day     date NOT NULL,
    PRIMARY KEY (user_id, day)
);
CREATE INDEX account_activity_day_idx ON account_activity (day);

-- The day activity began to be counted: the day this migration ran. It stays
-- when the accounts of the first days are deleted.
ALTER TABLE system_settings
    ADD COLUMN activity_since date NOT NULL DEFAULT (now() AT TIME ZONE 'UTC')::date;
