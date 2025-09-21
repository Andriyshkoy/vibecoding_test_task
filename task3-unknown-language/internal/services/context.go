package services

import "strings"

// Role enumerates high-level access roles.
type Role string

// Supported role identifiers for actors.
const (
	RoleAdmin      Role = "admin"
	RoleMember     Role = "member"
	RoleAutomation Role = "automation"
)

// AccessContext carries caller identity and permissions.
type AccessContext struct {
	Actor  string
	Roles  []Role
	Scopes []string
}

// HasRole checks whether actor has specified role.
func (a AccessContext) HasRole(role Role) bool {
	for _, r := range a.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasScope validates presence of scope string.
func (a AccessContext) HasScope(scope string) bool {
	scope = strings.TrimSpace(scope)
	for _, s := range a.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// IsPrivileged returns true for admin role.
func (a AccessContext) IsPrivileged() bool {
	return a.HasRole(RoleAdmin)
}
