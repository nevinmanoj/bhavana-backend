package school

import (
	"errors"
	"strings"
)

// StudentInEntriesError refuses changing a student who is still a member of an
// entry. A delete would quietly shrink the entry, even below its event's
// minimum team size. An edit could change details the entry was made with,
// such as moving them out of the event's category. Events holds the titles of
// those entries' events.
type StudentInEntriesError struct {
	Events []string
	// Action is what was refused, as a verb: "delete" or "edit".
	Action string
}

const (
	StudentActionDelete = "delete"
	StudentActionEdit   = "edit"
)

func (e *StudentInEntriesError) Error() string {
	return "This student is in an entry for " + strings.Join(e.Events, ", ") +
		". Remove them from the entry first, then " + e.Action + " the student."
}

var (
	ErrSchoolNotFound              = errors.New("school not found")
	ErrStudentNotFound             = errors.New("student not found")
	ErrInternal                    = errors.New("Internal error")
	ErrUnauthorized                = errors.New("Unauthorized")
	ErrSchoolAdminAlreadyHasSchool = errors.New("school admin already has a school")
	ErrLockedByFinalizedEvent      = errors.New("cannot delete: it has entries, scores or results in a finalized event")
	ErrEmailTaken                  = errors.New("An account with this email already exists.")
	ErrRegistrationClosed          = errors.New("School registration is currently closed.")
	ErrStudentRegistrationClosed   = errors.New("Student registration isn't open yet.")
	ErrMailFailed                  = errors.New("Couldn't send the email, so nothing was changed. Please try again.")
	ErrMailRateLimited             = errors.New("Too many emails were sent recently. Nothing was changed. Try again in a few minutes.")
	ErrNoSchoolAdmin               = errors.New("This school has no school admin account to send login details to.")
	ErrContactEmailLocked          = errors.New("This school's email is also its sign-in email. Use Send login details to change it.")
	ErrSignInEmailAdminOnly        = errors.New("Only an admin can change a school admin's sign-in email. You can send login details to their current email.")
)
