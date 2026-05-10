package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DraftSnapshot is cached autosave state for recovery and realtime use.
type DraftSnapshot struct {
	Revision    int32
	AnswersJSON []byte
	AutosaveSeq int64
	SavedAt     time.Time
}

// DraftStore is backed by Redis: autosave cache + draft recovery.
type DraftStore interface {
	SaveDraft(ctx context.Context, attemptID uuid.UUID, rev int32, seq int64, answersJSON []byte, ttl time.Duration) (DraftSnapshot, error)
	LoadDraft(ctx context.Context, attemptID uuid.UUID) (*DraftSnapshot, error)
	DeleteDraft(ctx context.Context, attemptID uuid.UUID) error

	SetActiveAttempt(ctx context.Context, sessionID uuid.UUID, activityID, attemptID string, ttl time.Duration) error
	ResolveActiveAttempt(ctx context.Context, sessionID uuid.UUID, activityID string) (string, error)
}
