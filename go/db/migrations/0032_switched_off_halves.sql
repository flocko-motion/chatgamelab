-- The halves of the genres the site offers no new session of (#738), by the
-- engine's IDs, such as npc-live. It names those off, so a half added later
-- is on.
ALTER TABLE system_settings
    ADD COLUMN switched_off_halves text[] NOT NULL DEFAULT '{}';
