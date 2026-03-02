-- name: CreateAmendment :one
INSERT INTO desafio.amendments (commit_id, reason, new_deadline, new_success_condition)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListAmendmentsByCommitID :many
SELECT *
FROM desafio.amendments
WHERE commit_id = $1
ORDER BY created_at ASC;
