package event

import (
	. "github.com/nevinmanoj/bhavana-backend/api"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/event"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/result"
)

func GetEventDomainErrorResponse(err error) ErrorResponse {
	switch err {
	//user errrors
	case event.ErrUnauthorized:
		return ErrorResponse{
			StatusCode: 403,
			Message:    event.ErrUnauthorized.Error(),
		}
	case event.ErrNotFound:
		return ErrorResponse{
			StatusCode: 404,
			Message:    event.ErrNotFound.Error(),
		}
	case event.ErrAlreadyExists:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrAlreadyExists.Error(),
		}
	case event.ErrEventFinalized:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrEventFinalized.Error(),
		}
	case event.ErrEventNotDeletable:
		return ErrorResponse{
			StatusCode: 409,
			Message:    event.ErrEventNotDeletable.Error(),
		}
	case event.ErrInvalidStatusChange:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidStatusChange.Error(),
		}
	case event.ErrStatusChangeNotAllowed:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrStatusChangeNotAllowed.Error(),
		}
	case event.ErrEventNotDraft:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrEventNotDraft.Error(),
		}
	case event.ErrInvalidMemberRange:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidMemberRange.Error(),
		}
	case event.ErrInvalidJudge:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidJudge.Error(),
		}
	case event.ErrInvalidJudgeAssignment:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidJudgeAssignment.Error(),
		}
	case event.ErrInvalidJudgeRemoval:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidJudgeRemoval.Error(),
		}
	case event.ErrInvalidCriteriaDeletion:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidCriteriaDeletion.Error(),
		}
	case event.ErrInvalidCriteriaAddition:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidCriteriaAddition.Error(),
		}
	case event.ErrInvalidCriteriaEdit:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidCriteriaEdit.Error(),
		}
	case event.ErrInvalidCriteriaMove:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidCriteriaMove.Error(),
		}
	case event.ErrStandingsRequired:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrStandingsRequired.Error(),
		}
	case event.ErrInvalidStandingModification:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidStandingModification.Error(),
		}
	case event.ErrDuplicateStandingPosition:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrDuplicateStandingPosition.Error(),
		}
	case event.ErrEventNotClosed:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrEventNotClosed.Error(),
		}
	case event.ErrFinalizeAdminOnly:
		return ErrorResponse{
			StatusCode: 403,
			Message:    event.ErrFinalizeAdminOnly.Error(),
		}
	case event.ErrInvalidTiebreakCount:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidTiebreakCount.Error(),
		}
	case event.ErrInvalidScoringMode:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidScoringMode.Error(),
		}
	case event.ErrScoringModeLocked:
		return ErrorResponse{
			StatusCode: 409,
			Message:    event.ErrScoringModeLocked.Error(),
		}
	case event.ErrInvalidConsolationGap:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrInvalidConsolationGap.Error(),
		}
	case event.ErrConsolationInUse:
		return ErrorResponse{
			StatusCode: 409,
			Message:    event.ErrConsolationInUse.Error(),
		}
	//finalizing computes the results, so it can also fail with these
	case result.ErrConsolationPickNeeded, result.ErrConsolationPickInvalid:
		return ErrorResponse{
			StatusCode: 409,
			Message:    err.Error(),
		}
	case event.ErrCriteriaRequired:
		return ErrorResponse{
			StatusCode: 400,
			Message:    event.ErrCriteriaRequired.Error(),
		}

	default:
		return ErrorResponse{
			StatusCode: 500,
			Message:    "Internal server error " + err.Error(),
		}
	}
}
