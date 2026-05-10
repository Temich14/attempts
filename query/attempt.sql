-- name: GetAttemptByID :one
SELECT * FROM attempts
WHERE id = $1 LIMIT 1;

-- name: FindAttemptByIdempotencyKey :one
SELECT * FROM attempts
WHERE session_id = $1 AND activity_id = $2 AND idempotency_key = $3
LIMIT 1;

-- name: CountAttemptsForActivity :one
SELECT count(*)::bigint
FROM attempts
WHERE session_id = $1 AND activity_id = $2;

-- name: InsertAttempt :one
INSERT INTO attempts (
  session_id,
  user_id,
  activity_id,
  activity_type,
  attempt_number,
  max_attempts,
  status,
  idempotency_key,
  metadata,
  expires_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: UpdateAttemptStatus :one
UPDATE attempts
SET
  status = $2,
  updated_at = now(),
  completed_at = CASE WHEN $2::attempt_status IN ('submitted', 'abandoned', 'expired') THEN coalesce(completed_at, now()) ELSE completed_at END
WHERE id = $1
RETURNING *;

-- name: TouchAttempt :one
UPDATE attempts
SET updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SetAttemptExpired :one
UPDATE attempts
SET status = 'expired', updated_at = now(), completed_at = coalesce(completed_at, now())
WHERE id = $1 AND status NOT IN ('submitted', 'abandoned', 'expired')
RETURNING *;

-- name: ListActiveAttemptsForSession :many
SELECT * FROM attempts
WHERE session_id = $1
  AND user_id = $2
  AND status IN ('created', 'in_progress')
ORDER BY created_at DESC;
