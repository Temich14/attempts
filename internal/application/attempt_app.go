package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aquilia/attempt-service/internal/domain"
	"github.com/aquilia/attempt-service/internal/ports"
)

// AttemptApplication implements CQRS-style command side for attempts.
type AttemptApplication struct {
	Pool *pgxpool.Pool
	Repo ports.AttemptRepository
	Redis ports.DraftStore
	Now  func() time.Time
}

func (app *AttemptApplication) now() time.Time {
	if app.Now != nil {
		return app.Now()
	}
	return time.Now().UTC()
}

type CreateParams struct {
	SessionID      uuid.UUID
	UserID         string
	ActivityID     string
	ActivityType   domain.ActivityType
	MaxAttempts    int
	IdempotencyKey string
	Metadata       json.RawMessage
	ExpiresAt      *time.Time
}

func (app *AttemptApplication) CreateAttempt(ctx context.Context, p CreateParams) (*domain.Attempt, bool, error) {
	if p.MaxAttempts <= 0 {
		return nil, false, domain.ErrValidation
	}
	if p.UserID == "" || p.ActivityID == "" {
		return nil, false, domain.ErrValidation
	}
	if !p.ActivityType.Valid() {
		return nil, false, domain.ErrValidation
	}
	if p.IdempotencyKey != "" {
		existing, err := app.Repo.FindByIdempotencyKey(ctx, app.Pool, p.SessionID, p.ActivityID, p.IdempotencyKey)
		if err == nil {
			return existing, true, nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return nil, false, err
		}
	}

	count, err := app.Repo.CountAttempts(ctx, app.Pool, p.SessionID, p.ActivityID)
	if err != nil {
		return nil, false, err
	}
	if count >= int64(p.MaxAttempts) {
		return nil, false, domain.ErrMaxAttemptsExceeded
	}

	md := p.Metadata
	if md == nil {
		md = json.RawMessage(`{}`)
	}

	n := app.now()
	a := &domain.Attempt{
		ID:             uuid.New(),
		SessionID:      p.SessionID,
		UserID:         p.UserID,
		ActivityID:     p.ActivityID,
		ActivityType:   p.ActivityType,
		AttemptNumber:  int(count) + 1,
		MaxAttempts:    p.MaxAttempts,
		Status:         domain.StatusCreated,
		IdempotencyKey: p.IdempotencyKey,
		Metadata:       md,
		StartedAt:      n,
		ExpiresAt:      p.ExpiresAt,
		CreatedAt:      n,
		UpdatedAt:      n,
	}

	payload, _ := json.Marshal(domain.AttemptCreatedPayload{
		EventVersion:  domain.EventVersionV1,
		AttemptID:     a.ID,
		SessionID:     a.SessionID,
		UserID:        a.UserID,
		ActivityID:    a.ActivityID,
		ActivityType:  string(a.ActivityType),
		AttemptNumber: a.AttemptNumber,
		OccurredAt:    n,
	})
	ev := domain.OutboxEvent{
		EventType:   "attempt.created",
		AggregateID: a.ID,
		Payload:     payload,
		Headers:     map[string]string{"content-type": "application/json"},
	}

	err = app.Repo.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := app.Repo.CreateAttempt(ctx, tx, a); err != nil {
			return err
		}
		return app.Repo.InsertOutbox(ctx, tx, ev)
	})
	if err != nil {
		return nil, false, err
	}

	ttl := time.Until(n.Add(24 * time.Hour))
	if a.ExpiresAt != nil {
		ttl = time.Until(*a.ExpiresAt)
	}
	if ttl > 0 {
		_ = app.Redis.SetActiveAttempt(ctx, p.SessionID, p.ActivityID, a.ID.String(), ttl)
	}

	return a, false, nil
}

type SaveDraftParams struct {
	AttemptID   uuid.UUID
	PartialJSON []byte
	Revision    int32
	AutosaveSeq int64
}

func (app *AttemptApplication) SaveDraft(ctx context.Context, p SaveDraftParams) (ports.DraftSnapshot, error) {
	a, err := app.Repo.GetAttempt(ctx, app.Pool, p.AttemptID)
	if err != nil {
		return ports.DraftSnapshot{}, err
	}
	now := app.now()
	if err := a.EnsureActive(now); err != nil {
		return ports.DraftSnapshot{}, err
	}
	if err := a.StartOrResume(); err != nil {
		return ports.DraftSnapshot{}, err
	}

	ttl := 24 * time.Hour
	if a.ExpiresAt != nil {
		ttl = time.Until(*a.ExpiresAt)
		if ttl <= 0 {
			return ports.DraftSnapshot{}, domain.ErrInvalidTransition
		}
	}

	snap, err := app.Redis.SaveDraft(ctx, p.AttemptID, p.Revision, p.AutosaveSeq, p.PartialJSON, ttl)
	if err != nil {
		return ports.DraftSnapshot{}, err
	}

	err = app.Repo.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := app.Repo.UpdateAttempt(ctx, tx, a); err != nil {
			return err
		}
		payload, _ := json.Marshal(domain.AttemptDraftSavedPayload{
			EventVersion: domain.EventVersionV1,
			AttemptID:    a.ID,
			Revision:     snap.Revision,
			AutosaveSeq:  p.AutosaveSeq,
			OccurredAt:   snap.SavedAt,
		})
		return app.Repo.InsertOutbox(ctx, tx, domain.OutboxEvent{
			EventType:   "attempt.draft_saved",
			AggregateID: a.ID,
			Payload:     payload,
			Headers:     map[string]string{"content-type": "application/json"},
		})
	})
	if err != nil {
		return ports.DraftSnapshot{}, err
	}
	return snap, nil
}

type SubmitParams struct {
	AttemptID       uuid.UUID
	AnswersJSON     []byte
	ComputeRawScore bool
}

func (app *AttemptApplication) SubmitAttempt(ctx context.Context, p SubmitParams) (*domain.Attempt, *float64, []byte, error) {
	a, err := app.Repo.GetAttempt(ctx, app.Pool, p.AttemptID)
	if err != nil {
		return nil, nil, nil, err
	}
	now := app.now()
	if err := a.EnsureActive(now); err != nil {
		return nil, nil, nil, err
	}

	var raw *float64
	var validation []byte
	if p.ComputeRawScore {
		score, vjson := computeRawScore(a.Metadata, p.AnswersJSON)
		raw = score
		validation = vjson
	}

	if err := a.Submit(now); err != nil {
		return nil, nil, nil, err
	}

	completedPayload, _ := json.Marshal(domain.AttemptCompletedPayload{
		EventVersion: domain.EventVersionV1,
		AttemptID:    a.ID,
		SessionID:    a.SessionID,
		ActivityID:   a.ActivityID,
		RawScore:     raw,
		OccurredAt:   now,
	})
	ev := domain.OutboxEvent{
		EventType:   "attempt.completed",
		AggregateID: a.ID,
		Payload:     completedPayload,
		Headers:     map[string]string{"content-type": "application/json"},
	}

	var vjson []byte
	if len(validation) > 0 {
		vjson = validation
	}
	err = app.Repo.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := app.Repo.UpsertSubmission(ctx, tx, a.ID, p.AnswersJSON, raw, vjson); err != nil {
			return err
		}
		if err := app.Repo.UpdateAttempt(ctx, tx, a); err != nil {
			return err
		}
		if err := app.Repo.InsertOutbox(ctx, tx, ev); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}

	_ = app.Redis.DeleteDraft(ctx, a.ID)
	return a, raw, validation, nil
}

type AbandonParams struct {
	AttemptID uuid.UUID
	Reason    string
	Kind      string
}

func (app *AttemptApplication) AbandonAttempt(ctx context.Context, p AbandonParams) (*domain.Attempt, error) {
	a, err := app.Repo.GetAttempt(ctx, app.Pool, p.AttemptID)
	if err != nil {
		return nil, err
	}
	now := app.now()
	if err := a.Abandon(now); err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(domain.AttemptAbandonedPayload{
		EventVersion: domain.EventVersionV1,
		AttemptID:    a.ID,
		SessionID:    a.SessionID,
		Reason:       p.Reason,
		Kind:         p.Kind,
		OccurredAt:   now,
	})
	ev := domain.OutboxEvent{
		EventType:   "attempt.abandoned",
		AggregateID: a.ID,
		Payload:     payload,
		Headers:     map[string]string{"content-type": "application/json"},
	}
	err = app.Repo.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := app.Repo.UpdateAttempt(ctx, tx, a); err != nil {
			return err
		}
		return app.Repo.InsertOutbox(ctx, tx, ev)
	})
	if err != nil {
		return nil, err
	}
	_ = app.Redis.DeleteDraft(ctx, a.ID)
	return a, nil
}

func (app *AttemptApplication) GetAttempt(ctx context.Context, id uuid.UUID, withDraft bool) (*domain.Attempt, *ports.DraftSnapshot, error) {
	a, err := app.Repo.GetAttempt(ctx, app.Pool, id)
	if err != nil {
		return nil, nil, err
	}
	var draft *ports.DraftSnapshot
	if withDraft {
		d, err := app.Redis.LoadDraft(ctx, id)
		if err != nil {
			return a, nil, err
		}
		if d != nil {
			draft = d
		}
	}
	return a, draft, nil
}

func (app *AttemptApplication) ListActive(ctx context.Context, sessionID uuid.UUID, userID string) ([]domain.Attempt, error) {
	return app.Repo.ListActiveForSession(ctx, app.Pool, sessionID, userID)
}

// computeRawScore is optional, metadata-driven scoring; never replaces grading services.
func computeRawScore(metadata json.RawMessage, answers json.RawMessage) (*float64, []byte) {
	var meta struct {
		ScoringHints struct {
			Weights map[string]float64 `json:"weights"`
		} `json:"scoring_hints"`
	}
	_ = json.Unmarshal(metadata, &meta)
	var ans map[string]any
	_ = json.Unmarshal(answers, &ans)
	if len(meta.ScoringHints.Weights) == 0 || len(ans) == 0 {
		return nil, nil
	}
	var sum float64
	for k, w := range meta.ScoringHints.Weights {
		if v, ok := ans[k]; ok {
			if f, ok := toFloat(v); ok {
				sum += f * w
			}
		}
	}
	return &sum, nil
}

func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case bool:
		if t {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}
