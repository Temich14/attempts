package httpinbound

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/aquilia/attempt-service/internal/application"
	"github.com/aquilia/attempt-service/internal/domain"
)

// RegisterRoutes wires REST handlers on top of the same application layer as gRPC.
func RegisterRoutes(r *gin.Engine, app *application.AttemptApplication) {
	v1 := r.Group("/v1")
	{
		v1.POST("/attempts", create(app))
		v1.POST("/attempts/:id/draft", saveDraft(app))
		v1.POST("/attempts/:id/submit", submit(app))
		v1.POST("/attempts/:id/abandon", abandon(app))
		v1.GET("/attempts/:id", get(app))
		v1.GET("/sessions/:sessionId/active-attempts", listActive(app))
	}
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
}

func create(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			SessionID        string `json:"sessionId"`
			UserID           string `json:"userId"`
			ActivityID       string `json:"activityId"`
			ActivityType     string `json:"activityType"`
			MaxAttempts      int    `json:"maxAttempts"`
			IdempotencyKey   string `json:"idempotencyKey"`
			MetadataJSON     string `json:"metadataJson"`
			ExpiresAtRFC3339 string `json:"expiresAtRfc3339"`
		}
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		sid, err := uuid.Parse(body.SessionID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sessionId"})
			return
		}
		at := activityFromREST(body.ActivityType)
		if !at.Valid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "activityType"})
			return
		}
		var exp *time.Time
		if body.ExpiresAtRFC3339 != "" {
			t, err := time.Parse(time.RFC3339, body.ExpiresAtRFC3339)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "expiresAt"})
				return
			}
			exp = &t
		}
		md := json.RawMessage(`{}`)
		if body.MetadataJSON != "" {
			md = json.RawMessage(body.MetadataJSON)
		}
		a, replay, err := app.CreateAttempt(c.Request.Context(), application.CreateParams{
			SessionID:      sid,
			UserID:         body.UserID,
			ActivityID:     body.ActivityID,
			ActivityType:   at,
			MaxAttempts:    body.MaxAttempts,
			IdempotencyKey: body.IdempotencyKey,
			Metadata:       md,
			ExpiresAt:      exp,
		})
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"attempt": toAttemptJSON(a), "idempotentReplay": replay})
	}
}

func activityFromREST(s string) domain.ActivityType {
	switch strings.TrimSpace(s) {
	case "ACTIVITY_TYPE_QUIZ", "quiz":
		return domain.ActivityQuiz
	case "ACTIVITY_TYPE_SIMULATOR", "simulator":
		return domain.ActivitySimulator
	default:
		return domain.ActivityUnspecified
	}
}

func saveDraft(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id"})
			return
		}
		var body struct {
			AnswersPartialJSON string `json:"answersPartialJson"`
			Revision           int32  `json:"revision"`
			AutosaveSeq        int64  `json:"autosaveSeq"`
		}
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		snap, err := app.SaveDraft(c.Request.Context(), application.SaveDraftParams{
			AttemptID:   id,
			PartialJSON: []byte(body.AnswersPartialJSON),
			Revision:    body.Revision,
			AutosaveSeq: body.AutosaveSeq,
		})
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"revision": snap.Revision, "savedAtRfc3339": snap.SavedAt.UTC().Format(time.RFC3339Nano)})
	}
}

func submit(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id"})
			return
		}
		var body struct {
			AnswersJSON     string `json:"answersJson"`
			ComputeRawScore bool   `json:"computeRawScore"`
		}
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		a, raw, _, err := app.SubmitAttempt(c.Request.Context(), application.SubmitParams{
			AttemptID:       id,
			AnswersJSON:     []byte(body.AnswersJSON),
			ComputeRawScore: body.ComputeRawScore,
		})
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		rs := 0.0
		if raw != nil {
			rs = *raw
		}
		sub, _ := json.Marshal(map[string]any{"answers": json.RawMessage(body.AnswersJSON), "score": rs})
		c.JSON(http.StatusOK, gin.H{"attempt": toAttemptJSON(a), "submissionJson": string(sub), "rawScore": rs})
	}
}

func abandon(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id"})
			return
		}
		var body struct {
			Reason string `json:"reason"`
			Kind   string `json:"kind"`
		}
		_ = c.BindJSON(&body)
		a, err := app.AbandonAttempt(c.Request.Context(), application.AbandonParams{
			AttemptID: id,
			Reason:    body.Reason,
			Kind:      mapAbandonKindHTTP(body.Kind),
		})
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"attempt": toAttemptJSON(a)})
	}
}

func mapAbandonKindHTTP(k string) string {
	switch strings.TrimSpace(k) {
	case "ABANDON_KIND_TIMEOUT", "timeout":
		return "timeout"
	case "ABANDON_KIND_CLIENT_DISCONNECT", "disconnect":
		return "client_disconnect"
	default:
		return "manual"
	}
}

func get(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id"})
			return
		}
		with := c.Query("includeDraft") == "true" || c.Query("include_draft") == "1"
		a, draft, err := app.GetAttempt(c.Request.Context(), id, with)
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		out := gin.H{"attempt": toAttemptJSON(a)}
		if draft != nil {
			out["draftJson"] = string(draft.AnswersJSON)
			out["draftRevision"] = draft.Revision
		}
		c.JSON(http.StatusOK, out)
	}
}

func listActive(app *application.AttemptApplication) gin.HandlerFunc {
	return func(c *gin.Context) {
		sid, err := uuid.Parse(c.Param("sessionId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sessionId"})
			return
		}
		uid := c.Query("userId")
		if uid == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "userId required"})
			return
		}
		list, err := app.ListActive(c.Request.Context(), sid, uid)
		if err != nil {
			c.JSON(mapHTTPErr(err), gin.H{"error": err.Error()})
			return
		}
		out := make([]gin.H, 0, len(list))
		for i := range list {
			out = append(out, toAttemptJSON(&list[i]))
		}
		c.JSON(http.StatusOK, gin.H{"attempts": out})
	}
}

func toAttemptJSON(a *domain.Attempt) gin.H {
	meta := string(a.Metadata)
	if meta == "" {
		meta = "{}"
	}
	h := gin.H{
		"id":               a.ID.String(),
		"sessionId":        a.SessionID.String(),
		"userId":           a.UserID,
		"activityId":       a.ActivityID,
		"activityType":     activityToREST(a.ActivityType),
		"attemptNumber":    a.AttemptNumber,
		"maxAttempts":      a.MaxAttempts,
		"status":           statusToREST(a.Status),
		"idempotencyKey":   a.IdempotencyKey,
		"metadataJson":     meta,
		"startedAtRfc3339": a.StartedAt.UTC().Format(time.RFC3339Nano),
		"createdAtRfc3339": a.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updatedAtRfc3339": a.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if a.ExpiresAt != nil {
		h["expiresAtRfc3339"] = a.ExpiresAt.UTC().Format(time.RFC3339Nano)
	}
	if a.CompletedAt != nil {
		h["completedAtRfc3339"] = a.CompletedAt.UTC().Format(time.RFC3339Nano)
	}
	return h
}

func activityToREST(t domain.ActivityType) string {
	switch t {
	case domain.ActivityQuiz:
		return "ACTIVITY_TYPE_QUIZ"
	case domain.ActivitySimulator:
		return "ACTIVITY_TYPE_SIMULATOR"
	default:
		return "ACTIVITY_TYPE_UNSPECIFIED"
	}
}

func statusToREST(s domain.AttemptStatus) string {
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

func mapHTTPErr(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrMaxAttemptsExceeded):
		return http.StatusTooManyRequests
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidTransition):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
