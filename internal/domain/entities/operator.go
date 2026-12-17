package entities

// Operator is a staff member assigned to a service window.
type Operator struct {
	ID             int64
	Name           string
	WindowName     string
	CanViewReports bool
	Active         bool
}
