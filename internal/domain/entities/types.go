package entities

// MealType identifies a meal service.
type MealType string

const (
	MealBreakfast MealType = "breakfast"
	MealLunch     MealType = "lunch"
	MealDinner    MealType = "dinner"
)

// RegistrationType identifies how an attendance was recorded.
type RegistrationType string

const (
	RegistrationBeneficiary RegistrationType = "beneficiary"
	RegistrationFree        RegistrationType = "free"
)

// AttemptResult describes the outcome of an attendance attempt.
type AttemptResult string

const (
	AttemptNotFound          AttemptResult = "not_found"
	AttemptBeneficiaryOK     AttemptResult = "beneficiary_ok"
	AttemptFreeOK            AttemptResult = "free_ok"
	AttemptAlreadyRegistered AttemptResult = "already_registered"
	AttemptOutsideWindow     AttemptResult = "outside_window"
	AttemptNotEligible       AttemptResult = "not_eligible"
	AttemptNoSchedule        AttemptResult = "no_schedule"
	AttemptError             AttemptResult = "error"
)
