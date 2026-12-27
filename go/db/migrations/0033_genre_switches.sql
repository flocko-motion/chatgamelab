-- The genres' switches the admin set (#745): on or off by the engine's IDs,
-- such as npc-live for a half or npc-live.avatar for an extra of one. A switch
-- not named has the default its genre gives it. It takes the place of the
-- halves switched off (#738).
ALTER TABLE system_settings
    ADD COLUMN genre_switches jsonb NOT NULL DEFAULT '{}';

UPDATE system_settings
SET genre_switches = (
    SELECT COALESCE(jsonb_object_agg(half, false), '{}')
    FROM unnest(switched_off_halves) AS half
);

ALTER TABLE system_settings
    DROP COLUMN switched_off_halves;
