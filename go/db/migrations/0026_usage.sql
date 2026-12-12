-- Usage per session, kept for good (#502).
--
--  * play: one row per session started. It stays when the session is deleted
--    and holds no account, no name, no text.
--  * usage: what a key paid, per day, purpose, session, share and model.
--    Every row names its key and the share that paid, so keys and shares are
--    no longer deleted for good: api_key and api_key_share get deleted_at.
--  * Every payment goes through a share: the site's free use points at a
--    share of its key (api_key_share.site), as every other payer does.

-- Keys and shares stay as rows once deleted. A deleted key has no secret; the
-- key of a deleted account has no owner and no name either.
ALTER TABLE api_key ADD COLUMN deleted_at timestamptz NULL;
ALTER TABLE api_key ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE api_key_share ADD COLUMN deleted_at timestamptz NULL;

-- A deleted share keeps the organisation and the game it was for, also when
-- those are gone for good: plain ids from here on. The core ends an
-- organisation's and a game's shares before it deletes them.
DO $$
DECLARE c record;
BEGIN
  FOR c IN
    SELECT con.conname
    FROM pg_constraint con
    JOIN pg_attribute att ON att.attrelid = con.conrelid AND att.attnum = ANY (con.conkey)
    WHERE con.conrelid = 'api_key_share'::regclass AND con.contype = 'f'
      AND att.attname IN ('institution_id', 'game_id', 'workshop_id')
  LOOP
    EXECUTE format('ALTER TABLE api_key_share DROP CONSTRAINT %I', c.conname);
  END LOOP;
END $$;

-- The site's free use is a share of its own kind: of the key, for the site.
ALTER TABLE api_key_share ADD COLUMN site boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX api_key_share_site_uniq ON api_key_share (site) WHERE site AND deleted_at IS NULL;

-- A share is for someone while it lives; a deleted one may have lost its
-- account.
ALTER TABLE api_key_share DROP CONSTRAINT IF EXISTS api_key_share_target_chk;
ALTER TABLE api_key_share ADD CONSTRAINT api_key_share_target_chk CHECK (
    deleted_at IS NOT NULL OR site
    OR user_id IS NOT NULL OR workshop_id IS NOT NULL OR institution_id IS NOT NULL OR game_id IS NOT NULL
);

-- The site's free use points at a share, as a workshop's and an
-- organisation's do.
ALTER TABLE system_settings ADD COLUMN free_use_api_key_share_id uuid NULL REFERENCES api_key_share(id);

WITH site_share AS (
  INSERT INTO api_key_share (id, created_by, modified_by, api_key_id, site)
  SELECT gen_random_uuid(), k.user_id, k.user_id, k.id, true
  FROM system_settings s JOIN api_key k ON k.id = s.free_use_api_key_id
  RETURNING id
)
UPDATE system_settings SET free_use_api_key_share_id = (SELECT id FROM site_share);

ALTER TABLE system_settings DROP COLUMN free_use_api_key_id;

-- Play
-- One row per session started, written with the session and kept after it:
-- when it started, its game, where it was played and through which link,
-- and how much was played. Plain ids, as what they name may go.
CREATE TABLE play (
    session_id      uuid PRIMARY KEY,
    started_at      timestamptz NOT NULL DEFAULT now(),
    game_id         uuid NOT NULL,
    workshop_id     uuid NULL,
    -- Where it was played: the workshop's organisation, else the player's own.
    institution_id  uuid NULL,
    -- The share or embed link it was played through.
    game_share_id   uuid NULL,
    -- The player's inputs, and when the last one came.
    turns           integer NOT NULL DEFAULT 0,
    last_turn_at    timestamptz NULL
);
CREATE INDEX play_started_idx ON play (started_at);

-- Usage
-- What a key paid for AI models. purpose play: one row per session, share
-- and model, holding the session's running total under the day it started.
-- purpose edit: everything outside sessions (a cover, a voice sample, a
-- review, a theme pick, a model test), summed per day, share and model.
CREATE TABLE usage (
    id                          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    day                         date NOT NULL,
    purpose                     text NOT NULL CHECK (purpose IN ('play', 'edit')),
    session_id                  uuid NULL,  -- play: the session (play.session_id)
    api_key_id                  uuid NOT NULL REFERENCES api_key(id),
    api_key_share_id            uuid NOT NULL REFERENCES api_key_share(id),
    platform                    text NOT NULL,
    model                       text NOT NULL,
    -- The model's class when it was used.
    model_class                 text NOT NULL,
    -- The amounts, in the engine's units.
    input_tokens                bigint NOT NULL DEFAULT 0,
    cached_input_tokens         bigint NOT NULL DEFAULT 0,
    output_tokens               bigint NOT NULL DEFAULT 0,
    audio_input_tokens          bigint NOT NULL DEFAULT 0,
    cached_audio_input_tokens   bigint NOT NULL DEFAULT 0,
    audio_output_tokens         bigint NOT NULL DEFAULT 0,
    audio_seconds               double precision NOT NULL DEFAULT 0,
    images                      bigint NOT NULL DEFAULT 0,
    -- The estimated cost in US dollars; a lower bound when the model had no
    -- price. price_read is the date the price was read from the model table.
    cost_usd                    double precision NOT NULL DEFAULT 0,
    priced                      boolean NOT NULL,
    price_read                  date NULL,
    CONSTRAINT usage_session_chk CHECK ((purpose = 'play') = (session_id IS NOT NULL))
);
CREATE UNIQUE INDEX usage_play_uniq ON usage (session_id, api_key_share_id, platform, model) WHERE purpose = 'play';
CREATE UNIQUE INDEX usage_edit_uniq ON usage (day, api_key_share_id, platform, model) WHERE purpose = 'edit';
CREATE INDEX usage_day_idx ON usage (day);
CREATE INDEX usage_key_idx ON usage (api_key_id, day);
