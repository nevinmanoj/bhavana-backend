package access

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type AccessRepository interface {
	HasStudentAccess(ctx context.Context, db sqlx.ExtContext, studentID, userID int64) (bool, error)
	HasScoreAccess(ctx context.Context, db sqlx.ExtContext, scoreID, userID int64) (bool, error)
	HasSchoolAccess(ctx context.Context, db sqlx.ExtContext, schoolID, userID int64) (bool, error)
	HasEntryAccess(ctx context.Context, db sqlx.ExtContext, entryID, userID int64) (bool, error)
	// IsEventJudge reports whether the user is assigned to judge the event.
	IsEventJudge(ctx context.Context, db sqlx.ExtContext, eventID, userID int64) (bool, error)
	// IsActiveUser is false for a soft-deleted (or unknown) account.
	IsActiveUser(ctx context.Context, db sqlx.ExtContext, userID int64) (bool, error)
}
