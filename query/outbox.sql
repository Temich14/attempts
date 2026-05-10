-- name: InsertOutbox :one
INSERT INTO outbox (aggregate_id, event_type, payload, headers)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: SelectPendingOutbox :many
SELECT * FROM outbox
WHERE published_at IS NULL
ORDER BY id ASC
LIMIT $1;

-- name: MarkOutboxPublished :exec
UPDATE outbox SET published_at = now() WHERE id = $1;
