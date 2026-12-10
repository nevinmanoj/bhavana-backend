package stats

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
)

func TestOrderEvents(t *testing.T) {
	events := []Event{
		{ID: 1, Title: "Ramp Walk", Category: core.CategoryCommon, AgeGroup: core.AgeGroupBoth},
		{ID: 2, Title: "Painting HI Sr", Category: core.CategoryHI, AgeGroup: core.AgeGroupSenior},
		{ID: 3, Title: "Group Song MC", Category: core.CategoryMC, AgeGroup: core.AgeGroupBoth},
		{ID: 4, Title: "Pencil Drawing MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior},
		{ID: 5, Title: "painting MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior},
		{ID: 6, Title: "Group Dance PC Sr", Category: core.CategoryPC, AgeGroup: core.AgeGroupSenior},
		{ID: 7, Title: "Group Dance PC Jr", Category: core.CategoryPC, AgeGroup: core.AgeGroupJunior},
		{ID: 8, Title: "Group Dance MC Sr", Category: core.CategoryMC, AgeGroup: core.AgeGroupSenior},
		// Same title twice: the lower id comes first.
		{ID: 10, Title: "Group Dance MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior},
		{ID: 9, Title: "Group Dance MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior},
	}
	var got []int64
	for _, e := range OrderEvents(events) {
		got = append(got, e.ID)
	}
	// PC (Jr, Sr), MC (Jr A-Z ignoring case, Sr, both ages), HI, Common.
	want := []int64{7, 6, 9, 10, 5, 4, 8, 3, 2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if events[0].ID != 1 {
		t.Errorf("OrderEvents reordered its input")
	}
}

func TestAssemble(t *testing.T) {
	events := []Event{
		{ID: 20, Title: "Painting MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior},
		{ID: 10, Title: "Group Dance PC Jr", Category: core.CategoryPC, AgeGroup: core.AgeGroupJunior, IsGroup: true},
	}
	schools := []SchoolRow{{
		ID: 1, Name: "Alphons Sadhan",
		StudentsPC: 3, StudentsMC: 18, StudentsHI: 0, InEventsPC: 5, InEventsMC: 2,
		ParticipantsPC: 4, ParticipantsMC: 20, ParticipantsHI: 1,
		NonParticipants: 5, TotalStaff: 6, TotalParents: 7,
	}, {
		ID: 2, Name: "Buds Special School",
	}}
	counts := []MemberCount{
		{SchoolID: 1, EventID: 10, Members: 6, Entries: 1},
		{SchoolID: 1, EventID: 20, Members: 2, Entries: 2},
		{SchoolID: 1, EventID: 99, Members: 4, Entries: 1}, // draft event: not a column
		{SchoolID: 3, EventID: 10, Members: 8, Entries: 1}, // school in review: not a row
		{SchoolID: 2, EventID: 20, Members: 0},
	}
	arts := []StudentCount{
		{SchoolID: 1, Students: 2},
		{SchoolID: 3, Students: 5}, // school in review: not a row
	}

	got := Assemble(events, schools, counts, arts)
	want := Stats{
		Events: []Event{
			{ID: 10, Title: "Group Dance PC Jr", Category: core.CategoryPC, AgeGroup: core.AgeGroupJunior, IsGroup: true, Activity: ActivityDance},
			{ID: 20, Title: "Painting MC Jr", Category: core.CategoryMC, AgeGroup: core.AgeGroupJunior, Activity: ActivityPainting},
		},
		Schools: []School{{
			ID: 1, Name: "Alphons Sadhan",
			Students:         CategoryCounts{PC: 3, MC: 18, HI: 0},
			StudentsInEvents: 7,
			InEvents:         CategoryCounts{PC: 5, MC: 2, HI: 0},
			ArtsStudents:     2,
			GreenRooms:       1,
			Initial:          CategoryCounts{PC: 4, MC: 20, HI: 1},
			NonParticipants:  5, TotalStaff: 6, TotalParents: 7,
			EventMembers: map[int64]int64{10: 6, 20: 2},
			EventEntries: map[int64]int64{10: 1, 20: 2},
		}, {
			ID: 2, Name: "Buds Special School",
			EventMembers: map[int64]int64{},
			EventEntries: map[int64]int64{},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestActivityOf(t *testing.T) {
	tests := map[string]Activity{
		"Painting":       ActivityPainting,
		"Pencil Drawing": ActivityDrawing,
		"Group Dance":    ActivityDance,
		"GROUP SONG MC":  ActivitySong,
		"Ramp Walk":      ActivityRampWalk,
		"Elocution":      "",
	}
	for title, want := range tests {
		if got := ActivityOf(title); got != want {
			t.Errorf("ActivityOf(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestAssembleGreenRooms(t *testing.T) {
	events := []Event{
		{ID: 1, Title: "Group Dance"}, {ID: 2, Title: "Ramp Walk"}, {ID: 3, Title: "Group Song"}, {ID: 4, Title: "Painting"},
	}
	tests := []struct {
		name   string
		events []int64 // the school's events
		want   int64
	}{
		{"dance", []int64{1}, 1},
		{"ramp walk", []int64{2}, 1},
		{"one room for both", []int64{1, 2}, 1},
		{"not for a song or painting", []int64{3, 4}, 0},
		{"in nothing", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var counts []MemberCount
			for _, id := range tt.events {
				counts = append(counts, MemberCount{SchoolID: 1, EventID: id, Members: 4, Entries: 1})
			}
			got := Assemble(events, []SchoolRow{{ID: 1}}, counts, nil)
			if got.Schools[0].GreenRooms != tt.want {
				t.Errorf("got %d, want %d", got.Schools[0].GreenRooms, tt.want)
			}
		})
	}
}

func TestAssembleEmptyIsNotNull(t *testing.T) {
	got := Assemble(nil, nil, nil, nil)
	if got.Events == nil || got.Schools == nil {
		t.Errorf("got %+v, want empty, non-nil slices so the JSON has [] not null", got)
	}
}

type stubRepo struct{}

func (stubRepo) GetEvents(context.Context, sqlx.ExtContext) ([]Event, error) {
	return []Event{{ID: 1, Title: "Ramp Walk", Category: core.CategoryCommon, AgeGroup: core.AgeGroupBoth}}, nil
}
func (stubRepo) GetSchools(context.Context, sqlx.ExtContext) ([]SchoolRow, error) {
	return []SchoolRow{{ID: 1, Name: "Alphons Sadhan"}}, nil
}
func (stubRepo) GetMemberCounts(context.Context, sqlx.ExtContext) ([]MemberCount, error) {
	return []MemberCount{{SchoolID: 1, EventID: 1, Members: 8}}, nil
}
func (stubRepo) GetStudentCounts(context.Context, sqlx.ExtContext, []int64) ([]StudentCount, error) {
	return nil, nil
}

type stubSettings struct {
	settings *school.Settings
	err      error
}

func (s stubSettings) GetSettings(context.Context, sqlx.ExtContext) (*school.Settings, error) {
	return s.settings, s.err
}

func TestGetPublicStats(t *testing.T) {
	tests := []struct {
		name     string
		settings stubSettings
		wantErr  error
	}{
		{"switch on", stubSettings{settings: &school.Settings{StatsPublic: true}}, nil},
		{"switch off", stubSettings{settings: &school.Settings{StatsPublic: false}}, ErrNotPublic},
		{"settings unreadable", stubSettings{err: errors.New("boom")}, ErrInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewStatsService(nil, stubRepo{}, tt.settings)
			got, err := svc.GetPublicStats(context.Background())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (len(got.Schools) != 1 || got.Schools[0].EventMembers[1] != 8) {
				t.Errorf("got %+v, want the stub's one school with 8 members", got)
			}
			if tt.wantErr != nil && got != nil {
				t.Errorf("got %+v, want no data alongside the error", got)
			}
		})
	}
}

func TestGetStatsIgnoresSwitch(t *testing.T) {
	svc := NewStatsService(nil, stubRepo{}, stubSettings{settings: &school.Settings{StatsPublic: false}})
	got, err := svc.GetStats(context.Background())
	if err != nil || len(got.Schools) != 1 {
		t.Errorf("got %+v, %v; want the table even with the switch off", got, err)
	}
}

type hiddenSchoolRepo struct{ stubRepo }

func (hiddenSchoolRepo) GetSchools(context.Context, sqlx.ExtContext) ([]SchoolRow, error) {
	return []SchoolRow{{ID: 1, Name: "Alphons Sadhan"}, {ID: 69, Name: "Dev school"}, {ID: 70, Name: "Dev school 2"}}, nil
}
func (hiddenSchoolRepo) GetMemberCounts(context.Context, sqlx.ExtContext) ([]MemberCount, error) {
	return []MemberCount{{SchoolID: 1, EventID: 1, Members: 8}, {SchoolID: 69, EventID: 1, Members: 3}}, nil
}

func TestGetStatsLeavesOutDevSchools(t *testing.T) {
	svc := NewStatsService(nil, hiddenSchoolRepo{}, stubSettings{settings: &school.Settings{StatsPublic: true}})
	got, err := svc.GetStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Schools) != 1 || got.Schools[0].ID != 1 {
		t.Errorf("got %+v, want only school 1", got.Schools)
	}
}

// artsRepo notes which events the arts kit count asks for.
type artsRepo struct {
	stubRepo
	asked *[]int64
}

func (artsRepo) GetEvents(context.Context, sqlx.ExtContext) ([]Event, error) {
	return []Event{
		{ID: 1, Title: "Ramp Walk"}, {ID: 2, Title: "Painting"}, {ID: 3, Title: "Pencil Drawing"}, {ID: 4, Title: "Group Song"},
	}, nil
}
func (r artsRepo) GetStudentCounts(_ context.Context, _ sqlx.ExtContext, eventIDs []int64) ([]StudentCount, error) {
	*r.asked = eventIDs
	return []StudentCount{{SchoolID: 1, Students: 4}}, nil
}

func TestGetStatsCountsArtsStudents(t *testing.T) {
	var asked []int64
	svc := NewStatsService(nil, artsRepo{asked: &asked}, stubSettings{settings: &school.Settings{}})
	got, err := svc.GetStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{2, 3}; !reflect.DeepEqual(asked, want) {
		t.Errorf("asked for events %v, want painting and drawing %v", asked, want)
	}
	if got.Schools[0].ArtsStudents != 4 {
		t.Errorf("got %d arts students, want 4", got.Schools[0].ArtsStudents)
	}
}
