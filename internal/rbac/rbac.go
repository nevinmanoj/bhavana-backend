package rbac

import "slices"

var RolePermissions = map[UserRole][]Permission{
	UserRoleAdmin: {
		PermViewUser, PermResetUserPassword, PermDeleteUser,
		PermCreateEvent, PermUpdateEvent, PermDeleteEvent, PermViewEvent, PermUpdateEventStatus,
		PermCreateSchool, PermUpdateSchool, PermDeleteSchool, PermViewSchool, PermUpdateSchoolStatus,
		PermCreateStudent, PermUpdateStudent, PermDeleteStudent, PermViewStudent,
		PermCreateEntry, PermUpdateEntry, PermViewEntry, PermDeleteEntry,
		PermCreateScore, PermUpdateScore, PermViewScore, PermDeleteScore,
		PermViewResult,
		PermUpdateSettings,
		PermViewDashboard,
		PermViewStats,
	},
	UserRoleJudge: {
		PermViewEvent,
		PermViewEntry,
		PermCreateScore, PermUpdateScore, PermViewScore, PermDeleteScore,
	},
	UserRoleSchoolAdmin: {
		PermViewEvent,
		PermViewSchool, PermUpdateOwnSchool,
		PermCreateStudent, PermUpdateStudent, PermDeleteStudent, PermViewStudent,
		PermCreateEntry, PermUpdateEntry, PermViewEntry, PermDeleteEntry,
	},
	// Coordinators act on every school, but can't create, delete or review
	// (accept, move back to review) schools, create or delete events, finalize
	// (refused in the event service), write scores, change settings or manage
	// accounts. They can read users for the judge and
	// school admin pickers.
	UserRoleCoordinator: {
		PermViewUser,
		PermUpdateEvent, PermViewEvent, PermUpdateEventStatus,
		PermUpdateSchool, PermViewSchool,
		PermCreateStudent, PermUpdateStudent, PermDeleteStudent, PermViewStudent,
		PermCreateEntry, PermUpdateEntry, PermViewEntry, PermDeleteEntry,
		PermViewScore,
		PermViewResult,
		PermViewDashboard,
		PermViewStats,
	},
}

func HasPermission(role UserRole, perm Permission) bool {
	perms, ok := RolePermissions[role]
	if !ok {
		return false
	}
	return slices.Contains(perms, perm)

}
