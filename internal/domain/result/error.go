package result

import "errors"

var (
	ErrInternal     = errors.New("Internal error")
	ErrUnauthorized = errors.New("Unauthorized")

	ErrConsolationPickNeeded  = errors.New("Entries tie for the last consolation prize. Finalize from the event's own page to choose who gets one")
	ErrConsolationPickInvalid = errors.New("The consolation prizes have changed since you chose. Close this, then finalize again")
)
