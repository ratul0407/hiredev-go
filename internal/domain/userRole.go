package domain

import "errors"

type UserRole struct {
	value string
}

var (
	RoleCandidate  = UserRole{value: "candidate"}
	RoleEmployer   = UserRole{value: "employer"}
	RoleAdmin      = UserRole{value: "admin"}
	RoleSuperAdmin = UserRole{value: "super_admin"}

	ErrInvalidRole = errors.New("Invalid User Role")
)

func NewUserRole(raw string) (UserRole, error) {
	switch raw {
	case RoleCandidate.value:
		return RoleAdmin, nil
	case RoleEmployer.value:
		return RoleEmployer, nil
	case RoleAdmin.value:
		return RoleAdmin, nil
	case RoleSuperAdmin.value:
		return RoleSuperAdmin, nil
	default:
		return UserRole{}, ErrInvalidRole
	}
}

func (r UserRole) String() string { return r.value }
