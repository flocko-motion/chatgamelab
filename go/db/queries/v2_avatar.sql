-- The site's heads and which of them games use (#758). core/avatar.go and
-- core/game_avatar.go have checked the caller's rights before each of these.

-- name: V2Avatars :many
-- The site's heads by name, or the one asked for, without their files, and
-- how many games use each.
SELECT a.id, a.name, a.modified_at,
  (SELECT count(DISTINCT ga.game_id) FROM game_avatar ga JOIN game g ON g.id = ga.game_id
    WHERE ga.avatar_id = a.id AND g.deleted_at IS NULL)::int AS games
FROM avatar a
WHERE sqlc.narg(id)::uuid IS NULL OR a.id = sqlc.narg(id)::uuid
ORDER BY lower(a.name), a.created_at;

-- name: V2AvatarHead :one
SELECT head FROM avatar WHERE id = @id::uuid;

-- name: V2AvatarPicture :one
SELECT picture FROM avatar WHERE id = @id::uuid;

-- name: V2CreateAvatar :one
INSERT INTO avatar (name, head, picture, created_by)
VALUES (@name::text, @head::bytea, @picture::bytea, @created_by::uuid)
RETURNING id;

-- name: V2UpdateAvatar :execrows
-- Changes what is given and leaves the rest.
UPDATE avatar SET
  name        = COALESCE(sqlc.narg(name)::text, name),
  head        = COALESCE(sqlc.narg(head)::bytea, head),
  picture     = COALESCE(sqlc.narg(picture)::bytea, picture),
  modified_at = now()
WHERE id = @id::uuid;

-- name: V2UnpickAvatar :exec
-- Takes a head from every game that uses it, before it is deleted.
DELETE FROM game_avatar WHERE avatar_id = @avatar_id::uuid;

-- name: V2DeleteAvatar :execrows
DELETE FROM avatar WHERE id = @id::uuid;

-- name: V2GameAvatars :many
-- Which head each character of a game uses.
SELECT character, avatar_id FROM game_avatar WHERE game_id = @game_id::uuid ORDER BY character;

-- name: V2GameAvatarHead :one
-- The head one character of a game uses.
SELECT a.head FROM game_avatar ga JOIN avatar a ON a.id = ga.avatar_id
WHERE ga.game_id = @game_id::uuid AND ga.character = @character::text;

-- name: V2PickGameAvatar :exec
INSERT INTO game_avatar (game_id, character, avatar_id)
VALUES (@game_id::uuid, @character::text, @avatar_id::uuid)
ON CONFLICT (game_id, character) DO UPDATE SET avatar_id = EXCLUDED.avatar_id;

-- name: V2UnpickGameAvatar :exec
DELETE FROM game_avatar WHERE game_id = @game_id::uuid AND character = @character::text;

-- name: V2CopyGameAvatars :exec
-- A copied game's characters use the heads of the original's.
INSERT INTO game_avatar (game_id, character, avatar_id)
SELECT @copy::uuid, ga.character, ga.avatar_id FROM game_avatar ga WHERE ga.game_id = @original::uuid;

-- name: V2DeleteGameAvatars :exec
-- What a game picked goes with it, when it goes for good; the heads stay.
DELETE FROM game_avatar WHERE game_id = @game_id;

-- name: V2ClearAvatarCreator :exec
-- Heads someone uploaded stay when the account goes.
UPDATE avatar SET created_by = NULL WHERE created_by = @user_id;
