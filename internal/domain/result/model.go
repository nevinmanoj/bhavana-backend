package result

import (
	"time"

	"github.com/nevinmanoj/bhavana-backend/internal/core"
)

// Result is a single persisted row of the immutable results snapshot,
// written once per entry when an event is finalized.
type Result struct {
	ID         int64     `db:"id"`
	EventID    int64     `db:"event_id"`
	EntryID    int64     `db:"entry_id"`
	SchoolID   int64     `db:"school_id"`
	Position   *int64    `db:"position"` // NULL = unscored, excluded from ranking
	Points     *float64  `db:"points"`   // NULL = unscored, or no mapping for this position
	TotalScore float64   `db:"total_score"`
	// TiebreakCriterion: title of the criterion that separated this entry from
	// a neighbour with the same total. NULL = no tie on total, or shared position.
	TiebreakCriterion *string   `db:"tiebreak_criterion"`
	// IsConsolation: won a consolation prize, which carries no points.
	IsConsolation     bool      `db:"is_consolation"`
	CreatedAt         time.Time `db:"created_at"`
}

// EntryTotal is an entry's aggregate score for an event, the input to Rank.
// HasScores distinguishes "never scored" (excluded from ranking) from a
// legitimate total of 0.00 (every judge scored it 0, which IS ranked).
type EntryTotal struct {
	EntryID     int64   `db:"entry_id"`
	SchoolID    int64   `db:"school_id"`
	SchoolName  string  `db:"school_name"`
	ChestNumber *int64  `db:"chest_number"`
	TotalScore  float64 `db:"total_score"`
	HasScores   bool    `db:"has_scores"`
}

// Placements is the positions sheet of an event scored by positions.
type Placements struct {
	Positions    map[int64]int64 // entryID -> position
	Consolations map[int64]bool  // entries given a consolation prize
}

// TiebreakCriterion is one criterion used to break a tie on total.
type TiebreakCriterion struct {
	ID    int64  `db:"id"`
	Title string `db:"title"`
}

// TiebreakConfig is the input Rank breaks ties with: the criteria to compare,
// in rank order (already cut to the event's tie-break count), and each
// entry's average score per criterion (entryID -> criteriaID -> average).
// The zero value turns the tie-break off.
type TiebreakConfig struct {
	Criteria []TiebreakCriterion
	Averages map[int64]map[int64]float64
}

// response / aggregate models

// EventResult is one row of a finalized event's results, joined with entry
// and school identity for display. Returned directly as the HTTP response
// body (same convention as score.EventScoresDetailed), hence the json tags
// alongside the db tags used to scan the join.
type EventResult struct {
	EntryID     int64    `db:"entry_id" json:"entry_id"`
	ChestNumber *int64   `db:"chest_number" json:"chest_number"`
	SchoolID    int64    `db:"school_id" json:"school_id"`
	SchoolName  string   `db:"school_name" json:"school_name"`
	TotalScore  float64  `db:"total_score" json:"total_score"`
	Position    *int64   `db:"position" json:"position"`
	Points      *float64 `db:"points" json:"points"`
	TiebreakCriterion *string `db:"tiebreak_criterion" json:"tiebreak_criterion"`
	IsConsolation bool   `db:"is_consolation" json:"is_consolation"`
}

// LeaderboardRow is one entry's mapped result joined with its school and
// event identity, the raw material the service groups into per-school rows.
type LeaderboardRow struct {
	SchoolID      int64   `db:"school_id"`
	SchoolName    string  `db:"school_name"`
	SchoolAddress string  `db:"school_address"`
	EventID       int64   `db:"event_id"`
	EventName     string  `db:"event_name"`
	EntryID       int64   `db:"entry_id"`
	ChestNumber   *int64  `db:"chest_number"`
	Position      int64   `db:"position"`
	Points        float64 `db:"points"`
}

// LeaderboardEventBreakdown is one entry's placing within one event, nested
// under its school in the leaderboard response.
type LeaderboardEventBreakdown struct {
	EventID     int64   `json:"event_id"`
	EventName   string  `json:"event_name"`
	EntryID     int64   `json:"entry_id"`
	ChestNumber *int64  `json:"chest_number"`
	Position    int64   `json:"position"`
	Points      float64 `json:"points"`
}

// LeaderboardSchoolScore is one school's row on the leaderboard: its total
// points across every event it placed in, and the per-entry breakdown.
type LeaderboardSchoolScore struct {
	SchoolID        int64                       `json:"school_id"`
	SchoolName      string                      `json:"school_name"`
	SchoolAddress   string                      `json:"school_address"`
	TotalPoints     float64                     `json:"total_points"`
	EventCount      int64                       `json:"event_count"`
	EventBreakdowns []LeaderboardEventBreakdown `json:"event_breakdowns"`
}

// UnscoredEntry is an entry with zero score rows for the event, used by the
// finalize-readiness check.
type UnscoredEntry struct {
	EntryID     int64  `db:"entry_id" json:"entry_id"`
	ChestNumber *int64 `db:"chest_number" json:"chest_number"`
	SchoolName  string `db:"school_name" json:"school_name"`
}

// JudgeGap is a judge assigned to the event who has not yet scored every
// entry x criteria combination.
type JudgeGap struct {
	UserID  int64  `db:"id" json:"user_id"`
	Name    string `db:"name" json:"name"`
	Missing int64  `db:"missing" json:"missing"`
}

// ConsolationConfig is an event's consolation prize settings.
type ConsolationConfig struct {
	Enabled bool `db:"enabled"`
	// GapPercent and TotalMarks give MaxGap. They mean nothing for an event
	// scored by positions.
	GapPercent float64 `db:"gap_percent"`
	TotalMarks float64 `db:"total_marks"`
}

// MaxGap is how many marks behind the lowest place held an entry may be.
func (c ConsolationConfig) MaxGap() float64 {
	return core.ConsolationMaxGap(c.TotalMarks, c.GapPercent)
}

// ConsolationGap is how far behind the lowest place held an entry may be and
// still get a consolation prize: the event's percentage, and what that is in
// marks.
type ConsolationGap struct {
	Percent float64 `json:"percent"`
	Marks   float64 `json:"marks"`
}

// ConsolationEntry identifies an entry in ConsolationReadiness.
type ConsolationEntry struct {
	EntryID     int64  `json:"entry_id"`
	ChestNumber *int64 `json:"chest_number"`
	SchoolName  string `json:"school_name"`
}

// ConsolationReadiness is who will get a consolation prize if the event is
// finalized now. Pick > 0 means Tied entries compete for the last Pick prizes
// and the finalize request must say who gets one: any of them, all or none. It
// is always 0 for an event scored by positions, where the judges choose on the
// sheet.
type ConsolationReadiness struct {
	Slots   int                `json:"slots"`
	Winners []ConsolationEntry `json:"winners"`
	Tied    []ConsolationEntry `json:"tied"`
	Pick    int                `json:"pick"`
	// Gap: nil for an event scored by positions, which has no marks.
	Gap *ConsolationGap `json:"gap"`
}

// FinalizeReadiness summarises whether an event is ready to finalize. It is
// advisory only — the service never blocks finalize on judging gaps, only
// on HasStandings being false (enforced by the event service, not here).
//
// For an event scored by positions, UnscoredEntries and JudgeGaps are always
// empty (judges fill one shared sheet, and most entries are never placed);
// PlacedCount and EmptyPositions describe the sheet instead.
type FinalizeReadiness struct {
	ScoringMode     core.ScoringMode `json:"scoring_mode"`
	TotalEntries    int64            `json:"total_entries"`
	UnscoredEntries []UnscoredEntry  `json:"unscored_entries"`
	JudgeGaps       []JudgeGap       `json:"judge_gaps"`
	HasStandings    bool             `json:"has_standings"`
	// PlacedCount: entries the judges have given a position (positions mode).
	// Consolation prizes are not counted.
	PlacedCount int64 `json:"placed_count"`
	// EmptyPositions: positions in the points list that nobody holds yet,
	// ascending (positions mode).
	EmptyPositions []int64 `json:"empty_positions"`
	// Consolation: nil when the event gives no consolation prizes.
	Consolation *ConsolationReadiness `json:"consolation"`
}
