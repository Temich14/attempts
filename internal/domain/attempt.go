package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidTransition   = errors.New("invalid attempt state transition")
	ErrMaxAttemptsExceeded = errors.New("max attempts exceeded")
	ErrNotFound            = errors.New("attempt not found")
	ErrConflict            = errors.New("version or state conflict")
	ErrValidation          = errors.New("validation failed")
)

// Attempt is the aggregate root for a single activity execution try.
type Attempt struct {
	ID             uuid.UUID
	SessionID      uuid.UUID
	UserID         string
	ActivityID     string
	ActivityType   ActivityType
	AttemptNumber  int
	MaxAttempts    int
	Status         AttemptStatus
	IdempotencyKey string
	Metadata       json.RawMessage
	StartedAt      time.Time
	ExpiresAt      *time.Time
	CompletedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (a *Attempt) CanSaveDraft() bool {
	return a.Status == StatusCreated || a.Status == StatusInProgress
}

func (a *Attempt) StartOrResume() error {
	switch a.Status {
	case StatusCreated:
		a.Status = StatusInProgress
		return nil
	case StatusInProgress:
		return nil
	default:
		return ErrInvalidTransition
	}
}

func (a *Attempt) Submit(now time.Time) error {
	if !a.CanSaveDraft() {
		return ErrInvalidTransition
	}
	a.Status = StatusSubmitted
	t := now
	a.CompletedAt = &t
	return nil
}

func (a *Attempt) Abandon(now time.Time) error {
	if a.Status.Terminal() {
		return ErrInvalidTransition
	}
	a.Status = StatusAbandoned
	t := now
	a.CompletedAt = &t
	return nil
}

func (a *Attempt) Expire(now time.Time) error {
	if a.Status.Terminal() {
		return nil
	}
	a.Status = StatusExpired
	t := now
	a.CompletedAt = &t
	return nil
}

func (a *Attempt) EnsureActive(now time.Time) error {
	if a.Status.Terminal() {
		return ErrInvalidTransition
	}
	if a.ExpiresAt != nil && !a.ExpiresAt.IsZero() && now.After(*a.ExpiresAt) {
		_ = a.Expire(now)
		return ErrInvalidTransition
	}
	return nil
}
