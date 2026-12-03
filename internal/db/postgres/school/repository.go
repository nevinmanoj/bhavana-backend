package school

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

type schoolRepository struct {
}

func NewSchoolWriteRepository() school.SchoolWriteRepository {
	return &schoolRepository{}
}
func NewSchoolReadRepository() school.SchoolReadRepository {
	return &schoolRepository{}
}

// schools
func (s *schoolRepository) SchoolExists(ctx context.Context, db sqlx.ExtContext, schoolID int64) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM schools WHERE id = $1)`
	var exists bool
	err := sqlx.GetContext(ctx, db, &exists, query, schoolID)
	if err != nil {
		return false, err
	}
	return exists, nil
}
func (s *schoolRepository) CreateSchool(ctx context.Context, db sqlx.ExtContext, schoolToCreate *school.School) error {
	query := `
		INSERT INTO schools (
			school_admin,
			name,
			address,
			contact_name,
			contact_email,
			contact_phone,
			status,
			principal_name,
			principal_phone,
			participants_mc,
			participants_pc,
			participants_hi,
			non_participants,
			total_staff,
			total_parents
		)
		VALUES (
			:school_admin,
			:name,
			:address,
			:contact_name,
			:contact_email,
			:contact_phone,
			:status,
			:principal_name,
			:principal_phone,
			:participants_mc,
			:participants_pc,
			:participants_hi,
			:non_participants,
			:total_staff,
			:total_parents
		)
		RETURNING id, created_at
	`

	rows, err := sqlx.NamedQueryContext(ctx, db, query, schoolToCreate)
	if err != nil {
		return errorMapper(err)
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&schoolToCreate.ID, &schoolToCreate.CreatedAt)
		if err != nil {
			return err
		}
		return nil
	}

	return sql.ErrNoRows
}
func (s *schoolRepository) DeleteSchool(ctx context.Context, db sqlx.ExtContext, id int64) error {
	query := `DELETE FROM schools WHERE id = $1`
	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return errorMapper(err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return school.ErrSchoolNotFound
	}
	return nil
}
func (s *schoolRepository) GetAllSchools(ctx context.Context, db sqlx.ExtContext) ([]school.School, error) {
	schools := []school.School{}
	scope := ctx.Value(middleware.ContextScope).(rbac.Scope)
	role := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
	baseQuery := `SELECT * FROM schools`
	args := []any{}
	if scope.UserID != nil && role == rbac.UserRoleSchoolAdmin {
		baseQuery += " WHERE school_admin = $1"
		args = append(args, scope.UserID)
	}
	err := sqlx.SelectContext(
		ctx, db,
		&schools,
		baseQuery, args...,
	)
	if err != nil {
		return nil, err
	}
	return schools, nil
}
func (s *schoolRepository) GetSchoolByID(ctx context.Context, db sqlx.ExtContext, id int64) (*school.School, error) {
	schools := []school.School{}
	baseQuery := `SELECT * FROM schools
		 			WHERE id = $1`
	args := []any{id}
	scope := ctx.Value(middleware.ContextScope).(rbac.Scope)
	role := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
	if scope.UserID != nil && role == rbac.UserRoleSchoolAdmin {
		baseQuery += " AND school_admin = $2"
		args = append(args, scope.UserID)
	}
	err := sqlx.SelectContext(
		ctx, db,
		&schools,
		baseQuery,
		args...,
	)

	if err != nil {
		return nil, school.ErrInternal
	}

	if len(schools) == 0 {
		return nil, school.ErrSchoolNotFound
	}
	school := schools[0]
	return &school, nil
}
func (s *schoolRepository) UpdateSchool(ctx context.Context, db sqlx.ExtContext, schoolToUpdate *school.School) error {
	query := `
		UPDATE schools
		SET name = :name,
			school_admin = :school_admin,
			address = :address,
			contact_name = :contact_name,
			contact_email = :contact_email,
			contact_phone = :contact_phone,
			principal_name = :principal_name,
			principal_phone = :principal_phone,
			participants_mc = :participants_mc,
			participants_pc = :participants_pc,
			participants_hi = :participants_hi,
			non_participants = :non_participants,
			total_staff = :total_staff,
			total_parents = :total_parents
		WHERE id = :id
	`
	result, err := sqlx.NamedExecContext(ctx, db, query, schoolToUpdate)
	if err != nil {
		return errorMapper(err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return school.ErrInternal
	}
	if rows == 0 {
		return school.ErrSchoolNotFound
	}
	return nil
}

// students
func (s *schoolRepository) UpdateStudent(ctx context.Context, db sqlx.ExtContext, studentToUpdate *school.Student) error {
	query := `
		UPDATE students
		SET name = :name
		WHERE id = :id
	`
	result, err := sqlx.NamedExecContext(ctx, db, query, studentToUpdate)
	if err != nil {
		return errorMapper(err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return school.ErrStudentNotFound
	}
	return nil
}
func (s *schoolRepository) CreateStudent(ctx context.Context, db sqlx.ExtContext, studentToCreate *school.Student) error {
	query := `
		INSERT INTO students (
			name,
			school_id,
			dob,
			category
		)
		VALUES (
			:name,
			:school_id,
			:dob,
			:category
		)
		RETURNING id, created_at
	`

	rows, err := sqlx.NamedQueryContext(ctx, db, query, studentToCreate)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		rows.Scan(&studentToCreate.ID, &studentToCreate.CreatedAt)
		return nil
	}

	return sql.ErrNoRows
}
func (s *schoolRepository) DeleteStudent(ctx context.Context, db sqlx.ExtContext, id int64) error {

	result, err := db.ExecContext(ctx, "DELETE FROM students WHERE id = $1", id)
	if err != nil {
		return errorMapper(err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return school.ErrStudentNotFound
	}
	return nil
}

// LockStudent takes FOR UPDATE, which conflicts with the FOR KEY SHARE lock an
// entry_members insert takes on the student it references: an add racing this
// transaction either committed first (and StudentEntryEvents sees it) or waits.
func (s *schoolRepository) LockStudent(ctx context.Context, db sqlx.ExtContext, id int64) error {
	var lockedID int64
	err := sqlx.GetContext(ctx, db, &lockedID, `SELECT id FROM students WHERE id = $1 FOR UPDATE`, id)
	if err == sql.ErrNoRows {
		return school.ErrStudentNotFound
	}
	if err != nil {
		return school.ErrInternal
	}
	return nil
}

func (s *schoolRepository) StudentEntryEvents(ctx context.Context, db sqlx.ExtContext, id int64) ([]string, error) {
	titles := []string{}
	err := sqlx.SelectContext(ctx, db, &titles, `
		SELECT DISTINCT ev.title
		FROM entry_members em
		JOIN entries en ON en.id = em.entry_id
		JOIN events ev ON ev.id = en.event_id
		WHERE em.student_id = $1
		ORDER BY ev.title`, id)
	if err != nil {
		return nil, school.ErrInternal
	}
	return titles, nil
}
// studentScopedFrom builds the FROM/JOIN clause and role-based scope
// conditions shared by GetAllStudents and CountStudents, so a school admin's
// total count can never disagree with the rows they can actually see.
// selectClause is the only thing that differs between the two callers.
func studentScopedFrom(ctx context.Context, selectClause string) (baseQuery string, conditions []string, args []any) {
	scope := ctx.Value(middleware.ContextScope).(rbac.Scope)
	role := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
	baseQuery = selectClause + ` FROM students s`
	if scope.UserID != nil && role == rbac.UserRoleSchoolAdmin {
		baseQuery += " JOIN schools sc ON s.school_id = sc.id"
		conditions = append(conditions, "sc.school_admin = ?")
		args = append(args, scope.UserID)
	}
	return baseQuery, conditions, args
}

func (s *schoolRepository) GetAllStudents(ctx context.Context, db sqlx.ExtContext, filter school.StudentFilter) ([]school.Student, error) {
	students := []school.Student{}
	baseQuery, conditions, args := studentScopedFrom(ctx, "SELECT s.*")
	finalQuery, args, err := buildStudentQuery(baseQuery, args, conditions, filter)
	if err != nil {
		return nil, err
	}
	err = sqlx.SelectContext(
		ctx, db,
		&students,
		finalQuery, args...,
	)
	if err != nil {
		return nil, err
	}
	return students, nil
}

// CountStudents returns how many rows GetAllStudents would return for the
// same filter and caller, ignoring filter.Limit/Offset - the "N of TOTAL"
// half of a paginated list.
func (s *schoolRepository) CountStudents(ctx context.Context, db sqlx.ExtContext, filter school.StudentFilter) (int64, error) {
	baseQuery, conditions, args := studentScopedFrom(ctx, "SELECT COUNT(*)")
	finalQuery, finalArgs, err := buildStudentCountQuery(baseQuery, args, conditions, filter)
	if err != nil {
		return 0, err
	}
	var total int64
	if err := sqlx.GetContext(ctx, db, &total, finalQuery, finalArgs...); err != nil {
		return 0, err
	}
	return total, nil
}
func (s *schoolRepository) GetStudentByID(ctx context.Context, db sqlx.ExtContext, id int64) (*school.Student, error) {
	students := []school.Student{}
	args := []any{id}
	conditions := []string{"s.id = ?"}
	baseQuery := `SELECT s.* FROM students s`
	scope := ctx.Value(middleware.ContextScope).(rbac.Scope)
	role := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
	if scope.UserID != nil && role == rbac.UserRoleSchoolAdmin {
		baseQuery += " JOIN schools sc ON sc.id = s.school_id "
		conditions = append(conditions, "sc.school_admin = ?")
		args = append(args, scope.UserID)
	}
	finalQuery, finalArgs, err := buildStudentQuery(baseQuery, args, conditions, school.StudentFilter{})
	if err != nil {
		return nil, err
	}
	err = sqlx.SelectContext(
		ctx, db,
		&students,
		finalQuery,
		finalArgs...,
	)

	if err != nil {
		return nil, school.ErrInternal
	}

	if len(students) == 0 {
		return nil, school.ErrStudentNotFound
	}
	student := students[0]
	return &student, nil
}
func (s *schoolRepository) StudentExists(ctx context.Context, db sqlx.ExtContext, studentID int64) (bool, error) {
	var count int
	err := db.QueryRowxContext(ctx,
		`SELECT COUNT(*) FROM students WHERE id = $1`, studentID,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *schoolRepository) UpdateSchoolStatus(ctx context.Context, db sqlx.ExtContext, id int64, status core.SchoolStatus) error {
	result, err := db.ExecContext(ctx, `UPDATE schools SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return errorMapper(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return school.ErrInternal
	}
	if rows == 0 {
		return school.ErrSchoolNotFound
	}
	return nil
}

func (s *schoolRepository) LockSchool(ctx context.Context, db sqlx.ExtContext, id int64) (*school.LockedSchool, error) {
	var locked school.LockedSchool
	err := sqlx.GetContext(ctx, db, &locked,
		`SELECT school_admin, status, name, contact_email FROM schools WHERE id = $1 FOR UPDATE`, id)
	if err == sql.ErrNoRows {
		return nil, school.ErrSchoolNotFound
	}
	if err != nil {
		return nil, school.ErrInternal
	}
	return &locked, nil
}

func (s *schoolRepository) UpdateSchoolDetails(ctx context.Context, db sqlx.ExtContext, schoolToUpdate *school.School) error {
	query := `
		UPDATE schools
		SET address = :address,
			contact_name = :contact_name,
			contact_phone = :contact_phone,
			principal_name = :principal_name,
			principal_phone = :principal_phone,
			participants_mc = :participants_mc,
			participants_pc = :participants_pc,
			participants_hi = :participants_hi,
			non_participants = :non_participants,
			total_staff = :total_staff,
			total_parents = :total_parents
		WHERE id = :id
	`
	result, err := sqlx.NamedExecContext(ctx, db, query, schoolToUpdate)
	if err != nil {
		return errorMapper(err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return school.ErrSchoolNotFound
	}
	return nil
}

func (s *schoolRepository) UpdateContactEmail(ctx context.Context, db sqlx.ExtContext, id int64, email string) error {
	result, err := db.ExecContext(ctx, `UPDATE schools SET contact_email = $1 WHERE id = $2`, email, id)
	if err != nil {
		return errorMapper(err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return school.ErrSchoolNotFound
	}
	return nil
}

func (s *schoolRepository) GetSettings(ctx context.Context, db sqlx.ExtContext) (*school.Settings, error) {
	var settings school.Settings
	query := `SELECT school_registration_open, student_registration_open, entry_registration_open, stats_public FROM app_settings`
	if err := sqlx.GetContext(ctx, db, &settings, query); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (s *schoolRepository) UpdateSettings(ctx context.Context, db sqlx.ExtContext, settings *school.Settings) error {
	_, err := db.ExecContext(ctx, `
		UPDATE app_settings
		SET school_registration_open = $1, student_registration_open = $2, entry_registration_open = $3, stats_public = $4, updated_at = NOW()
	`, settings.SchoolRegistrationOpen, settings.StudentRegistrationOpen, settings.EntryRegistrationOpen, settings.StatsPublic)
	return err
}
