-- name: CreateReflection :one
INSERT INTO desafio.reflections (commit_id, body)
VALUES ($1, $2)
RETURNING *;

-- name: GetReflectionByCommitID :one
SELECT *
FROM desafio.reflections
WHERE commit_id = $1;

-- name: UpdateReflection :one
UPDATE desafio.reflections
SET body       = $2,
    updated_at = now()
WHERE commit_id = $1
RETURNING *;
