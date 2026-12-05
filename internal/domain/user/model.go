package user

import (
	"time"

	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

type User struct {
	ID           int64         `db:"id"`
	Name         string        `db:"name"`
	Email        string        `db:"email"`
	PasswordHash string        `db:"password_hash"`
	Role         rbac.UserRole `db:"role"`
	CreatedAt    time.Time     `db:"created_at"`
	// DeletedAt is set when an admin deletes the account (soft delete). The
	// repository's reads skip deleted users, so this is always nil on a User
	// the service gets back.
	DeletedAt *time.Time `db:"deleted_at"`
}

// SchoolLink is the school a school admin account logs in for.
type SchoolLink struct {
	ID     int64             `db:"id"`
	Name   string            `db:"name"`
	Status core.SchoolStatus `db:"status"`
}

// EventLink is an event a judge is assigned to.
type EventLink struct {
	ID     int64            `db:"id"`
	Title  string           `db:"title"`
	Status core.EventStatus `db:"status"`
}

// StaysAssigned: the DB only lets a judge be taken off an event while it is in
// draft or preparing (check_event_judge_modification), so a deleted judge stays
// listed on every later event, scores and all.
func (e EventLink) StaysAssigned() bool {
	return e.Status != core.EventStatusDraft && e.Status != core.EventStatusPreparing
}

// UserLinks is what deleting a user touches, shown to the admin first.
type UserLinks struct {
	School *SchoolLink
	Events []EventLink
}
