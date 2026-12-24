package event

import (
	"time"

	core "github.com/nevinmanoj/bhavana-backend/internal/core"
)

type EventDetails struct {
	Event     Event
	Judges    []EventJudge
	Criteria  []EventCriteria
	Standings []EventStanding
	// SetTiebreakCount: on update, the new tie-break count; nil keeps the
	// stored one. Create reads Event.TiebreakCriteriaCount instead.
	SetTiebreakCount *int64
	// SetScoringMode: on update, the new scoring mode; nil keeps the stored
	// one. Create reads Event.ScoringMode instead.
	SetScoringMode *core.ScoringMode
	// SetConsolation: on update, whether the event gives consolation prizes;
	// nil keeps the stored value. Create reads Event.ConsolationEnabled instead.
	SetConsolation *bool
	// SetConsolationGap: on update, the new consolation gap percentage; nil
	// keeps the stored one. Create reads Event.ConsolationGapPercent instead.
	SetConsolationGap *float64
}

type Event struct {
	ID                int64            `db:"id"`
	Title             string           `db:"title"`
	Description       string           `db:"description"`
	MinMembers          int64          `db:"min_members"`
	MaxMembers          int64          `db:"max_members"`
	MaxEntriesPerSchool int64          `db:"max_entries_per_school"`
	Status            core.EventStatus `db:"status"`
	Category          core.Category    `db:"category"`
	AgeGroup          core.AgeGroup    `db:"age_group"`
	// TiebreakCriteriaCount: how many criteria, in SortOrder, break a tie on
	// total score at finalize. 0 = off.
	TiebreakCriteriaCount int64        `db:"tiebreak_criteria_count"`
	// ScoringMode: marks or positions. Read it through Effective(): it is
	// empty when the DB predates the column.
	ScoringMode       core.ScoringMode `db:"scoring_mode"`
	// ConsolationEnabled: consolation prizes bring the winners up to
	// core.PrizeLimit. May change until the event is finalized.
	ConsolationEnabled bool            `db:"consolation_enabled"`
	// ConsolationGapPercent: how far behind the lowest place held an entry may
	// be and still get one, as a percentage of the event's total marks (see
	// core.ConsolationMaxGap). Only used when scored by marks. May change
	// until the event is finalized.
	ConsolationGapPercent float64      `db:"consolation_gap_percent"`
	CreatedAt         time.Time        `db:"created_at"`
}

type EventJudge struct {
	Name    string `db:"name"`
	EventID int64  `db:"event_id"`
	UserID  int64  `db:"user_id"`
	// Deleted: the account was deleted while the event was past setup, so the
	// DB kept them on it (with their scores). Read-only.
	Deleted bool `db:"deleted"`
}

type EventCriteria struct {
	ID        int64     `db:"id"`
	EventID   int64     `db:"event_id"`
	Title     string    `db:"title"`
	MaxScore  float64   `db:"max_score"`
	SortOrder int64     `db:"sort_order"` // rank: display and tie-break order
	CreatedAt time.Time `db:"created_at"`
}

type EventStanding struct {
	ID        int64     `db:"id"`
	EventID   int64     `db:"event_id"`
	Position  int64     `db:"position"`
	Points    float64   `db:"points"`
	CreatedAt time.Time `db:"created_at"`
}
