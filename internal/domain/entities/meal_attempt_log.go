package entities

import "time"

// MealAttemptLog preserves the outcome and captured identity for each attempt.
type MealAttemptLog struct {
	ID                int64
	RawIdentifier     string
	Meal              MealType
	StudentID         *int64
	CapturedFirstName string
	CapturedLastName  string
	CapturedDNI       string
	Result            AttemptResult
	Detail            string
	WindowName        string
	OperatorID        *int64
	Registered        bool
	CreatedAt         time.Time
}
