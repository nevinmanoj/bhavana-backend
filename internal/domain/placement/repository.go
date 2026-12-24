package placement

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
)

type PlacementRepository interface {
	// GetEventScoringState returns the event's status and scoring mode (read
	// through Effective). ErrEventNotFound if there is no such event.
	GetEventScoringState(ctx context.Context, db sqlx.ExtContext, eventID int64) (core.EventStatus, core.ScoringMode, error)
	// GetPlacementsByEventID returns the event's sheet, by position then
	// chest number, consolation prizes last.
	GetPlacementsByEventID(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]Placement, error)
	// UpsertPlacement gives an entry its position, replacing any it held.
	UpsertPlacement(ctx context.Context, db sqlx.ExtContext, p *Placement) error
	// DeletePlacement clears an entry's position. No error if it had none.
	DeletePlacement(ctx context.Context, db sqlx.ExtContext, eventID, entryID int64) error
}
