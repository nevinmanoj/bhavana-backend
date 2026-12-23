package access

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/access"
)

type accessRepository struct {
}

func NewAccessRepository() access.AccessRepository {
	return &accessRepository{}
}

// The student, school and entry checks guard writes only, so they also need the
// school to be accepted: a school in review can sign in but only look.
func (r *accessRepository) HasStudentAccess(ctx context.Context, db sqlx.ExtContext, studentID, userID int64) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1
			FROM students s
			JOIN schools sc ON s.school_id = sc.id
			WHERE s.id = $1 AND sc.school_admin = $2 AND sc.status = 'accepted'
		)
	`

	args := []any{studentID, userID}
	return r.accessQueryExecutor(ctx, db, q, args)
}
func (r *accessRepository) HasSchoolAccess(ctx context.Context, db sqlx.ExtContext, schoolID, userID int64) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1
			FROM schools sc
			WHERE sc.id = $1 AND sc.school_admin = $2 AND sc.status = 'accepted'
		)
	`

	args := []any{schoolID, userID}
	return r.accessQueryExecutor(ctx, db, q, args)
}
func (r *accessRepository) HasScoreAccess(ctx context.Context, db sqlx.ExtContext, scoreID, userID int64) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1
			FROM scores s
			WHERE s.id = $1
			  AND s.judge_id = $2
		)
	`
	args := []any{scoreID, userID}
	return r.accessQueryExecutor(ctx, db, q, args)
}
func (r *accessRepository) HasEntryAccess(ctx context.Context, db sqlx.ExtContext, entryID, userID int64) (bool, error) {
	const q = `
		SELECT EXISTS (
			SELECT 1
			FROM entries t
			JOIN schools sc ON t.school_id = sc.id
			WHERE t.id = $1 AND sc.school_admin = $2 AND sc.status = 'accepted'
		)
	`
	args := []any{entryID, userID}
	return r.accessQueryExecutor(ctx, db, q, args)
}

func (r *accessRepository) IsEventJudge(ctx context.Context, db sqlx.ExtContext, eventID, userID int64) (bool, error) {
	const q = `SELECT EXISTS (SELECT 1 FROM event_judges WHERE event_id = $1 AND user_id = $2)`
	return r.accessQueryExecutor(ctx, db, q, []any{eventID, userID})
}

func (r *accessRepository) IsActiveUser(ctx context.Context, db sqlx.ExtContext, userID int64) (bool, error) {
	const q = `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL)`
	return r.accessQueryExecutor(ctx, db, q, []any{userID})
}

func (r *accessRepository) accessQueryExecutor(ctx context.Context, db sqlx.ExtContext, query string, args []any) (bool, error) {
	var exists bool
	err := sqlx.GetContext(ctx, db, &exists, query, args...)
	if err != nil {
		return false, err
	}

	return exists, nil
}
