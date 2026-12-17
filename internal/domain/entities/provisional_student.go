package entities

import "time"

// ProvisionalCategory groups temporary student records.
type ProvisionalCategory struct {
	ID          int64
	Code        string
	Name        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProvisionalStudent stores an attendee who is not in the official student list.
type ProvisionalStudent struct {
	ID               int64
	DNI              string
	StudentCode      string
	FirstName        string
	LastName         string
	CategoryID       int64
	Meal             *MealType
	RegistrationDate *time.Time
	Notes            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
