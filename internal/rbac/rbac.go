package rbac

import "slices"

var RolePermissions = map[UserRole][]Permission{
	UserRoleAdmin: {
		PermViewUser, PermResetUserPassword, PermDeleteUser,
		PermCreateEvent, PermUpdateEvent, PermDeleteEvent, PermViewEvent, PermUpdateEventStatus,
		PermCreateSchool, PermUpdateSchool, PermDeleteSchool, PermViewSchool,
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
}

func HasPermission(role UserRole, perm Permission) bool {
	perms, ok := RolePermissions[role]
	if !ok {
		return false
	}
	return slices.Contains(perms, perm)

}
