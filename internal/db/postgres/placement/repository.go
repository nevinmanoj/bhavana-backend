package placement

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

type placementRepository struct {
}

func NewPlacementRepository() placement.PlacementRepository {
	return &placementRepository{}
}

func (r *placementRepository) GetEventScoringState(ctx context.Context, db sqlx.ExtContext, eventID int64) (core.EventStatus, core.ScoringMode, error) {
	var row struct {
		Status core.EventStatus `db:"status"`
		Mode   core.ScoringMode `db:"scoring_mode"`
	}
	err := sqlx.GetContext(ctx, db, &row,
		`SELECT status, scoring_mode FROM events WHERE id = $1`,
		eventID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", placement.ErrEventNotFound
		}
		return "", "", placement.ErrInternal
	}
	return row.Status, row.Mode.Effective(), nil
}

func (r *placementRepository) GetPlacementsByEventID(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]placement.Placement, error) {
	placements := []placement.Placement{}
	err := sqlx.SelectContext(ctx, db, &placements, `
		SELECT p.id, p.event_id, p.entry_id, t.chest_number, p.position,
		       p.recorded_by, u.name AS recorded_by_name, p.updated_at
		FROM entry_placements p
		JOIN entries t     ON t.id = p.entry_id
		LEFT JOIN users u  ON u.id = p.recorded_by
		WHERE p.event_id = $1
		ORDER BY p.position ASC NULLS LAST, t.chest_number ASC NULLS LAST, p.entry_id ASC
	`, eventID)
	if err != nil {
		return nil, placement.ErrInternal
	}
	return placements, nil
}

func (r *placementRepository) UpsertPlacement(ctx context.Context, db sqlx.ExtContext, p *placement.Placement) error {
	// The entry_id conflict target moves an entry that already holds a
	// position. validate_placement checks the proposed row on the insert
	// attempt, so an entry of another event is refused (P0703) before the
	// conflict is ever reached.
	err := sqlx.GetContext(ctx, db, p, `
		INSERT INTO entry_placements (event_id, entry_id, position, recorded_by, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (entry_id) DO UPDATE
		SET position    = EXCLUDED.position,
		    recorded_by = EXCLUDED.recorded_by,
		    updated_at  = NOW()
		RETURNING id, event_id, entry_id, position, recorded_by, updated_at
	`, p.EventID, p.EntryID, p.Position, p.RecordedBy)
	if err != nil {
		return errorMapper(err)
	}
	return nil
}

func (r *placementRepository) DeletePlacement(ctx context.Context, db sqlx.ExtContext, eventID, entryID int64) error {
	_, err := db.ExecContext(ctx,
		`DELETE FROM entry_placements WHERE event_id = $1 AND entry_id = $2`,
		eventID, entryID,
	)
	if err != nil {
		return errorMapper(err)
	}
	return nil
}
