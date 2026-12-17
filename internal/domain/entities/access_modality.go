package entities

import "time"

// AccessModality describes the student's access category.
type AccessModality struct {
	ID          int64
	Alias       string
	Name        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
