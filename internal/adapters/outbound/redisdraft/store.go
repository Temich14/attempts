package redisdraft

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"github.com/aquilia/attempt-service/internal/ports"
)

// Store implements ports.DraftStore for autosave and recovery.
type Store struct {
	RDB *goredis.Client
}

type draftPayload struct {
	Revision    int32     `json:"revision"`
	AnswersJSON []byte    `json:"answers_json"`
	AutosaveSeq int64     `json:"autosave_seq"`
	SavedAt     time.Time `json:"saved_at"`
}

func draftKey(id uuid.UUID) string {
	return fmt.Sprintf("attempt:draft:%s", id.String())
}

func activeKey(sessionID uuid.UUID, activityID string) string {
	return fmt.Sprintf("session:%s:active:%s", sessionID.String(), activityID)
}

func (s *Store) SaveDraft(ctx context.Context, attemptID uuid.UUID, rev int32, seq int64, answersJSON []byte, ttl time.Duration) (ports.DraftSnapshot, error) {
	key := draftKey(attemptID)
	var cur draftPayload
	raw, err := s.RDB.Get(ctx, key).Bytes()
	if err != nil && !errors.Is(err, goredis.Nil) {
		return ports.DraftSnapshot{}, err
	}
	if err == nil {
		_ = json.Unmarshal(raw, &cur)
	}
	nextRev := rev
	if nextRev <= 0 {
		nextRev = cur.Revision + 1
	}
	now := time.Now().UTC()
	p := draftPayload{
		Revision:    nextRev,
		AnswersJSON: answersJSON,
		AutosaveSeq: seq,
		SavedAt:     now,
	}
	b, err := json.Marshal(p)
	if err != nil {
		return ports.DraftSnapshot{}, err
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	if err := s.RDB.Set(ctx, key, b, ttl).Err(); err != nil {
		return ports.DraftSnapshot{}, err
	}
	return ports.DraftSnapshot{
		Revision:    p.Revision,
		AnswersJSON: p.AnswersJSON,
		AutosaveSeq: p.AutosaveSeq,
		SavedAt:     p.SavedAt,
	}, nil
}

func (s *Store) LoadDraft(ctx context.Context, attemptID uuid.UUID) (*ports.DraftSnapshot, error) {
	raw, err := s.RDB.Get(ctx, draftKey(attemptID)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p draftPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	return &ports.DraftSnapshot{
		Revision:    p.Revision,
		AnswersJSON: p.AnswersJSON,
		AutosaveSeq: p.AutosaveSeq,
		SavedAt:     p.SavedAt,
	}, nil
}

func (s *Store) DeleteDraft(ctx context.Context, attemptID uuid.UUID) error {
	return s.RDB.Del(ctx, draftKey(attemptID)).Err()
}

func (s *Store) SetActiveAttempt(ctx context.Context, sessionID uuid.UUID, activityID, attemptID string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return s.RDB.Set(ctx, activeKey(sessionID, activityID), attemptID, ttl).Err()
}

func (s *Store) ResolveActiveAttempt(ctx context.Context, sessionID uuid.UUID, activityID string) (string, error) {
	v, err := s.RDB.Get(ctx, activeKey(sessionID, activityID)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", errors.New("not found")
	}
	return v, err
}

var _ ports.DraftStore = (*Store)(nil)
