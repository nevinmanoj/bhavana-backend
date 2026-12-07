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
		{ID: 10, Title: "Group Dance PC Jr", Category: core.CategoryPC, AgeGroup: core.AgeGroupJunior},
	}
	schools := []SchoolRow{{
		ID: 1, Name: "Alphons Sadhan",
		StudentsPC: 3, StudentsMC: 18, StudentsHI: 0, StudentsInEvents: 7,
		ParticipantsPC: 4, ParticipantsMC: 20, ParticipantsHI: 1,
		NonParticipants: 5, TotalStaff: 6, TotalParents: 7,
	}, {
		ID: 2, Name: "Buds Special School",
	}}
	counts := []MemberCount{
		{SchoolID: 1, EventID: 10, Members: 6}, // a team's members, not its team count
		{SchoolID: 1, EventID: 20, Members: 2},
		{SchoolID: 1, EventID: 99, Members: 4}, // draft event: not a column
		{SchoolID: 3, EventID: 10, Members: 8}, // school in review: not a row
		{SchoolID: 2, EventID: 20, Members: 0},
	}

	got := Assemble(events, schools, counts)
	want := Stats{
		Events: []Event{events[1], events[0]},
		Schools: []School{{
			ID: 1, Name: "Alphons Sadhan",
			Students:         CategoryCounts{PC: 3, MC: 18, HI: 0},
			StudentsInEvents: 7,
			Initial:          CategoryCounts{PC: 4, MC: 20, HI: 1},
			NonParticipants:  5, TotalStaff: 6, TotalParents: 7,
			EventMembers: map[int64]int64{10: 6, 20: 2},
		}, {
			ID: 2, Name: "Buds Special School",
			EventMembers: map[int64]int64{},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAssembleEmptyIsNotNull(t *testing.T) {
	got := Assemble(nil, nil, nil)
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
