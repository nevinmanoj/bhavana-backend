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
	ErrLocked          = errors.New("Positions of a finalized event cannot be changed")
)
