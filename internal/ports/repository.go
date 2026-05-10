package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aquilia/attempt-service/internal/domain"
)

// Tx wraps a transactional unit including outbox writes.
type Tx pgx.Tx

// AttemptRepository persists attempt aggregates and outbox rows in one transaction when required.
type AttemptRepository interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error

	CreateAttempt(ctx context.Context, tx pgx.Tx, a *domain.Attempt) error
	InsertOutbox(ctx context.Context, tx pgx.Tx, ev domain.OutboxEvent) error

	GetAttempt(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (*domain.Attempt, error)
	FindByIdempotencyKey(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, activityID, key string) (*domain.Attempt, error)
	CountAttempts(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, activityID string) (int64, error)
	UpdateAttempt(ctx context.Context, tx pgx.Tx, a *domain.Attempt) error
	ListActiveForSession(ctx context.Context, pool *pgxpool.Pool, sessionID uuid.UUID, userID string) ([]domain.Attempt, error)

	UpsertSubmission(ctx context.Context, tx pgx.Tx, attemptID uuid.UUID, answersJSON []byte, raw *float64, validationJSON []byte) error
	GetSubmission(ctx context.Context, pool *pgxpool.Pool, attemptID uuid.UUID) (answersJSON []byte, raw *float64, err error)
}
