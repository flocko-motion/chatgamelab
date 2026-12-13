-- Monthly budgets per key, and the workshop's limits (#506).
--
--  * A key's owner gives it two optional amounts in whole euros per month:
--    from the first it is economical (economy tier, text only), from the
--    second it is spent (it pays nothing more that month); the second lies
--    above the first. The state is not stored: the core reads it from what
--    the key spent this month.
--  * budget_set_at is when the amounts last changed: a changed budget is a
--    fresh start for its owner's notifications.
--  * budget_mailed_month and budget_mailed_state remember which state was
--    mailed in which month, so each mail goes once a month.
--  * A workshop's staff decide which tiers it allows (NULL: every tier) and
--    whether it allows images and audio, on whichever key pays.

ALTER TABLE api_key
    ADD COLUMN budget_economy_eur   integer NULL CHECK (budget_economy_eur > 0),
    ADD COLUMN budget_stop_eur      integer NULL CHECK (budget_stop_eur > 0),
    ADD COLUMN budget_set_at        timestamptz NULL,
    ADD COLUMN budget_mailed_month  text NULL,
    ADD COLUMN budget_mailed_state  text NULL CHECK (budget_mailed_state IN ('economical', 'spent')),
    ADD CONSTRAINT api_key_budget_stop_above_economy
        CHECK (budget_stop_eur IS NULL OR budget_economy_eur IS NULL OR budget_stop_eur > budget_economy_eur);

ALTER TABLE workshop
    ADD COLUMN allowed_tiers  text[] NULL,
    ADD COLUMN allows_images  boolean NOT NULL DEFAULT true,
    ADD COLUMN allows_audio   boolean NOT NULL DEFAULT true;
