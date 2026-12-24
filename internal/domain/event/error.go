package event

import (
	"errors"
)

var (
	ErrNotFound            = errors.New("Event not found")
	ErrInternal            = errors.New("Internal error")
	ErrUnauthorized        = errors.New("Unauthorized")
	ErrAlreadyExists       = errors.New("Event already exists")
	ErrEventFinalized      = errors.New("Event is finalized and cannot be modified")
	ErrInvalidStatusChange = errors.New("Invalid event status transition. Allowed: draft -> registration_open <-> registration_closed -> preparing -> open <-> closed -> finalized")
	ErrStatusChangeNotAllowed = errors.New("Event status cannot be changed while editing an event. Reload the page and use the status actions")
	ErrEventNotDraft       = errors.New("Event is not in draft status, cannot edit fields")
	ErrInvalidMemberRange  = errors.New("Invalid member range")

	ErrInvalidJudge           = errors.New("User is invalid or not a judge")
	ErrInvalidJudgeAssignment = errors.New("Judges can only be added when event is DRAFT, PREPARING, OPEN or CLOSED. Current status does not allow this operation")
	ErrInvalidJudgeRemoval    = errors.New("Judges can only be removed when event is DRAFT or PREPARING. Current status does not allow this operation")

	ErrInvalidCriteriaDeletion = errors.New("Event criteria can only be deleted when event is DRAFT or PREPARING. Current status does not allow this operation")
	ErrInvalidCriteriaAddition = errors.New("Event criteria can only be added when event is DRAFT or PREPARING. Current status does not allow this operation")
	ErrInvalidCriteriaEdit     = errors.New("Event criteria can only be edited when event is DRAFT or PREPARING. Current status does not allow this operation")
	ErrInvalidCriteriaMove     = errors.New("Event criteria can only be moved when event is DRAFT or PREPARING. Current status does not allow this operation")

	ErrStandingsRequired           = errors.New("At least one position-points mapping is required")
	ErrInvalidStandingModification = errors.New("Event standings can only be modified when event is DRAFT or PREPARING. Current status does not allow this operation")
	ErrDuplicateStandingPosition   = errors.New("Duplicate position in standings, each position must be unique")
	ErrEventNotClosed              = errors.New("Event must be CLOSED before it can be finalized")
	ErrFinalizeAdminOnly           = errors.New("Only an admin can finalize an event")
	ErrCriteriaRequired             = errors.New("At least one scoring criterion is required before the event can be opened for judging")
	ErrChestNumbersNotDrawn        = errors.New("Chest numbers could not be drawn for this event")
	ErrEventNotDeletable           = errors.New("Events can only be deleted while in DRAFT or PREPARING")
	ErrInvalidTiebreakCount        = errors.New("Tie-break criteria count cannot be negative")
	ErrInvalidScoringMode          = errors.New("Scoring mode must be 'marks' or 'positions'")
	ErrScoringModeLocked           = errors.New("Scoring mode can only be changed while the event is DRAFT or PREPARING")
	ErrConsolationInUse            = errors.New("Remove the consolation entries from the Positions tab before turning consolation prizes off")
	ErrInvalidConsolationGap       = errors.New("The consolation prize gap must be between 0 and 100 percent")
)
