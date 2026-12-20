package entities

import "time"

// MealCount summarizes successful registrations for one meal service.
type MealCount struct {
	Meal             MealType
	Total            int
	BeneficiaryCount int
	FreeCount        int
}

// DailyReport summarizes registrations for one calendar day.
type DailyReport struct {
	Date             time.Time
	Total            int
	BeneficiaryCount int
	FreeCount        int
	Meals            []MealCount
}

// ModalityReport summarizes beneficiary registrations by access modality.
type ModalityReport struct {
	ModalityName string
	Count        int
}

// ScheduleReport summarizes registrations for one configured meal schedule.
type ScheduleReport struct {
	ScheduleID       int64
	Meal             MealType
	StartTime        string
	EndTime          string
	Total            int
	BeneficiaryCount int
	FreeCount        int
}

// FreeAttendanceReport contains one successfully registered free attendee.
type FreeAttendanceReport struct {
	RegisteredAt time.Time
	Meal         MealType
	Name         string
	Identifier   string
	WindowName   string
	CategoryName string
}

// AttendanceDetail describes one successful attendance registration of any kind.
type AttendanceDetail struct {
	RegistrationID      int64
	RegisteredAt        time.Time
	Meal                MealType
	RegistrationType    RegistrationType
	Provisional         bool
	WindowName          string
	DNI                 string
	StudentCode         string
	FirstName           string
	LastName            string
	ProfessionalSchool  string
	AcademicProgram     string
	Faculty             string
	AccessModality      string
	ProvisionalCategory string
}

// StudentAttendanceReport describes a beneficiary student served in one meal turn.
type StudentAttendanceReport struct {
	RegistrationID     int64
	ScheduleID         int64
	RegisteredAt       time.Time
	Meal               MealType
	StudentID          int64
	StudentCode        string
	DNI                string
	FirstName          string
	LastName           string
	ProfessionalSchool string
	AcademicProgram    string
	Faculty            string
	AccessModality     string
	WindowName         string
}
