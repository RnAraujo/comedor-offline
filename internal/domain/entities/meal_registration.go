package entities

import "time"

// MealRegistration records one beneficiary or free meal attendance.
type MealRegistration struct {
	ID                    int64
	ScheduleID            int64
	StudentID             *int64
	ProvisionalStudentID  *int64
	ProvisionalCategoryID *int64
	Type                  RegistrationType
	FreeName              string
	FreeIdentifier        string
	WindowName            string
	RegisteredAt          time.Time
}
