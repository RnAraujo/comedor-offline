package entities

import "time"

// Student is a registered university student who may be eligible for meals.
type Student struct {
	ID                 int64
	UID                string
	Code               string
	DNI                string
	FirstName          string
	LastName           string
	ProfessionalSchool string
	AcademicProgram    string
	Faculty            string
	AccessModalityID   int64
	IsBeneficiary      bool
	EligibleBreakfast  bool
	EligibleLunch      bool
	EligibleDinner     bool
	Annotations        string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// IsEligibleFor reports whether the student is eligible for the given meal.
func (s Student) IsEligibleFor(meal MealType) bool {
	switch meal {
	case MealBreakfast:
		return s.EligibleBreakfast
	case MealLunch:
		return s.EligibleLunch
	case MealDinner:
		return s.EligibleDinner
	default:
		return false
	}
}
