package rbac

import "testing"

// The coordinator's permissions follow the table in
// docs/feature todo/COORDINATOR-ROLE.md.
func TestCoordinatorPermissions(t *testing.T) {
	granted := []Permission{
		PermViewUser,
		PermUpdateEvent, PermViewEvent, PermUpdateEventStatus,
		PermUpdateSchool, PermViewSchool,
		PermCreateStudent, PermUpdateStudent, PermDeleteStudent, PermViewStudent,
		PermCreateEntry, PermUpdateEntry, PermViewEntry, PermDeleteEntry,
		PermViewScore,
		PermViewResult,
		PermViewDashboard,
		PermViewStats,
	}
	refused := []Permission{
		PermResetUserPassword, PermDeleteUser,
		PermCreateEvent, PermDeleteEvent,
		PermCreateSchool, PermDeleteSchool, PermUpdateOwnSchool, PermUpdateSchoolStatus,
		PermCreateScore, PermUpdateScore, PermDeleteScore,
		PermUpdateSettings,
	}
	for _, p := range granted {
		if !HasPermission(UserRoleCoordinator, p) {
			t.Errorf("coordinator should have %s", p)
		}
	}
	for _, p := range refused {
		if HasPermission(UserRoleCoordinator, p) {
			t.Errorf("coordinator should not have %s", p)
		}
	}
	if len(RolePermissions[UserRoleCoordinator]) != len(granted) {
		t.Errorf("coordinator has %d permissions, want exactly the %d listed", len(RolePermissions[UserRoleCoordinator]), len(granted))
	}
}

func TestCanActOnAllSchools(t *testing.T) {
	tests := []struct {
		role UserRole
		want bool
	}{
		{UserRoleAdmin, true},
		{UserRoleCoordinator, true},
		{UserRoleSchoolAdmin, false},
		{UserRoleJudge, false},
		{"", false},
	}
	for _, tt := range tests {
		if got := CanActOnAllSchools(tt.role); got != tt.want {
			t.Errorf("CanActOnAllSchools(%q) = %v, want %v", tt.role, got, tt.want)
		}
	}
}

func TestParseCoordinatorRole(t *testing.T) {
	role, err := ParseUserRole("Coordinator")
	if err != nil || role != UserRoleCoordinator {
		t.Fatalf("ParseUserRole(Coordinator) = %q, %v", role, err)
	}
	if !UserRoleCoordinator.IsValid() {
		t.Error("coordinator should be a valid role")
	}
}

// Coordinators see every school, so the repository filters must not narrow
// them to their own user ID.
func TestCoordinatorScopeIsUnrestricted(t *testing.T) {
	if s := ResolveScope(7, UserRoleCoordinator); s.UserID != nil {
		t.Errorf("coordinator scope = %v, want unrestricted", *s.UserID)
	}
}
