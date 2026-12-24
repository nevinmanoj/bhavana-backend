package placement

import (
	"time"
)

// Placement is one entry's position on the shared positions sheet of an
// event scored by positions (events.scoring_mode = 'positions'). An entry
// holds at most one position; several entries may share one.
type Placement struct {
	ID          int64  `db:"id" json:"id"`
	EventID     int64  `db:"event_id" json:"event_id"`
	EntryID     int64  `db:"entry_id" json:"entry_id"`
	ChestNumber *int64 `db:"chest_number" json:"chest_number"`
	// Position: nil = a consolation prize.
	Position *int64 `db:"position" json:"position"`
	// RecordedBy: who made the last change. NULL once that account is gone.
	RecordedBy     *int64    `db:"recorded_by" json:"recorded_by"`
	RecordedByName *string   `db:"recorded_by_name" json:"recorded_by_name"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}
