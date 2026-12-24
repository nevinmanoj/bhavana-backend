package placement

import (
	. "github.com/nevinmanoj/bhavana-backend/api"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

func GetPlacementDomainErrorResponse(err error) ErrorResponse {
	switch err {
	case placement.ErrUnauthorized:
		return ErrorResponse{StatusCode: 403, Message: err.Error()}
	case placement.ErrEventNotFound:
		return ErrorResponse{StatusCode: 404, Message: err.Error()}
	case placement.ErrEventNotOpen, placement.ErrLocked, placement.ErrConsolationFull, placement.ErrWinnersFull:
		return ErrorResponse{StatusCode: 409, Message: err.Error()}
	case placement.ErrNotPositionMode, placement.ErrEntryMismatch, placement.ErrUnknownPosition, placement.ErrNoConsolation:
		return ErrorResponse{StatusCode: 400, Message: err.Error()}
	default:
		return ErrorResponse{StatusCode: 500, Message: "Internal server error " + err.Error()}
	}
}
