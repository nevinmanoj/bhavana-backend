package placement

import (
	"github.com/lib/pq"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

// Codes raised by db/init/016_create_entry_placements.sql.
func errorMapper(err error) error {
	if pqErr, ok := err.(*pq.Error); ok {
		switch pqErr.Code {
		case "P0701":
			return placement.ErrEventNotOpen
		case "P0702":
			return placement.ErrNotPositionMode
		case "P0703", "23503": // 23503: no such entry
			return placement.ErrEntryMismatch
		case "P0704":
			return placement.ErrUnknownPosition
		case "P0705":
			return placement.ErrLocked
		case "P0706":
			return placement.ErrNoConsolation
		case "P0707":
			return placement.ErrConsolationFull
		case "P0708":
			return placement.ErrWinnersFull
		default:
			return placement.ErrInternal
		}
	}
	return placement.ErrInternal
}
