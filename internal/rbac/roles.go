package rbac

import (
	"fmt"
	"strings"
)

type UserRole string
type Permission string

const (
	UserRoleAdmin       UserRole = "admin"
	UserRoleJudge       UserRole = "judge"
	UserRoleSchoolAdmin UserRole = "school_admin"
	// UserRoleCoordinator runs the festival across every school without full
	// admin rights. See docs/feature todo/COORDINATOR-ROLE.md.
	UserRoleCoordinator UserRole = "coordinator"
)

func ParseUserRole(v string) (UserRole, error) {
	switch strings.ToLower(v) {
	case "admin":
		return UserRoleAdmin, nil
	case "judge":
		return UserRoleJudge, nil
	case "school_admin":
		return UserRoleSchoolAdmin, nil
	case "coordinator":
		return UserRoleCoordinator, nil
	default:
		return "", fmt.Errorf("Invalid role, must be ['admin','judge','school_admin','coordinator'] ")
	}
}
func (r UserRole) IsValid() bool {
	switch r {
	case UserRoleAdmin, UserRoleJudge, UserRoleSchoolAdmin, UserRoleCoordinator:
		return true
	}
	return false
}

// CanActOnAllSchools reports whether the role works on every school's
// students and entries rather than only its own, and is exempt from the
// registration window and switches that hold school admins back.
func CanActOnAllSchools(role UserRole) bool {
	return role == UserRoleAdmin || role == UserRoleCoordinator
}
