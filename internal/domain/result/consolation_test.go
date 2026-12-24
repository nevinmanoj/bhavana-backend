package result

import (
	"slices"
	"testing"
)

// scored builds entries 1, 2, 3... with these totals.
func scored(totals ...float64) []EntryTotal {
	entries := make([]EntryTotal, len(totals))
	for i, total := range totals {
		entries[i] = EntryTotal{EntryID: int64(i + 1), TotalScore: total, HasScores: true}
	}
	return entries
}

var threePlaces = map[int64]float64{1: 10, 2: 7, 3: 5}

func TestPlanConsolation(t *testing.T) {
	tests := []struct {
		name    string
		entries []EntryTotal
		slots   int
		winners []int64
		tied    []int64
		pick    int
	}{
		{"1/1/1 gives two", scored(90, 80, 70, 60, 50, 40), 2, []int64{4, 5}, nil, 0},
		{"2/1/1 gives one", scored(90, 90, 80, 70, 60, 50), 1, []int64{5}, nil, 0},
		{"2/2/1 gives none", scored(90, 90, 80, 80, 70, 60), 0, nil, nil, 0},
		{"3/2/1 gives none", scored(90, 90, 90, 80, 80, 70, 60), 0, nil, nil, 0},
		{"too few entries scored", scored(90, 80, 70, 60), 2, []int64{4}, nil, 0},
		{"nobody below the places", scored(90, 80), 2, nil, nil, 0},
		{"a tie that fits", scored(90, 80, 70, 60, 60, 50), 2, []int64{4, 5}, nil, 0},
		{"a tie for the second prize", scored(90, 80, 70, 60, 50, 50), 2, []int64{4}, []int64{5, 6}, 1},
		{"three tie for both prizes", scored(90, 80, 70, 60, 60, 60, 50), 2, nil, []int64{4, 5, 6}, 2},
		{"two tie for the only prize", scored(90, 90, 80, 70, 60, 60), 1, nil, []int64{5, 6}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanConsolation(Rank(tt.entries, threePlaces, TiebreakConfig{}), len(threePlaces))
			if got.Slots != tt.slots || got.Pick != tt.pick || !slices.Equal(got.Winners, tt.winners) || !slices.Equal(got.Tied, tt.tied) {
				t.Errorf("got %+v, want slots %d, winners %v, tied %v, pick %d", got, tt.slots, tt.winners, tt.tied, tt.pick)
			}
		})
	}
}

// An unscored entry is skipped; a genuine total of 0 is not.
func TestPlanConsolation_Unscored(t *testing.T) {
	entries := append(scored(90, 80, 70, 0), EntryTotal{EntryID: 5})
	got := PlanConsolation(Rank(entries, threePlaces, TiebreakConfig{}), 3)
	if !slices.Equal(got.Winners, []int64{4}) || got.Pick != 0 {
		t.Errorf("got %+v, want only entry 4", got)
	}
}

// The event's tie-break criteria settle a tie for the last prize before an
// admin is asked.
func TestPlanConsolation_TiebreakFirst(t *testing.T) {
	entries := scored(90, 80, 70, 60, 50, 50)
	tb := TiebreakConfig{
		Criteria: []TiebreakCriterion{{ID: 1, Title: "Rhythm"}},
		Averages: map[int64]map[int64]float64{5: {1: 20}, 6: {1: 30}},
	}
	got := PlanConsolation(Rank(entries, threePlaces, tb), 3)
	if !slices.Equal(got.Winners, []int64{4, 6}) || got.Pick != 0 {
		t.Errorf("got %+v, want winners 4 and 6 with nothing to pick", got)
	}
}

func TestAward(t *testing.T) {
	// entry 4 wins outright; 5, 6 and 7 tie for the one prize left
	entries := scored(90, 80, 70, 60, 50, 50, 50)
	tests := []struct {
		name  string
		picks []int64
		want  error
		won   []int64
	}{
		{"one of the tied", []int64{6}, nil, []int64{4, 6}},
		{"two of the tied, over the limit", []int64{5, 7}, nil, []int64{4, 5, 7}},
		{"all of the tied", []int64{5, 6, 7}, nil, []int64{4, 5, 6, 7}},
		{"none of the tied", []int64{}, nil, []int64{4}},
		{"not decided", nil, ErrConsolationPickNeeded, nil},
		{"not in the tie", []int64{4}, ErrConsolationPickInvalid, nil},
		{"unknown entry", []int64{99}, ErrConsolationPickInvalid, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranked := Rank(entries, threePlaces, TiebreakConfig{})
			err := PlanConsolation(ranked, 3).Award(ranked, tt.picks)
			if err != tt.want {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			var won []int64
			for _, r := range ranked {
				if r.IsConsolation {
					won = append(won, r.EntryID)
					if r.Points != nil {
						t.Errorf("entry %d: a consolation prize has no points", r.EntryID)
					}
				}
			}
			if !slices.Equal(won, tt.won) {
				t.Errorf("won = %v, want %v", won, tt.won)
			}
		})
	}
}

func TestAward_SamePickTwice(t *testing.T) {
	ranked := Rank(scored(90, 80, 70, 60, 60, 60), threePlaces, TiebreakConfig{})
	if err := PlanConsolation(ranked, 3).Award(ranked, []int64{4, 4}); err != ErrConsolationPickInvalid {
		t.Errorf("got %v, want ErrConsolationPickInvalid", err)
	}
}

// With no tie, or consolation prizes off (the zero plan), a pick means the
// admin was looking at something out of date.
func TestAward_PickWithoutATie(t *testing.T) {
	ranked := Rank(scored(90, 80, 70, 60, 50), threePlaces, TiebreakConfig{})
	if err := PlanConsolation(ranked, 3).Award(ranked, []int64{4}); err != ErrConsolationPickInvalid {
		t.Errorf("no tie: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := (ConsolationPlan{}).Award(ranked, []int64{4}); err != ErrConsolationPickInvalid {
		t.Errorf("off: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := PlanConsolation(ranked, 3).Award(ranked, []int64{}); err != ErrConsolationPickInvalid {
		t.Errorf("chose none of a tie that is gone: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := (ConsolationPlan{}).Award(ranked, nil); err != nil {
		t.Errorf("off, no pick: got %v, want nil", err)
	}
}
