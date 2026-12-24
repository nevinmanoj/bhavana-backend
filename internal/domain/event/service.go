package event

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/user"
	"github.com/nevinmanoj/bhavana-backend/internal/middleware"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

// ResultGenerator is implemented by the result domain's service. Declared here
// (consumer side) so this package never imports domain/result and there is no
// import cycle; app.go wires the concrete implementation in.
type ResultGenerator interface {
	GenerateForEvent(ctx context.Context, tx *sqlx.Tx, eventID int64, consolationPicks []int64) error
}

type EventService interface {
	GetEventByID(ctx context.Context, id int64) (*EventDetails, error)
	GetAllEvents(ctx context.Context, filter EventFilter) ([]Event, error)
	CreateEvent(ctx context.Context, event *EventDetails) error
	UpdateEvent(ctx context.Context, event *EventDetails) error
	// UpdateEventStatus: consolationPicks only matter when finalizing, and are
	// the entries chosen when some tie for the last consolation prizes.
	UpdateEventStatus(ctx context.Context, eventID int64, status core.EventStatus, consolationPicks []int64) error
	DeleteEvent(ctx context.Context, eventID int64) error
}

type eventService struct {
	db              *sqlx.DB
	repo            EventWriteRepository
	userRepo        user.UserReadRepository
	resultGenerator ResultGenerator
}

func NewEventService(db *sqlx.DB, repo EventWriteRepository, userReadRepo user.UserReadRepository, resultGenerator ResultGenerator) EventService {
	return &eventService{db: db, repo: repo, userRepo: userReadRepo, resultGenerator: resultGenerator}
}
func (s *eventService) GetEventByID(ctx context.Context, id int64) (*EventDetails, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("error starting transaction: %w", err)
	}
	defer tx.Rollback()

	event, err := s.repo.GetEventByID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	judges, err := s.repo.GetEventJudges(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	criteria, err := s.repo.GetEventCriteria(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	standings, err := s.repo.GetEventStandings(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	return &EventDetails{
		Event:     *event,
		Judges:    judges,
		Criteria:  criteria,
		Standings: standings,
	}, nil
}
func (s *eventService) GetAllEvents(ctx context.Context, filter EventFilter) ([]Event, error) {
	events, err := s.repo.GetAllEvents(ctx, s.db, filter)
	if err != nil || events == nil || len(events) == 0 {
		return []Event{}, err
	}
	return events, nil
}
func (s *eventService) CreateEvent(ctx context.Context, event *EventDetails) error {
	if event.Event.ScoringMode == "" {
		event.Event.ScoringMode = core.DefaultScoringMode(event.Event.MaxMembers)
	}
	if !event.Event.ScoringMode.IsValid() {
		return ErrInvalidScoringMode
	}
	if !validConsolationGap(event.Event.ConsolationGapPercent) {
		return ErrInvalidConsolationGap
	}
	if len(event.Standings) == 0 {
		return ErrStandingsRequired
	}
	if err := checkDuplicateStandingPositions(event.Standings); err != nil {
		return err
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}
	defer tx.Rollback()

	//create event
	err = s.repo.CreateEvent(ctx, tx, &event.Event)
	if err != nil {
		return err
	}
	//create judges
	if err := s.syncEventJudges(ctx, tx, event); err != nil {
		return err
	}
	//create criteria
	if err := s.syncEventCriterias(ctx, tx, event); err != nil {
		return err
	}
	//create standings
	if err := s.syncEventStandings(ctx, tx, event); err != nil {
		return err
	}

	return tx.Commit()
}
func (s *eventService) UpdateEvent(ctx context.Context, event *EventDetails) error {
	if event.SetTiebreakCount != nil && *event.SetTiebreakCount < 0 {
		return ErrInvalidTiebreakCount
	}
	if event.SetScoringMode != nil && !event.SetScoringMode.IsValid() {
		return ErrInvalidScoringMode
	}
	if event.SetConsolationGap != nil && !validConsolationGap(*event.SetConsolationGap) {
		return ErrInvalidConsolationGap
	}
	if len(event.Standings) == 0 {
		return ErrStandingsRequired
	}
	if err := checkDuplicateStandingPositions(event.Standings); err != nil {
		return err
	}

	existingEvent, err := s.repo.GetEventByID(ctx, s.db, event.Event.ID)
	if err != nil {
		return fmt.Errorf("error fetching event: %w", err)
	}
	//check if finalized
	if existingEvent.Status == core.EventStatusFinalized {
		return ErrEventFinalized
	}
	//status only moves through UpdateEventStatus, which owns the finalize
	//preconditions and the results computation
	if err := checkStatusUnchanged(existingEvent.Status, event.Event.Status); err != nil {
		return err
	}
	//check if we are editing core fields when not in draft status
	if existingEvent.Status != core.EventStatusDraft {
		//checking for core field changes
		if existingEvent.Title != event.Event.Title ||
			existingEvent.Description != event.Event.Description ||
			existingEvent.Category != event.Event.Category ||
			existingEvent.AgeGroup != event.Event.AgeGroup ||
			existingEvent.MinMembers != event.Event.MinMembers ||
			existingEvent.MaxMembers != event.Event.MaxMembers ||
			existingEvent.MaxEntriesPerSchool != event.Event.MaxEntriesPerSchool {
			return ErrEventNotDraft
		}
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return ErrInternal
	}
	defer tx.Rollback()
	event.Event.CreatedAt = existingEvent.CreatedAt
	//the tie-break count is not a core field: it may change until finalized
	event.Event.TiebreakCriteriaCount = existingEvent.TiebreakCriteriaCount
	event.Event.ScoringMode = existingEvent.ScoringMode.Effective()
	event.Event.ConsolationEnabled = existingEvent.ConsolationEnabled
	event.Event.ConsolationGapPercent = existingEvent.ConsolationGapPercent

	//update the core fields
	err = s.repo.UpdateEvent(ctx, tx, &event.Event)
	if err != nil {
		return err
	}

	//tie-break count: nil keeps the stored one
	if event.SetTiebreakCount != nil && *event.SetTiebreakCount != existingEvent.TiebreakCriteriaCount {
		if err := s.repo.UpdateEventTiebreakCount(ctx, tx, event.Event.ID, *event.SetTiebreakCount); err != nil {
			return err
		}
		event.Event.TiebreakCriteriaCount = *event.SetTiebreakCount
	}

	//scoring mode: nil keeps the stored one. It decides what judges enter,
	//so it is fixed once judging can start (P0219 in the DB)
	if event.SetScoringMode != nil && *event.SetScoringMode != event.Event.ScoringMode {
		if !canEditEventSetup(existingEvent.Status) {
			return ErrScoringModeLocked
		}
		if err := s.repo.UpdateEventScoringMode(ctx, tx, event.Event.ID, *event.SetScoringMode); err != nil {
			return err
		}
		event.Event.ScoringMode = *event.SetScoringMode
	}

	//consolation prizes: nil keeps the stored value. Like the tie-break count
	//it may change until finalized; the DB refuses turning it off while
	//entries hold one (P0220)
	if event.SetConsolation != nil && *event.SetConsolation != existingEvent.ConsolationEnabled {
		if err := s.repo.UpdateEventConsolation(ctx, tx, event.Event.ID, *event.SetConsolation); err != nil {
			return err
		}
		event.Event.ConsolationEnabled = *event.SetConsolation
	}
	if event.SetConsolationGap != nil && *event.SetConsolationGap != existingEvent.ConsolationGapPercent {
		if err := s.repo.UpdateEventConsolationGap(ctx, tx, event.Event.ID, *event.SetConsolationGap); err != nil {
			return err
		}
		event.Event.ConsolationGapPercent = *event.SetConsolationGap
	}

	//sync judges
	if err := s.syncEventJudges(ctx, tx, event); err != nil {
		return err
	}
	//sync criteria
	if err := s.syncEventCriterias(ctx, tx, event); err != nil {
		return err
	}
	//sync standings
	if err := s.syncEventStandings(ctx, tx, event); err != nil {
		return err
	}

	return tx.Commit()
}

func validConsolationGap(percent float64) bool {
	return percent >= 0 && percent <= 100
}

// checkStatusUnchanged rejects an edit whose status differs from the stored
// one, rather than silently keeping the stored value, so a client bug or a page
// left open across a status change surfaces instead of hiding.
func checkStatusUnchanged(stored, requested core.EventStatus) error {
	if requested != stored {
		return ErrStatusChangeNotAllowed
	}
	return nil
}

// canEditEventSetup mirrors the frontend's constants/eventStatuses.ts helper
// of the same name, and the DRAFT/PREPARING window that
// check_event_judge_modification, check_event_criteria_modification and
// check_event_standing_modification enforce in the DB. Judges, criteria and
// standings all stay editable through 'preparing' (after registration closes,
// before scoring opens) - unlike the event's own core fields, which are
// draft-only (see the explicit core.EventStatusDraft check in UpdateEvent).
func canEditEventSetup(status core.EventStatus) bool {
	return status == core.EventStatusDraft || status == core.EventStatusPreparing
}

// canAddJudge mirrors check_event_judge_modification in the DB and the
// frontend's constants/eventStatuses.ts helper of the same name: judges can be
// added during setup and while judging is open or closed, but not while
// registration is running or once the event is finalized.
func canAddJudge(status core.EventStatus) bool {
	return canEditEventSetup(status) || status == core.EventStatusOpen || status == core.EventStatusClosed
}

// canFinalize: finalizing is permanent and locks the results, so it stays with
// admins. Coordinators can move an event through every other status.
func canFinalize(role rbac.UserRole) bool {
	return role == rbac.UserRoleAdmin
}

func (s *eventService) UpdateEventStatus(ctx context.Context, eventID int64, status core.EventStatus, consolationPicks []int64) error {
	existingEvent, err := s.repo.GetEventByID(ctx, s.db, eventID)
	if err != nil {
		return fmt.Errorf("error fetching event: %w", err)
	}
	//check if finalized
	if existingEvent.Status == core.EventStatusFinalized {
		return ErrEventFinalized
	}
	//the lifecycle graph itself is enforced by the events BEFORE UPDATE trigger
	//finalizing has extra preconditions and a side effect: computing results
	if status == core.EventStatusFinalized {
		role, _ := ctx.Value(middleware.ContextUserRole).(rbac.UserRole)
		if !canFinalize(role) {
			return ErrFinalizeAdminOnly
		}
		if existingEvent.Status != core.EventStatusClosed {
			return ErrEventNotClosed
		}
		standings, err := s.repo.GetEventStandings(ctx, s.db, eventID)
		if err != nil {
			return err
		}
		if len(standings) == 0 {
			return ErrStandingsRequired
		}
	}

	//opening for judging requires at least one scoring criterion - otherwise
	//there is nothing for a judge to score against. Criteria are only ever
	//added in draft or preparing (check_event_criteria_modification), so this
	//can only go from empty to non-empty during those states; re-checking on
	//every transition into 'open' (including re-opening from closed) is cheap
	//and mirrors the standings check just above rather than trusting the count
	//stayed the same.
	//events scored by positions have nothing to score against: judges pick
	//from the standings, which finalize already requires
	if status == core.EventStatusOpen && existingEvent.ScoringMode.Effective() == core.ScoringModeMarks {
		criteria, err := s.repo.GetEventCriteria(ctx, s.db, eventID)
		if err != nil {
			return err
		}
		if len(criteria) == 0 {
			return ErrCriteriaRequired
		}
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}
	defer tx.Rollback()

	//update the status
	err = s.repo.UpdateEventStatus(ctx, tx, &status, eventID)
	if err != nil {
		return err
	}

	//registration has just ended: draw chest numbers for the whole event in one
	//shot, so no two schools race for the same number during registration
	if existingEvent.Status == core.EventStatusRegistrationClosed && status == core.EventStatusPreparing {
		if _, err := s.repo.AssignChestNumbers(ctx, tx, eventID); err != nil {
			return err
		}
	}

	//compute and persist results once the event reads as finalized in this tx
	if status == core.EventStatusFinalized {
		if err := s.resultGenerator.GenerateForEvent(ctx, tx, eventID, consolationPicks); err != nil {
			return err
		}
	}

	return tx.Commit()
}
func (s *eventService) DeleteEvent(ctx context.Context, eventID int64) error {
	existingEvent, err := s.repo.GetEventByID(ctx, s.db, eventID)
	if err != nil {
		return fmt.Errorf("error fetching event: %w", err)
	}
	if existingEvent.Status == core.EventStatusFinalized {
		return ErrEventFinalized
	}
	//outside the setup window the delete would cascade into judges, criteria
	//and standings, whose triggers refuse it with a misleading "cannot be
	//modified" error - say what is actually wrong instead
	if !canEditEventSetup(existingEvent.Status) {
		return ErrEventNotDeletable
	}
	return s.repo.DeleteEvent(ctx, s.db, eventID)
}

// helper functions
func (s *eventService) syncEventJudges(ctx context.Context, tx *sqlx.Tx, event *EventDetails) error {
	eventID := event.Event.ID
	existing := []EventJudge{}
	var err error
	if eventID != 0 {
		existing, err = s.repo.GetEventJudges(ctx, tx, event.Event.ID)
		if err != nil {
			return err
		}
	}
	requested := event.Judges
	existingMap := make(map[int64]bool)
	for _, j := range existing {
		existingMap[j.UserID] = true
	}

	requestedMap := make(map[int64]bool)
	for _, j := range requested {
		requestedMap[j.UserID] = true
	}

	// delete removed judges
	for _, j := range existing {
		if !requestedMap[j.UserID] {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidJudgeRemoval
			}
			if err := s.repo.DeleteEventJudge(ctx, tx, eventID, j.UserID); err != nil {
				return err
			}
		}
	}

	// insert new judges
	for _, j := range requested {
		if !existingMap[j.UserID] {
			if !canAddJudge(event.Event.Status) {
				return ErrInvalidJudgeAssignment
			}
			// Check if the user exists as a judge
			exists, err := s.userRepo.ExistsAsJudge(ctx, tx, j.UserID)
			if err != nil {
				return ErrInternal
			}
			if !exists {
				return ErrInvalidJudge
			}
			// the repository maps a refusal from check_event_judge_modification
			// to a domain error; pass it on rather than hiding it as internal
			if err := s.repo.CreateEventJudge(ctx, tx, &EventJudge{
				EventID: eventID,
				UserID:  j.UserID,
			}); err != nil {
				return err
			}
		}
	}
	createdJudges, err := s.repo.GetEventJudges(ctx, tx, event.Event.ID)
	if err != nil {
		return ErrInternal
	}
	event.Judges = createdJudges
	return nil
}

func (s *eventService) syncEventCriterias(ctx context.Context, tx *sqlx.Tx, event *EventDetails) error {
	eventID := event.Event.ID
	existing := []EventCriteria{}
	var err error
	if eventID != 0 {
		existing, err = s.repo.GetEventCriteria(ctx, tx, event.Event.ID)
		if err != nil {
			return ErrInternal
		}
	}
	requested := event.Criteria
	existingMap := make(map[int64]EventCriteria)
	for _, c := range existing {
		existingMap[c.ID] = c
	}

	requestedMap := make(map[int64]bool)
	for _, c := range requested {
		if c.ID != 0 {
			requestedMap[c.ID] = true
		}
	}
	criteriaUpdated := false
	// delete removed criterias
	for _, c := range existing {
		if !requestedMap[c.ID] {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidCriteriaDeletion
			}
			if err := s.repo.DeleteEventCriteria(ctx, tx, c.ID); err != nil {
				return ErrInternal
			}
			criteriaUpdated = true
		}
	}
	// add new criterias, and rank every criterion by its place in the
	// request: the request order is the rank (display and tie-break order).
	// Reordering alone is allowed until finalized
	// (check_event_criteria_modification); adding stays setup-only.
	for i, c := range requested {
		order := int64(i + 1)
		stored, exists := existingMap[c.ID]
		if !exists {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidCriteriaAddition
			}
			// insert new criteria
			if err := s.repo.CreateEventCriteria(ctx, tx, &EventCriteria{
				EventID:   eventID,
				Title:     c.Title,
				MaxScore:  c.MaxScore,
				SortOrder: order,
			}); err != nil {
				return ErrInternal
			}
			criteriaUpdated = true
			continue
		}
		if stored.SortOrder != order {
			if err := s.repo.UpdateEventCriteriaOrder(ctx, tx, c.ID, order); err != nil {
				return err
			}
			criteriaUpdated = true
		}
	}

	if criteriaUpdated {
		createdCriteria, err := s.repo.GetEventCriteria(ctx, tx, event.Event.ID)
		if err != nil {
			return ErrInternal
		}
		event.Criteria = createdCriteria
	}

	return nil
}

func (s *eventService) syncEventStandings(ctx context.Context, tx *sqlx.Tx, event *EventDetails) error {
	eventID := event.Event.ID
	existing := []EventStanding{}
	var err error
	if eventID != 0 {
		existing, err = s.repo.GetEventStandings(ctx, tx, eventID)
		if err != nil {
			return ErrInternal
		}
	}
	requested := event.Standings
	existingMap := make(map[int64]EventStanding)
	for _, st := range existing {
		existingMap[st.ID] = st
	}

	requestedMap := make(map[int64]bool)
	for _, st := range requested {
		if st.ID != 0 {
			requestedMap[st.ID] = true
		}
	}

	standingsUpdated := false

	// delete standings removed from the request
	for _, st := range existing {
		if !requestedMap[st.ID] {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidStandingModification
			}
			if err := s.repo.DeleteEventStanding(ctx, tx, st.ID); err != nil {
				return err
			}
			standingsUpdated = true
		}
	}

	// add new standings, and update existing ones whose position/points changed
	for _, st := range requested {
		existingStanding, exists := existingMap[st.ID]
		if !exists {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidStandingModification
			}
			if err := s.repo.CreateEventStanding(ctx, tx, &EventStanding{
				EventID:  eventID,
				Position: st.Position,
				Points:   st.Points,
			}); err != nil {
				return err
			}
			standingsUpdated = true
			continue
		}
		if existingStanding.Position != st.Position || existingStanding.Points != st.Points {
			if !canEditEventSetup(event.Event.Status) {
				return ErrInvalidStandingModification
			}
			if err := s.repo.UpdateEventStanding(ctx, tx, &EventStanding{
				ID:       st.ID,
				EventID:  eventID,
				Position: st.Position,
				Points:   st.Points,
			}); err != nil {
				return err
			}
			standingsUpdated = true
		}
	}

	if standingsUpdated {
		createdStandings, err := s.repo.GetEventStandings(ctx, tx, eventID)
		if err != nil {
			return ErrInternal
		}
		event.Standings = createdStandings
	}

	return nil
}

// checkDuplicateStandingPositions rejects a request containing two standings
// for the same position before it ever reaches the DB's unique constraint.
func checkDuplicateStandingPositions(standings []EventStanding) error {
	seen := make(map[int64]bool)
	for _, st := range standings {
		if seen[st.Position] {
			return ErrDuplicateStandingPosition
		}
		seen[st.Position] = true
	}
	return nil
}
