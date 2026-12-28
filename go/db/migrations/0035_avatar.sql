-- The heads live characters speak through belong to the site (#758): an admin
-- uploads them, and every game can pick one. They took the place of heads
-- uploaded to one game (#755), which go.
DROP TABLE game_avatar;

CREATE TABLE avatar (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL,   -- for whoever picks a head; players do not see it
    head        bytea NOT NULL,  -- an offset.ply the server wrote itself from checked numbers
    picture     bytea NOT NULL,  -- how it looks: a PNG the server wrote itself
    created_by  uuid NULL REFERENCES app_user(id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    modified_at timestamptz NOT NULL DEFAULT now()
);

-- Which head a game's character speaks through, by the engine's name for the
-- character. A character without a row here has none.
CREATE TABLE game_avatar (
    game_id     uuid NOT NULL REFERENCES game(id),
    character   text NOT NULL,
    avatar_id   uuid NOT NULL REFERENCES avatar(id),
    PRIMARY KEY (game_id, character)
);

CREATE INDEX game_avatar_avatar_id ON game_avatar (avatar_id);
