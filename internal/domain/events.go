package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// OutboxEvent is persisted atomically with aggregate changes (transactional outbox).
type OutboxEvent struct {
	EventType   string
	AggregateID uuid.UUID
	Payload     json.RawMessage
	Headers     map[string]string
}

// Event payloads are versioned JSON for consumers (Kafka).

type AttemptCreatedPayload struct {
	EventVersion  string    `json:"event_version"`
	AttemptID     uuid.UUID `json:"attempt_id"`
	SessionID     uuid.UUID `json:"session_id"`
	UserID        string    `json:"user_id"`
	ActivityID    string    `json:"activity_id"`
	ActivityType  string    `json:"activity_type"`
	AttemptNumber int       `json:"attempt_number"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type AttemptDraftSavedPayload struct {
	EventVersion string    `json:"event_version"`
	AttemptID    uuid.UUID `json:"attempt_id"`
	Revision     int32     `json:"revision"`
	AutosaveSeq  int64     `json:"autosave_seq,omitempty"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type AttemptCompletedPayload struct {
	EventVersion string    `json:"event_version"`
	AttemptID    uuid.UUID `json:"attempt_id"`
	SessionID    uuid.UUID `json:"session_id"`
	ActivityID   string    `json:"activity_id"`
	RawScore     *float64  `json:"raw_score,omitempty"`
	OccurredAt   time.Time `json:"occurred_at"`
}

type AttemptAbandonedPayload struct {
	EventVersion string    `json:"event_version"`
	AttemptID    uuid.UUID `json:"attempt_id"`
	SessionID    uuid.UUID `json:"session_id"`
	Reason       string    `json:"reason,omitempty"`
	Kind         string    `json:"kind"`
	OccurredAt   time.Time `json:"occurred_at"`
}

const EventVersionV1 = "v1"
