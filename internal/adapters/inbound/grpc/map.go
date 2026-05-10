package grpcinbound

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/aquilia/attempt-service/internal/application"
	"github.com/aquilia/attempt-service/internal/domain"
)

type createAttemptWire struct {
	SessionID        string          `json:"sessionId"`
	UserID           string          `json:"userId"`
	ActivityID       string          `json:"activityId"`
	ActivityType     json.RawMessage `json:"activityType"`
	MaxAttempts      int32           `json:"maxAttempts"`
	IdempotencyKey   string          `json:"idempotencyKey"`
	MetadataJSON     string          `json:"metadataJson"`
	ExpiresAtRFC3339 string          `json:"expiresAtRfc3339"`
}

func wireToCreateParams(msg proto.Message) (application.CreateParams, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return application.CreateParams{}, err
	}
	var w createAttemptWire
	if err := json.Unmarshal(b, &w); err != nil {
		return application.CreateParams{}, err
	}
	sid, err := uuid.Parse(w.SessionID)
	if err != nil {
		return application.CreateParams{}, err
	}
	at, err := parseActivityTypeEnum(w.ActivityType)
	if err != nil {
		return application.CreateParams{}, err
	}
	var exp *time.Time
	if w.ExpiresAtRFC3339 != "" {
		t, err := time.Parse(time.RFC3339, w.ExpiresAtRFC3339)
		if err != nil {
			return application.CreateParams{}, err
		}
		exp = &t
	}
	md := json.RawMessage(`{}`)
	if w.MetadataJSON != "" {
		md = json.RawMessage(w.MetadataJSON)
	}
	return application.CreateParams{
		SessionID:      sid,
		UserID:         w.UserID,
		ActivityID:     w.ActivityID,
		ActivityType:   at,
		MaxAttempts:    int(w.MaxAttempts),
		IdempotencyKey: w.IdempotencyKey,
		Metadata:       md,
		ExpiresAt:      exp,
	}, nil
}

func parseActivityTypeEnum(raw json.RawMessage) (domain.ActivityType, error) {
	if len(raw) == 0 {
		return domain.ActivityUnspecified, domain.ErrValidation
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil && s != "" {
		return protoEnumStringToActivity(s)
	}
	var n int32
	if err := json.Unmarshal(raw, &n); err == nil {
		switch n {
		case 1:
			return domain.ActivityQuiz, nil
		case 2:
			return domain.ActivitySimulator, nil
		default:
			return domain.ActivityUnspecified, domain.ErrValidation
		}
	}
	return domain.ActivityUnspecified, domain.ErrValidation
}

func protoEnumStringToActivity(s string) (domain.ActivityType, error) {
	switch s {
	case "ACTIVITY_TYPE_QUIZ":
		return domain.ActivityQuiz, nil
	case "ACTIVITY_TYPE_SIMULATOR":
		return domain.ActivitySimulator, nil
	default:
		return domain.ActivityUnspecified, domain.ErrValidation
	}
}

type saveDraftWire struct {
	AttemptID           string `json:"attemptId"`
	AnswersPartialJSON  string `json:"answersPartialJson"`
	Revision            int32  `json:"revision"`
	AutosaveSeq         int64  `json:"autosaveSeq"`
}

func wireToSaveDraft(msg proto.Message) (application.SaveDraftParams, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return application.SaveDraftParams{}, err
	}
	var w saveDraftWire
	if err := json.Unmarshal(b, &w); err != nil {
		return application.SaveDraftParams{}, err
	}
	id, err := uuid.Parse(w.AttemptID)
	if err != nil {
		return application.SaveDraftParams{}, err
	}
	return application.SaveDraftParams{
		AttemptID:   id,
		PartialJSON: []byte(w.AnswersPartialJSON),
		Revision:    w.Revision,
		AutosaveSeq: w.AutosaveSeq,
	}, nil
}

type submitWire struct {
	AttemptID       string `json:"attemptId"`
	AnswersJSON     string `json:"answersJson"`
	ComputeRawScore bool   `json:"computeRawScore"`
}

func wireToSubmit(msg proto.Message) (application.SubmitParams, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return application.SubmitParams{}, err
	}
	var w submitWire
	if err := json.Unmarshal(b, &w); err != nil {
		return application.SubmitParams{}, err
	}
	id, err := uuid.Parse(w.AttemptID)
	if err != nil {
		return application.SubmitParams{}, err
	}
	return application.SubmitParams{
		AttemptID:       id,
		AnswersJSON:     []byte(w.AnswersJSON),
		ComputeRawScore: w.ComputeRawScore,
	}, nil
}

type abandonWire struct {
	AttemptID string `json:"attemptId"`
	Reason    string `json:"reason"`
	Kind      string `json:"kind"`
}

func wireToAbandon(msg proto.Message) (application.AbandonParams, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return application.AbandonParams{}, err
	}
	var w abandonWire
	if err := json.Unmarshal(b, &w); err != nil {
		return application.AbandonParams{}, err
	}
	id, err := uuid.Parse(w.AttemptID)
	if err != nil {
		return application.AbandonParams{}, err
	}
	return application.AbandonParams{
		AttemptID: id,
		Reason:    w.Reason,
		Kind:      mapAbandonKind(w.Kind),
	}, nil
}

func mapAbandonKind(k string) string {
	if k == "ABANDON_KIND_UNSPECIFIED" {
		return "manual"
	}
	switch k {
	case "ABANDON_KIND_MANUAL":
		return "manual"
	case "ABANDON_KIND_TIMEOUT":
		return "timeout"
	case "ABANDON_KIND_CLIENT_DISCONNECT":
		return "client_disconnect"
	default:
		return "manual"
	}
}

type getWire struct {
	AttemptID    string `json:"attemptId"`
	IncludeDraft bool   `json:"includeDraft"`
}

func wireToGetIDs(msg proto.Message) (uuid.UUID, bool, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return uuid.Nil, false, err
	}
	var w getWire
	if err := json.Unmarshal(b, &w); err != nil {
		return uuid.Nil, false, err
	}
	id, err := uuid.Parse(w.AttemptID)
	if err != nil {
		return uuid.Nil, false, err
	}
	return id, w.IncludeDraft, nil
}

type listWire struct {
	SessionID string `json:"sessionId"`
	UserID    string `json:"userId"`
}

func wireToList(msg proto.Message) (uuid.UUID, string, error) {
	b, err := protojson.Marshal(msg)
	if err != nil {
		return uuid.Nil, "", err
	}
	var w listWire
	if err := json.Unmarshal(b, &w); err != nil {
		return uuid.Nil, "", err
	}
	sid, err := uuid.Parse(w.SessionID)
	if err != nil {
		return uuid.Nil, "", err
	}
	return sid, w.UserID, nil
}

func attemptToDynamic(out *dynamicpb.Message, a *domain.Attempt) error {
	meta := string(a.Metadata)
	if meta == "" {
		meta = "{}"
	}
	j := map[string]any{
		"id":               a.ID.String(),
		"sessionId":        a.SessionID.String(),
		"userId":           a.UserID,
		"activityId":       a.ActivityID,
		"activityType":     activityToProto(a.ActivityType),
		"attemptNumber":    a.AttemptNumber,
		"maxAttempts":      a.MaxAttempts,
		"status":           statusToProto(a.Status),
		"idempotencyKey":   a.IdempotencyKey,
		"metadataJson":     meta,
		"startedAtRfc3339": a.StartedAt.Format(time.RFC3339Nano),
		"createdAtRfc3339": a.CreatedAt.Format(time.RFC3339Nano),
		"updatedAtRfc3339": a.UpdatedAt.Format(time.RFC3339Nano),
	}
	if a.ExpiresAt != nil {
		j["expiresAtRfc3339"] = a.ExpiresAt.Format(time.RFC3339Nano)
	}
	if a.CompletedAt != nil {
		j["completedAtRfc3339"] = a.CompletedAt.Format(time.RFC3339Nano)
	}
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return protojson.Unmarshal(b, out)
}

func activityToProto(t domain.ActivityType) string {
	switch t {
	case domain.ActivityQuiz:
		return "ACTIVITY_TYPE_QUIZ"
	case domain.ActivitySimulator:
		return "ACTIVITY_TYPE_SIMULATOR"
	default:
		return "ACTIVITY_TYPE_UNSPECIFIED"
	}
}

func statusToProto(s domain.AttemptStatus) string {
	switch s {
	case domain.StatusCreated:
		return "ATTEMPT_STATUS_CREATED"
	case domain.StatusInProgress:
		return "ATTEMPT_STATUS_IN_PROGRESS"
	case domain.StatusSubmitted:
		return "ATTEMPT_STATUS_SUBMITTED"
	case domain.StatusAbandoned:
		return "ATTEMPT_STATUS_ABANDONED"
	case domain.StatusExpired:
		return "ATTEMPT_STATUS_EXPIRED"
	default:
		return "ATTEMPT_STATUS_UNSPECIFIED"
	}
}
