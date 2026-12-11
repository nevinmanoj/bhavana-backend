package rbac

const (
	//users
	PermViewUser Permission = "user:view"
	// PermResetUserPassword lets an admin set a new password for a judge,
	// school admin or coordinator. Admin accounts are refused in the service.
	PermResetUserPassword Permission = "user:resetPassword"
	// PermDeleteUser soft-deletes any account except your own and the last admin.
	PermDeleteUser Permission = "user:delete"

	// events
	PermCreateEvent       Permission = "event:create"
	PermUpdateEvent       Permission = "event:update"
	PermUpdateEventStatus Permission = "event:updateStatus"
	PermDeleteEvent       Permission = "event:delete"
	PermViewEvent         Permission = "event:view"

	//schools
	PermCreateSchool Permission = "school:create"
	PermUpdateSchool Permission = "school:update"
	PermDeleteSchool Permission = "school:delete"
	PermViewSchool   Permission = "school:view"
	// PermUpdateOwnSchool lets a school admin edit their own school, except its
	// name and contact email.
	PermUpdateOwnSchool Permission = "school:updateOwn"
	// PermUpdateSchoolStatus accepts a registration or moves a school back to
	// review. Admins only: coordinators can edit a school but not review it.
	PermUpdateSchoolStatus Permission = "school:updateStatus"

	//students
	PermCreateStudent Permission = "student:create"
	PermUpdateStudent Permission = "student:update"
	PermDeleteStudent Permission = "student:delete"
	PermViewStudent   Permission = "student:view"

	//entries
	PermCreateEntry Permission = "entry:create"
	PermUpdateEntry Permission = "entry:update"
	PermViewEntry   Permission = "entry:view"
	PermDeleteEntry Permission = "entry:delete"

	//scores
	PermCreateScore Permission = "score:create"
	PermUpdateScore Permission = "score:update"
	PermViewScore   Permission = "score:view"
	PermDeleteScore Permission = "score:delete"

	//results / leaderboard
	PermViewResult Permission = "result:view"

	//settings
	PermUpdateSettings Permission = "settings:update"

	//dashboard
	PermViewDashboard Permission = "dashboard:view"

	//statistics
	// PermViewStats reads the per-school statistics whether or not the public
	// /stats switch is on. GET /stats itself needs no sign-in while it is on.
	PermViewStats Permission = "stats:view"
)
