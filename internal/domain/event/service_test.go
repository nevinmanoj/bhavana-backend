package event

import (
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

// PUT /events/{id} must never move an event's status: finalizing that way would
// skip the preconditions and the results computation in UpdateEventStatus.
func TestCheckStatusUnchanged(t *testing.T) {
	tests := []struct {
		name      string
		stored    core.EventStatus
		requested core.EventStatus
		wantErr   error
	}{
		{"same status in draft", core.EventStatusDraft, core.EventStatusDraft, nil},
		{"same status in preparing", core.EventStatusPreparing, core.EventStatusPreparing, nil},
		{"finalize from closed", core.EventStatusClosed, core.EventStatusFinalized, ErrStatusChangeNotAllowed},
		{"forward move", core.EventStatusDraft, core.EventStatusRegistrationOpen, ErrStatusChangeNotAllowed},
		{"back to draft", core.EventStatusOpen, core.EventStatusDraft, ErrStatusChangeNotAllowed},
		{"reopen from closed", core.EventStatusClosed, core.EventStatusOpen, ErrStatusChangeNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkStatusUnchanged(tt.stored, tt.requested); got != tt.wantErr {
				t.Errorf("checkStatusUnchanged(%s, %s) = %v, want %v", tt.stored, tt.requested, got, tt.wantErr)
			}
		})
	}
}

// canEditEventSetup gates judge removal, and criteria/standings add-edit-delete,
// in syncEventJudges/syncEventCriterias/syncEventStandings. It must mirror the
// DRAFT/PREPARING window that check_event_judge_modification,
// check_event_criteria_modification and check_event_standing_modification
// enforce in the DB - and the frontend's constants/eventStatuses.ts helper of
// the same name.
func TestCanEditEventSetup(t *testing.T) {
	tests := []struct {
		status core.EventStatus
		want   bool
	}{
		{core.EventStatusDraft, true},
		{core.EventStatusPreparing, true},
		{core.EventStatusRegistrationOpen, false},
		{core.EventStatusRegistrationClosed, false},
		{core.EventStatusOpen, false},
		{core.EventStatusClosed, false},
		{core.EventStatusFinalized, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if got := canEditEventSetup(tt.status); got != tt.want {
				t.Errorf("canEditEventSetup(%s) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

// canAddJudge must mirror check_event_judge_modification (P0205): judges can
// be added in draft, preparing, open and closed, and not while registration
// runs or once finalized.
func TestCanAddJudge(t *testing.T) {
	tests := []struct {
		status core.EventStatus
		want   bool
	}{
		{core.EventStatusDraft, true},
		{core.EventStatusRegistrationOpen, false},
		{core.EventStatusRegistrationClosed, false},
		{core.EventStatusPreparing, true},
		{core.EventStatusOpen, true},
		{core.EventStatusClosed, true},
		{core.EventStatusFinalized, false},
	}
	for _, tt := range tests {
		if got := canAddJudge(tt.status); got != tt.want {
			t.Errorf("canAddJudge(%s) = %v, want %v", tt.status, got, tt.want)
		}
	}
}

// Finalizing is permanent, so only admins may; coordinators run every other
// status change.
func TestCanFinalize(t *testing.T) {
	tests := []struct {
		role rbac.UserRole
		want bool
	}{
		{rbac.UserRoleAdmin, true},
		{rbac.UserRoleCoordinator, false},
		{rbac.UserRoleSchoolAdmin, false},
		{rbac.UserRoleJudge, false},
	}
	for _, tt := range tests {
		if got := canFinalize(tt.role); got != tt.want {
			t.Errorf("canFinalize(%s) = %v, want %v", tt.role, got, tt.want)
		}
	}
}

// A negative tie-break count is refused before anything is read or written.
func TestUpdateEvent_NegativeTiebreakCount(t *testing.T) {
	s := &eventService{}
	count := int64(-1)
	if err := s.UpdateEvent(t.Context(), &EventDetails{SetTiebreakCount: &count}); err != ErrInvalidTiebreakCount {
		t.Fatalf("got %v, want ErrInvalidTiebreakCount", err)
	}
}

// A new event without a scoring mode gets one from its member count. Checked
// through CreateEvent's own validation, which runs before anything touches
// the DB: with no standings it stops at ErrStandingsRequired.
func TestCreateEvent_DefaultsScoringMode(t *testing.T) {
	tests := []struct {
		maxMembers int64
		want       core.ScoringMode
	}{
		{1, core.ScoringModePositions},
		{4, core.ScoringModeMarks},
	}
	for _, tt := range tests {
		s := &eventService{}
		details := &EventDetails{Event: Event{MaxMembers: tt.maxMembers}}
		if err := s.CreateEvent(t.Context(), details); err != ErrStandingsRequired {
			t.Fatalf("got %v, want ErrStandingsRequired", err)
		}
		if details.Event.ScoringMode != tt.want {
			t.Errorf("max %d members: mode %q, want %q", tt.maxMembers, details.Event.ScoringMode, tt.want)
		}
	}
}

func TestInvalidScoringModeRefused(t *testing.T) {
	s := &eventService{}
	bad := core.ScoringMode("ranks")
	if err := s.CreateEvent(t.Context(), &EventDetails{Event: Event{ScoringMode: bad}}); err != ErrInvalidScoringMode {
		t.Errorf("CreateEvent: got %v, want ErrInvalidScoringMode", err)
	}
	if err := s.UpdateEvent(t.Context(), &EventDetails{SetScoringMode: &bad}); err != ErrInvalidScoringMode {
		t.Errorf("UpdateEvent: got %v, want ErrInvalidScoringMode", err)
	}
}
