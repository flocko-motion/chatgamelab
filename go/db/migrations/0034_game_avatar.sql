-- The heads a game's live characters speak through (#745), one per character,
-- by the engine's name for it. Made offline and uploaded; the rig they move on
-- comes with the app. A character without a row here has no head of its own.
CREATE TABLE IF NOT EXISTS game_avatar (
    game_id     uuid NOT NULL REFERENCES game(id),
    character   text NOT NULL,
    head        bytea NOT NULL,  -- an offset.ply the server wrote itself from checked numbers
    created_by  uuid NULL REFERENCES app_user(id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (game_id, character)
);
