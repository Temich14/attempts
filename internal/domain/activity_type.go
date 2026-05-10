package domain

// ActivityType classifies the learning activity behind an attempt (bounded context: attempt-service only stores type, not activity content).
type ActivityType string

const (
	ActivityUnspecified ActivityType = ""
	ActivityQuiz        ActivityType = "quiz"
	ActivitySimulator   ActivityType = "simulator"
)

func (t ActivityType) Valid() bool {
	switch t {
	case ActivityQuiz, ActivitySimulator:
		return true
	default:
		return false
	}
}
