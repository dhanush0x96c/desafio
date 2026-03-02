-- name: CreateCommit :one
INSERT INTO desafio.commits (user_id, title, description, deadline, success_condition)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetCommitByID :one
SELECT *
FROM desafio.commits
WHERE id = $1;

-- name: UpdateDraftCommit :one
UPDATE desafio.commits
SET title             = $2,
    description       = $3,
    deadline          = $4,
    success_condition = $5,
    updated_at        = now()
WHERE id = $1
RETURNING *;

-- name: DeleteCommit :exec
DELETE
FROM desafio.commits
WHERE id = $1;

-- name: ActivateCommit :one
UPDATE desafio.commits
SET status                     = 'active',
    original_deadline          = deadline,
    original_success_condition = success_condition,
    activated_at               = now(),
    updated_at                 = now()
WHERE id = $1
RETURNING *;

-- name: ResolveCommit :one
UPDATE desafio.commits
SET status      = @status,
    resolved_at = now(),
    updated_at  = now()
WHERE id = $1
RETURNING *;

-- name: UpdateCommitTerms :exec
UPDATE desafio.commits
SET deadline          = $2,
    success_condition = $3,
    updated_at        = now()
WHERE id = $1;

-- name: ListPublicCommits :many
SELECT *
FROM desafio.commits
WHERE status != 'draft'
  AND (sqlc.narg('status')::desafio.commit_status IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPublicCommits :one
SELECT COUNT(*)
FROM desafio.commits
WHERE status != 'draft'
  AND (sqlc.narg('status')::desafio.commit_status IS NULL OR status = sqlc.narg('status'));

-- name: ListCommitsByUserID :many
SELECT *
FROM desafio.commits
WHERE user_id = $1
  AND status != 'draft'
  AND (sqlc.narg('status')::desafio.commit_status IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountCommitsByUserID :one
SELECT COUNT(*)
FROM desafio.commits
WHERE user_id = $1
  AND status != 'draft'
  AND (sqlc.narg('status')::desafio.commit_status IS NULL OR status = sqlc.narg('status'));

-- name: CountAmendmentsByCommitID :one
SELECT COUNT(*)
FROM desafio.amendments
WHERE commit_id = $1;

-- name: MarkAwaitingResolution :execresult
UPDATE desafio.commits
SET status     = 'awaiting_resolution',
    updated_at = now()
WHERE status = 'active'
  AND deadline IS NOT NULL
  AND deadline < now();

-- name: GhostStaleCommits :execresult
UPDATE desafio.commits
SET status      = 'ghosted',
    resolved_at = now(),
    updated_at  = now()
WHERE status = 'awaiting_resolution'
  AND deadline IS NOT NULL
  AND deadline + INTERVAL '48 hours' < now();
