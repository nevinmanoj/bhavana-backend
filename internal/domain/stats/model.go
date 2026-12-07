package stats

import (
	"errors"

	"github.com/nevinmanoj/bhavana-backend/internal/core"
)

var (
	ErrInternal = errors.New("internal error")
	// ErrNotPublic: the public statistics switch in Settings is off.
	ErrNotPublic = errors.New("statistics are not public")
)

// Event is one column of the statistics table: any event past draft.
type Event struct {
	ID       int64         `db:"id" json:"id"`
	Title    string        `db:"title" json:"title"`
	Category core.Category `db:"category" json:"category"`
	AgeGroup core.AgeGroup `db:"age_group" json:"age_group"`
}

// SchoolRow is one accepted school's numbers as the repository reads them:
// students actually registered per category, and the headcounts the school
// gave on its registration form. Never returned to the client.
type SchoolRow struct {
	ID         int64  `db:"id"`
	Name       string `db:"name"`
	StudentsPC int64  `db:"students_pc"`
	StudentsMC int64  `db:"students_mc"`
	StudentsHI int64  `db:"students_hi"`
	// StudentsInEvents are the registered students in at least one entry of
	// an event past draft, each counted once.
	StudentsInEvents int64 `db:"students_in_events"`
	ParticipantsPC   int64 `db:"participants_pc"`
	ParticipantsMC   int64 `db:"participants_mc"`
	ParticipantsHI   int64 `db:"participants_hi"`
	NonParticipants  int64 `db:"non_participants"`
	TotalStaff       int64 `db:"total_staff"`
	TotalParents     int64 `db:"total_parents"`
}

// MemberCount is how many students one school has entered in one event: the
// participants of an individual event, or the members of all its teams in a
// group event (never the number of teams).
type MemberCount struct {
	SchoolID int64 `db:"school_id"`
	EventID  int64 `db:"event_id"`
	Members  int64 `db:"members"`
}

type CategoryCounts struct {
	PC int64 `json:"pc"`
	MC int64 `json:"mc"`
	HI int64 `json:"hi"`
}

// School is one row of the statistics table.
type School struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Students are the students registered in the app, by category.
	Students CategoryCounts `json:"students"`
	// StudentsInEvents are the students entered in at least one event, each
	// counted once however many events they are in.
	StudentsInEvents int64 `json:"students_in_events"`
	// Initial are the headcounts from the school's registration form.
	Initial         CategoryCounts `json:"initial"`
	NonParticipants int64          `json:"non_participants"`
	TotalStaff      int64          `json:"total_staff"`
	TotalParents    int64          `json:"total_parents"`
	// EventMembers maps an event id to the students entered in it. Events the
	// school has no one in are left out.
	EventMembers map[int64]int64 `json:"event_members"`
}

// Stats is the whole table: events in column order, schools A-Z.
type Stats struct {
	Events  []Event  `json:"events"`
	Schools []School `json:"schools"`
}
