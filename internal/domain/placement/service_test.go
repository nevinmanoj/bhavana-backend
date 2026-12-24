package placement

import (
	"context"
	"errors"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/access"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

// fakeAccess answers only the checks the placement service makes; the
// embedded interface panics if anything else is called.
type fakeAccess struct {
	access.AccessService
	active   bool
	canJudge bool
	judged   []int64 // event IDs CanJudgeEvent was asked about
}

func (f *fakeAccess) CallerIsActive(context.Context) (bool, error) { return f.active, nil }
func (f *fakeAccess) CanJudgeEvent(_ context.Context, eventID int64) (bool, error) {
	f.judged = append(f.judged, eventID)
	return f.canJudge, nil
}

type fakeRepo struct {
	status   core.EventStatus
	mode     core.ScoringMode
	stateErr error
	sheet    []Placement
	upserts  []Placement
	deletes  [][2]int64
}

func (f *fakeRepo) GetEventScoringState(context.Context, sqlx.ExtContext, int64) (core.EventStatus, core.ScoringMode, error) {
	return f.status, f.mode, f.stateErr
}
func (f *fakeRepo) GetPlacementsByEventID(context.Context, sqlx.ExtContext, int64) ([]Placement, error) {
	return f.sheet, nil
}
func (f *fakeRepo) UpsertPlacement(_ context.Context, _ sqlx.ExtContext, p *Placement) error {
	f.upserts = append(f.upserts, *p)
	return nil
}
func (f *fakeRepo) DeletePlacement(_ context.Context, _ sqlx.ExtContext, eventID, entryID int64) error {
	f.deletes = append(f.deletes, [2]int64{eventID, entryID})
	return nil
}

func at(position int64) *int64 { return &position }

func callerCtx(userID int64, role rbac.UserRole) context.Context {
	ctx := context.WithValue(context.Background(), middleware.ContextUserID, userID)
	return context.WithValue(ctx, middleware.ContextUserRole, role)
}

// An open event scored by positions, a judge assigned to it: the case where
// writes go through.
func writable() (*fakeAccess, *fakeRepo) {
	return &fakeAccess{active: true, canJudge: true},
		&fakeRepo{status: core.EventStatusOpen, mode: core.ScoringModePositions, sheet: []Placement{{EntryID: 3, Position: at(1)}}}
}

func TestSetPlacement_SavesForTheCallerAndReturnsTheSheet(t *testing.T) {
	acc, repo := writable()
	s := NewPlacementService(nil, acc, repo)

	sheet, err := s.SetPlacement(callerCtx(12, rbac.UserRoleJudge), 7, 3, at(2))
	if err != nil {
		t.Fatalf("SetPlacement: %v", err)
	}
	if len(repo.upserts) != 1 {
		t.Fatalf("expected one upsert, got %d", len(repo.upserts))
	}
	got := repo.upserts[0]
	if got.EventID != 7 || got.EntryID != 3 || got.Position == nil || *got.Position != 2 {
		t.Errorf("upserted %+v, want event 7, entry 3, position 2", got)
	}
	if got.RecordedBy == nil || *got.RecordedBy != 12 {
		t.Errorf("recorded_by = %v, want the caller (12)", got.RecordedBy)
	}
	if len(sheet) != 1 {
		t.Errorf("expected the event's sheet back, got %+v", sheet)
	}
	if len(acc.judged) != 1 || acc.judged[0] != 7 {
		t.Errorf("CanJudgeEvent asked about %v, want [7]", acc.judged)
	}
}

// No position means a consolation prize; the DB decides whether one is left.
func TestSetPlacement_Consolation(t *testing.T) {
	acc, repo := writable()
	s := NewPlacementService(nil, acc, repo)

	if _, err := s.SetPlacement(callerCtx(12, rbac.UserRoleJudge), 7, 3, nil); err != nil {
		t.Fatalf("SetPlacement: %v", err)
	}
	if len(repo.upserts) != 1 || repo.upserts[0].Position != nil || repo.upserts[0].EntryID != 3 {
		t.Errorf("upserts = %+v, want entry 3 with no position", repo.upserts)
	}
}

func TestClearPlacement_DeletesAndReturnsTheSheet(t *testing.T) {
	acc, repo := writable()
	s := NewPlacementService(nil, acc, repo)

	if _, err := s.ClearPlacement(callerCtx(12, rbac.UserRoleJudge), 7, 3); err != nil {
		t.Fatalf("ClearPlacement: %v", err)
	}
	if len(repo.deletes) != 1 || repo.deletes[0] != [2]int64{7, 3} {
		t.Errorf("deletes = %v, want [[7 3]]", repo.deletes)
	}
}

// Every refusal applies to setting and clearing alike, and nothing is written.
func TestWritesRefused(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakeAccess, *fakeRepo)
		want  error
	}{
		{"deleted account", func(a *fakeAccess, _ *fakeRepo) { a.active = false }, ErrUnauthorized},
		{"not a judge of the event", func(a *fakeAccess, _ *fakeRepo) { a.canJudge = false }, ErrUnauthorized},
		{"no such event", func(_ *fakeAccess, r *fakeRepo) { r.stateErr = ErrEventNotFound }, ErrEventNotFound},
		{"scored by marks", func(_ *fakeAccess, r *fakeRepo) { r.mode = core.ScoringModeMarks }, ErrNotPositionMode},
		{"before judging opens", func(_ *fakeAccess, r *fakeRepo) { r.status = core.EventStatusPreparing }, ErrEventNotOpen},
		{"judging closed", func(_ *fakeAccess, r *fakeRepo) { r.status = core.EventStatusClosed }, ErrEventNotOpen},
		{"finalized", func(_ *fakeAccess, r *fakeRepo) { r.status = core.EventStatusFinalized }, ErrLocked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc, repo := writable()
			tt.setup(acc, repo)
			s := NewPlacementService(nil, acc, repo)
			ctx := callerCtx(12, rbac.UserRoleJudge)

			if _, err := s.SetPlacement(ctx, 7, 3, at(1)); !errors.Is(err, tt.want) {
				t.Errorf("SetPlacement: got %v, want %v", err, tt.want)
			}
			if _, err := s.ClearPlacement(ctx, 7, 3); !errors.Is(err, tt.want) {
				t.Errorf("ClearPlacement: got %v, want %v", err, tt.want)
			}
			if len(repo.upserts)+len(repo.deletes) != 0 {
				t.Errorf("wrote despite the refusal: %v %v", repo.upserts, repo.deletes)
			}
		})
	}
}

// Judges only read the sheets of events they judge; admins and coordinators
// read any sheet without the check.
func TestGetEventPlacements(t *testing.T) {
	tests := []struct {
		name      string
		role      rbac.UserRole
		canJudge  bool
		want      error
		wantCheck bool
	}{
		{"assigned judge", rbac.UserRoleJudge, true, nil, true},
		{"unassigned judge", rbac.UserRoleJudge, false, ErrUnauthorized, true},
		{"admin", rbac.UserRoleAdmin, false, nil, false},
		{"coordinator", rbac.UserRoleCoordinator, false, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc, repo := writable()
			acc.canJudge = tt.canJudge
			s := NewPlacementService(nil, acc, repo)

			sheet, err := s.GetEventPlacements(callerCtx(12, tt.role), 7)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if tt.want == nil && len(sheet) != 1 {
				t.Errorf("expected the sheet, got %+v", sheet)
			}
			if checked := len(acc.judged) > 0; checked != tt.wantCheck {
				t.Errorf("judge check made = %v, want %v", checked, tt.wantCheck)
			}
		})
	}
}
