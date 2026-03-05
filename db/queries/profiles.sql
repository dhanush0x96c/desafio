-- name: GetProfileByID :one
SELECT *
FROM desafio.profiles
WHERE id = $1;

-- name: GetProfileByUsername :one
SELECT *
FROM desafio.profiles
WHERE username = $1;

-- name: CreateProfile :one
INSERT INTO desafio.profiles (id, username, display_name, bio)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateProfile :one
UPDATE desafio.profiles
SET display_name = $2,
    bio          = $3
WHERE id = $1
RETURNING *;

-- name: ProvisionProfile :exec
INSERT INTO desafio.profiles (id, username, display_name)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO NOTHING;

-- name: GetProfileStats :one
SELECT COUNT(*) FILTER (WHERE status != 'draft')    AS total,
       COUNT(*) FILTER (WHERE status = 'active')    AS active,
       COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
       COUNT(*) FILTER (WHERE status = 'missed')    AS missed,
       COUNT(*) FILTER (WHERE status = 'ghosted')   AS ghosted
FROM desafio.commits
WHERE user_id = $1;