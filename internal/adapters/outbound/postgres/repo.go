package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aquilia/attempt-service/internal/domain"
	"github.com/aquilia/attempt-service/internal/ports"
)

// Repository implements ports.AttemptRepository using pgx/v5.
type Repository struct {
	Pool *pgxpool.Pool
}

func (r *Repository) InTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(ctx, tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) CreateAttempt(ctx context.Context, tx pgx.Tx, a *domain.Attempt) error {
	const q = `INSERT INTO attempts (
 id, session_id, user_id, activity_id, activity_type, attempt_number, max_attempts,
 status, idempotency_key, metadata, expires_at
) VALUES ($1,$2,$3,$4,$5::activity_type,$6,$7,$8::attempt_status,$9,$10,$11)
RETURNING created_at, updated_at`
	var key *string
	if a.IdempotencyKey != "" {
		k := a.IdempotencyKey
		key = &k
	}
	var exp any
	if a.ExpiresAt != nil {
		exp = *a.ExpiresAt
	}
	return tx.QueryRow(ctx, q,
		a.ID, a.SessionID, a.UserID, a.ActivityID, string(a.ActivityType),
		a.AttemptNumber, a.MaxAttempts, string(a.Status),
		key,
		a.Metadata,
		exp,
	).Scan(&a.CreatedAt, &a.UpdatedAt)
}

func (r *Repository) InsertOutbox(ctx context.Context, tx pgx.Tx, ev domain.OutboxEvent) error {
	h, _ := json.Marshal(ev.Headers)
	const q = `INSERT INTO outbox (aggregate_id, event_type, payload, headers) VALUES ($1,$2,$3,$4)`
	_, err := tx.Exec(ctx, q, ev.AggregateID, ev.EventType, ev.Payload, h)
	return err
}

func scanAttempt(row interface{ Scan(dest ...any) error }) (*domain.Attempt, error) {
	var a domain.Attempt
	var atype, status string
	var idempotency sql.NullString
	var meta []byte
	err := row.Scan(
		&a.ID, &a.SessionID, &a.UserID, &a.ActivityID, &atype,
		&a.AttemptNumber, &a.MaxAttempts, &status, &idempotency, &meta,
		&a.StartedAt, &a.ExpiresAt, &a.CompletedAt, &a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.ActivityType = domain.ActivityType(atype)
	a.Status = domain.AttemptStatus(status)
	if idempotency.Valid {
		a.IdempotencyKey = idempotency.String
	}
	a.Metadata = json.RawMessage(meta)
	return &a, nil
}

func (r *Repository) GetAttempt(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (*domain.Attempt, error) {
	const q = `SELECT id, session_id, user_id, activity_id, activity_type::text, attempt_number, max_attempts,
 status::text, idempotency_key, metadata, started_at, expires_at, completed_at, created_at, updated_at
 FROM attempts WHERE id = $1`
	return scanAttempt(pool.QueryRow(ctx, q, id))
}

func (r *Repository) FindByIdempotencyKey(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, activityID, key string) (*domain.Attempt, error) {
	if key == "" {
		return nil, domain.ErrNotFound
	}
	const q = `SELECT id, session_id, user_id, activity_id, activity_type::text, attempt_number, max_attempts,
 status::text, idempotency_key, metadata, started_at, expires_at, completed_at, created_at, updated_at
 FROM attempts WHERE session_id = $1 AND activity_id = $2 AND idempotency_key = $3 LIMIT 1`
	return scanAttempt(pool.QueryRow(ctx, q, sessionID, activityID, key))
}

func (r *Repository) CountAttempts(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, activityID string) (int64, error) {
	const q = `SELECT count(*) FROM attempts WHERE session_id = $1 AND activity_id = $2`
	var n int64
	err := pool.QueryRow(ctx, q, sessionID, activityID).Scan(&n)
	return n, err
}

func (r *Repository) UpdateAttempt(ctx context.Context, tx pgx.Tx, a *domain.Attempt) error {
	const q = `UPDATE attempts SET status = $2::attempt_status, updated_at = now(),
 completed_at = CASE WHEN $2::text IN ('submitted','abandoned','expired') AND completed_at IS NULL THEN now() ELSE completed_at END
 WHERE id = $1`
	tag, err := tx.Exec(ctx, q, a.ID, string(a.Status))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) ListActiveForSession(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, userID string) ([]domain.Attempt, error) {
	const q = `SELECT id, session_id, user_id, activity_id, activity_type::text, attempt_number, max_attempts,
 status::text, idempotency_key, metadata, started_at, expires_at, completed_at, created_at, updated_at
 FROM attempts WHERE session_id = $1 AND user_id = $2 AND status::text IN ('created','in_progress')
 ORDER BY created_at DESC`
	rows, err := pool.Query(ctx, q, sessionID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Attempt
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

func (r *Repository) UpsertSubmission(ctx context.Context, tx pgx.Tx, attemptID uuid.UUID, answersJSON []byte, raw *float64, validationJSON []byte) error {
	const q = `INSERT INTO attempt_submissions (attempt_id, answers, raw_score, validation_errors)
 VALUES ($1,$2,$3,$4)
 ON CONFLICT (attempt_id) DO UPDATE SET answers = EXCLUDED.answers, raw_score = EXCLUDED.raw_score, validation_errors = EXCLUDED.validation_errors`
	var val any
	if len(validationJSON) > 0 {
		val = validationJSON
	}
	_, err := tx.Exec(ctx, q, attemptID, answersJSON, raw, val)
	return err
}

func (r *Repository) GetSubmission(ctx context.Context, pool *pgxpool.Pool, attemptID uuid.UUID) ([]byte, *float64, error) {
	const q = `SELECT answers, raw_score FROM attempt_submissions WHERE attempt_id = $1`
	var ans []byte
	var raw sql.NullFloat64
	err := pool.QueryRow(ctx, q, attemptID).Scan(&ans, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if raw.Valid {
		v := raw.Float64
		return ans, &v, nil
	}
	return ans, nil, nil
}

var _ ports.AttemptRepository = (*Repository)(nil)
