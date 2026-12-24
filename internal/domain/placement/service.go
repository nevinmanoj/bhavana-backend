package placement

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/access"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

// PlacementService runs the shared positions sheet of an event scored by
// positions. Any judge of the event (or an admin) may set, move or clear any
// entry's position, one entry at a time so two judges working at once never
// overwrite each other's other rows; the last write to a row wins. Writes
// return the whole sheet, so the caller also sees the other judges' changes.
type PlacementService interface {
	GetEventPlacements(ctx context.Context, eventID int64) ([]Placement, error)
	// SetPlacement gives the entry a position, or a consolation prize when
	// position is nil. The DB holds consolation prizes to their limit.
	SetPlacement(ctx context.Context, eventID, entryID int64, position *int64) ([]Placement, error)
	ClearPlacement(ctx context.Context, eventID, entryID int64) ([]Placement, error)
}

type placementService struct {
	db            *sqlx.DB
	accessService access.AccessService
	repo          PlacementRepository
}

func NewPlacementService(db *sqlx.DB, accessService access.AccessService, repo PlacementRepository) PlacementService {
	return &placementService{db: db, accessService: accessService, repo: repo}
}

func (s *placementService) GetEventPlacements(ctx context.Context, eventID int64) ([]Placement, error) {
	// judges only see the sheets of events they judge; admins and
	// coordinators (PermViewScore) see every sheet
	role := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
	if role == rbac.UserRoleJudge {
		ok, err := s.accessService.CanJudgeEvent(ctx, eventID)
		if err != nil {
			return nil, ErrInternal
		}
		if !ok {
			return nil, ErrUnauthorized
		}
	}
	return s.repo.GetPlacementsByEventID(ctx, s.db, eventID)
}

func (s *placementService) SetPlacement(ctx context.Context, eventID, entryID int64, position *int64) ([]Placement, error) {
	if err := s.checkCanWrite(ctx, eventID); err != nil {
		return nil, err
	}
	userID := ctx.Value(middleware.ContextUserID).(int64)
	p := &Placement{EventID: eventID, EntryID: entryID, Position: position, RecordedBy: &userID}
	if err := s.repo.UpsertPlacement(ctx, s.db, p); err != nil {
		return nil, err
	}
	return s.repo.GetPlacementsByEventID(ctx, s.db, eventID)
}

func (s *placementService) ClearPlacement(ctx context.Context, eventID, entryID int64) ([]Placement, error) {
	if err := s.checkCanWrite(ctx, eventID); err != nil {
		return nil, err
	}
	if err := s.repo.DeletePlacement(ctx, s.db, eventID, entryID); err != nil {
		return nil, err
	}
	return s.repo.GetPlacementsByEventID(ctx, s.db, eventID)
}

// checkCanWrite: an active admin or judge of the event, while the event is
// open and scored by positions. validate_placement enforces the event rules
// on writes too; checking here as well gives clear errors and also holds
// clearing a position to the open window (the DB only locks deletes once
// the event is finalized).
func (s *placementService) checkCanWrite(ctx context.Context, eventID int64) error {
	// login tokens outlive an account delete
	active, err := s.accessService.CallerIsActive(ctx)
	if err != nil {
		return ErrInternal
	}
	if !active {
		return ErrUnauthorized
	}
	ok, err := s.accessService.CanJudgeEvent(ctx, eventID)
	if err != nil {
		return ErrInternal
	}
	if !ok {
		return ErrUnauthorized
	}
	status, mode, err := s.repo.GetEventScoringState(ctx, s.db, eventID)
	if err != nil {
		return err
	}
	if mode != core.ScoringModePositions {
		return ErrNotPositionMode
	}
	if status == core.EventStatusFinalized {
		return ErrLocked
	}
	if status != core.EventStatusOpen {
		return ErrEventNotOpen
	}
	return nil
}
