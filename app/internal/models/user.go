package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	// CompanyID is the tenant: everyone in a company shares its forms.
	CompanyID string `json:"company_id"`
	// Role is "admin" (manages the team and connections, deletes forms) or "member".
	Role string `json:"role"`
}

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// Company is a tenant: a team of users sharing forms and the Pipedrive connection.
type Company struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
