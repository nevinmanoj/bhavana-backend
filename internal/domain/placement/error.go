package placement

import "errors"

var (
	ErrInternal        = errors.New("Internal error")
	ErrUnauthorized    = errors.New("Only an admin or a judge of this event can enter positions")
	ErrEventNotFound   = errors.New("Event not found")
	ErrEventNotOpen    = errors.New("Positions can only be entered while the event is open for judging")
	ErrNotPositionMode = errors.New("This event is scored by marks, not by positions")
	ErrEntryMismatch   = errors.New("Entry does not belong to this event")
	ErrUnknownPosition = errors.New("That position is not in this event's points list")
	ErrNoConsolation   = errors.New("This event has no consolation prizes")
	ErrConsolationFull = errors.New("No consolation prize is left for this event")
	ErrWinnersFull     = errors.New("This event already has 5 winners. Remove a consolation prize first, then add this one")
	ErrLocked          = errors.New("Positions of a finalized event cannot be changed")
)
