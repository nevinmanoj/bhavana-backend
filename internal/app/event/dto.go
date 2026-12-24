package event

import (
	core "github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/event"
)

// requests
type CreateEventRequest struct {
	Title               string                `json:"title" validate:"required"`
	Description         string                `json:"description"`
	MinMembers          int64                 `json:"min_members" validate:"required"`
	MaxMembers          int64                 `json:"max_members" validate:"required"`
	MaxEntriesPerSchool int64                 `json:"max_entries_per_school" validate:"required"`
	Status              core.EventStatus      `json:"status" validate:"required,event_status"`
	Category          core.Category           `json:"category" validate:"required,event_category"`
	AgeGroup          core.AgeGroup           `json:"age_group" validate:"required,age_group"`
	// How many criteria, in request order, break a tie on total. Create:
	// nil = 1. Update: nil keeps the stored count; may change until finalized.
	TiebreakCriteriaCount *int64          `json:"tiebreak_criteria_count" validate:"omitempty,gte=0"`
	// marks or positions. Create: nil = positions for solo events, marks for
	// group events. Update: nil keeps the stored mode; may change only in
	// draft or preparing.
	ScoringMode       *core.ScoringMode       `json:"scoring_mode" validate:"omitempty,scoring_mode"`
	// Give consolation prizes. Create: nil = no. Update: nil keeps the stored
	// value; may change until finalized.
	ConsolationEnabled *bool                  `json:"consolation_enabled"`
	// How far behind the lowest place held an entry may be and still get one,
	// as a percentage (0 to 100) of the event's total marks. Only used when
	// scored by marks. Create: nil = 5. Update: nil keeps the stored value;
	// may change until finalized.
	ConsolationGapPercent *float64            `json:"consolation_gap_percent"`
	Judges            []EventJudgeRequest     `json:"judges"`
	Criteria          []EventCriteriaRequest  `json:"criteria"`
	Standings         []EventStandingRequest  `json:"standings" validate:"required,min=1,dive"`
}
type UpdateEventRequest struct {
	ID int64 `json:"id" validate:"required"`
	CreateEventRequest
}
type UpdatEventStatusRequest struct {
	ID     int64            `json:"id" validate:"required"`
	Status core.EventStatus `json:"status" validate:"required,event_status"`
	// Finalizing only: who gets the last consolation prizes when entries tie
	// for them (see consolation.tied in the finalize readiness). [] = none of
	// them; leave it out when no entries tie.
	ConsolationEntryIDs []int64 `json:"consolation_entry_ids"`
}

type EventJudgeRequest struct {
	UserId int64 `json:"user_id" validate:"required"`
}
type EventCriteriaRequest struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title" validate:"required"`
	MaxScore float64 `json:"max_score" validate:"required"`
}
type EventStandingRequest struct {
	ID       int64   `json:"id"`
	Position int64   `json:"position" validate:"required,gte=1"`
	Points   float64 `json:"points" validate:"gte=0"`
}

// responses
type EventResponse struct {
	ID                  int64            `json:"id"`
	Title               string           `json:"title"`
	Description         string           `json:"description"`
	MinMembers          int64            `json:"min_members"`
	MaxMembers          int64            `json:"max_members"`
	MaxEntriesPerSchool int64            `json:"max_entries_per_school"`
	Status              core.EventStatus `json:"status"`
	Category            core.Category    `json:"category"`
	AgeGroup            core.AgeGroup    `json:"age_group"`
	TiebreakCriteriaCount int64          `json:"tiebreak_criteria_count"`
	ScoringMode         core.ScoringMode `json:"scoring_mode"`
	ConsolationEnabled  bool             `json:"consolation_enabled"`
	ConsolationGapPercent float64        `json:"consolation_gap_percent"`
	CreatedAt           string           `json:"created_at"`
}
type EventDetailsResponse struct {
	EventResponse
	Judges    []EventJudgeResponse    `json:"judges"`
	Criteria  []EventCriteriaResponse `json:"criteria"`
	Standings []EventStandingResponse `json:"standings"`
}
type EventJudgeResponse struct {
	Name    string `json:"name"`
	UserId  int64  `json:"user_id"`
	Deleted bool   `json:"deleted"`
}
type EventCriteriaResponse struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	MaxScore  float64 `json:"max_score"`
	SortOrder int64   `json:"sort_order"`
}
type EventStandingResponse struct {
	ID       int64   `json:"id"`
	Position int64   `json:"position"`
	Points   float64 `json:"points"`
}

func ToEventDetailsResponse(details *event.EventDetails) EventDetailsResponse {
	judges := make([]EventJudgeResponse, len(details.Judges))
	for i, judge := range details.Judges {
		judges[i] = EventJudgeResponse{
			Name:    judge.Name,
			UserId:  judge.UserID,
			Deleted: judge.Deleted,
		}
	}
	criteria := make([]EventCriteriaResponse, len(details.Criteria))
	for i, c := range details.Criteria {
		criteria[i] = EventCriteriaResponse{
			ID:        c.ID,
			Title:     c.Title,
			MaxScore:  c.MaxScore,
			SortOrder: c.SortOrder,
		}
	}
	standings := make([]EventStandingResponse, len(details.Standings))
	for i, st := range details.Standings {
		standings[i] = EventStandingResponse{
			ID:       st.ID,
			Position: st.Position,
			Points:   st.Points,
		}
	}
	return EventDetailsResponse{
		EventResponse: ToEventResponse(&details.Event),
		Judges:        judges,
		Criteria:      criteria,
		Standings:     standings,
	}
}

func ToEventResponse(e *event.Event) EventResponse {
	return EventResponse{
		ID:                  e.ID,
		Title:               e.Title,
		Description:         e.Description,
		MinMembers:          e.MinMembers,
		MaxMembers:          e.MaxMembers,
		MaxEntriesPerSchool: e.MaxEntriesPerSchool,
		Status:              e.Status,
		Category:            e.Category,
		AgeGroup:            e.AgeGroup,
		TiebreakCriteriaCount: e.TiebreakCriteriaCount,
		ScoringMode:         e.ScoringMode.Effective(),
		ConsolationEnabled:  e.ConsolationEnabled,
		ConsolationGapPercent: e.ConsolationGapPercent,
		CreatedAt:           e.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
