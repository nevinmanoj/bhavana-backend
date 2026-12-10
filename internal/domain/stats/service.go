package stats

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
)

type StatsService interface {
	// GetStats is the admin view, available whatever the public switch says.
	GetStats(ctx context.Context) (*Stats, error)
	// GetPublicStats is the same table for anyone, refused with ErrNotPublic
	// while the public statistics switch is off.
	GetPublicStats(ctx context.Context) (*Stats, error)
}

type statsService struct {
	db       *sqlx.DB
	repo     StatsReadRepository
	settings SettingsReader
}

func NewStatsService(db *sqlx.DB, repo StatsReadRepository, settings SettingsReader) StatsService {
	return &statsService{db: db, repo: repo, settings: settings}
}

func (s *statsService) GetPublicStats(ctx context.Context) (*Stats, error) {
	settings, err := s.settings.GetSettings(ctx, s.db)
	if err != nil {
		return nil, ErrInternal
	}
	if !settings.StatsPublic {
		return nil, ErrNotPublic
	}
	return s.GetStats(ctx)
}

func (s *statsService) GetStats(ctx context.Context) (*Stats, error) {
	events, err := s.repo.GetEvents(ctx, s.db)
	if err != nil {
		return nil, err
	}
	schools, err := s.repo.GetSchools(ctx, s.db)
	if err != nil {
		return nil, err
	}
	schools = withoutHidden(schools)
	counts, err := s.repo.GetMemberCounts(ctx, s.db)
	if err != nil {
		return nil, err
	}
	var artsEvents []int64
	for _, e := range events {
		if a := ActivityOf(e.Title); a == ActivityPainting || a == ActivityDrawing {
			artsEvents = append(artsEvents, e.ID)
		}
	}
	arts, err := s.repo.GetStudentCounts(ctx, s.db, artsEvents)
	if err != nil {
		return nil, err
	}
	stats := Assemble(events, schools, counts, arts)
	return &stats, nil
}

// hiddenSchoolIDs are the live database's development schools, used to try the
// site out. They are left out of the statistics (page, Excel export and totals
// alike); everywhere else they are ordinary schools.
var hiddenSchoolIDs = map[int64]bool{69: true, 70: true}

func withoutHidden(schools []SchoolRow) []SchoolRow {
	return slices.DeleteFunc(schools, func(sc SchoolRow) bool { return hiddenSchoolIDs[sc.ID] })
}

// Column order: categories as the PC / MC / HI count columns read, then
// Common; inside one, Jr events before Sr before those open to both ages.
var (
	categoryOrder = map[core.Category]int{core.CategoryPC: 0, core.CategoryMC: 1, core.CategoryHI: 2, core.CategoryCommon: 3}
	ageGroupOrder = map[core.AgeGroup]int{core.AgeGroupJunior: 0, core.AgeGroupSenior: 1, core.AgeGroupBoth: 2}
)

// rank places a value the order doesn't know after every value it does.
func rank[K comparable](order map[K]int, k K) int {
	if r, ok := order[k]; ok {
		return r
	}
	return len(order)
}

// OrderEvents sorts events into column order: by category, then age group,
// then title (ignoring case), then id so equal titles keep a fixed order.
func OrderEvents(events []Event) []Event {
	out := slices.Clone(events)
	slices.SortFunc(out, func(a, b Event) int {
		return cmp.Or(
			cmp.Compare(rank(categoryOrder, a.Category), rank(categoryOrder, b.Category)),
			cmp.Compare(rank(ageGroupOrder, a.AgeGroup), rank(ageGroupOrder, b.AgeGroup)),
			strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return out
}

// activityWords are the words that give an event's activity away in its title.
// Events have no field for it. Titles lock once an event leaves draft, so a
// listed event can't drift out of its group.
var activityWords = []struct {
	word     string
	activity Activity
}{
	{"painting", ActivityPainting},
	{"drawing", ActivityDrawing},
	{"dance", ActivityDance},
	{"song", ActivitySong},
	{"ramp", ActivityRampWalk},
}

// ActivityOf reads an event's activity from its title, ignoring case. Empty if
// the title names none.
func ActivityOf(title string) Activity {
	title = strings.ToLower(title)
	for _, w := range activityWords {
		if strings.Contains(title, w.word) {
			return w.activity
		}
	}
	return ""
}

// Assemble builds the table. arts are the schools' students in painting or
// drawing. Counts for an event that isn't a column (a draft) or a school that
// isn't a row (one still in review) are dropped, and so are zero counts, which
// the client shows as 0 anyway.
func Assemble(events []Event, schools []SchoolRow, counts []MemberCount, arts []StudentCount) Stats {
	ordered := OrderEvents(events)
	if ordered == nil {
		ordered = []Event{}
	}
	activityOf := make(map[int64]Activity, len(ordered)) // every column is in it
	for i := range ordered {
		ordered[i].Activity = ActivityOf(ordered[i].Title)
		activityOf[ordered[i].ID] = ordered[i].Activity
	}

	rows := make([]School, len(schools))
	rowOf := make(map[int64]int, len(schools))
	for i, sc := range schools {
		rows[i] = School{
			ID:               sc.ID,
			Name:             sc.Name,
			Students:         CategoryCounts{PC: sc.StudentsPC, MC: sc.StudentsMC, HI: sc.StudentsHI},
			StudentsInEvents: sc.InEventsPC + sc.InEventsMC + sc.InEventsHI,
			InEvents:         CategoryCounts{PC: sc.InEventsPC, MC: sc.InEventsMC, HI: sc.InEventsHI},
			Initial:          CategoryCounts{PC: sc.ParticipantsPC, MC: sc.ParticipantsMC, HI: sc.ParticipantsHI},
			NonParticipants:  sc.NonParticipants,
			TotalStaff:       sc.TotalStaff,
			TotalParents:     sc.TotalParents,
			EventMembers:     map[int64]int64{},
			EventEntries:     map[int64]int64{},
		}
		rowOf[sc.ID] = i
	}

	for _, c := range counts {
		i, isRow := rowOf[c.SchoolID]
		activity, isColumn := activityOf[c.EventID]
		if !isRow || !isColumn || c.Members == 0 {
			continue
		}
		rows[i].EventMembers[c.EventID] = c.Members
		rows[i].EventEntries[c.EventID] = c.Entries
		if activity == ActivityDance || activity == ActivityRampWalk {
			rows[i].GreenRooms = 1
		}
	}

	for _, a := range arts {
		if i, isRow := rowOf[a.SchoolID]; isRow {
			rows[i].ArtsStudents = a.Students
		}
	}

	return Stats{Events: ordered, Schools: rows}
}
