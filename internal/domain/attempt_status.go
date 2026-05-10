package domain

// AttemptStatus is the lifecycle state of an attempt aggregate.
type AttemptStatus string

const (
	StatusCreated    AttemptStatus = "created"
	StatusInProgress AttemptStatus = "in_progress"
	StatusSubmitted  AttemptStatus = "submitted"
	StatusAbandoned  AttemptStatus = "abandoned"
	StatusExpired    AttemptStatus = "expired"
)

func (s AttemptStatus) Terminal() bool {
	switch s {
	case StatusSubmitted, StatusAbandoned, StatusExpired:
		return true
	default:
		return false
	}
}
