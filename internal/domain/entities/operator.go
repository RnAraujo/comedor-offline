package entities

const (
	RoleAdmin     = "administrador"
	RoleRegistrar = "registrador"
)

// Operator is a staff member assigned to a service window.
type Operator struct {
	ID             int64
	Name           string
	WindowName     string
	CanViewReports bool
	Active         bool
	Username       string
	Role           string
	CredentialSalt []byte
	CredentialHash []byte
}
