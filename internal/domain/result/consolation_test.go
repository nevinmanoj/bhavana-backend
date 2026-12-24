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
		{"1/1/1 gives two", scored(90, 80, 70, 68, 66, 65), 2, []int64{4, 5}, nil, 0},
		{"2/1/1 gives one", scored(90, 90, 80, 70, 68, 66), 1, []int64{5}, nil, 0},
		{"2/2/1 gives none", scored(90, 90, 80, 80, 70, 68), 0, nil, nil, 0},
		{"3/2/1 gives none", scored(90, 90, 90, 80, 80, 70, 68), 0, nil, nil, 0},
		{"too few entries scored", scored(90, 80, 70, 68), 2, []int64{4}, nil, 0},
		{"nobody below the places", scored(90, 80), 2, nil, nil, 0},
		{"a tie that fits", scored(90, 80, 70, 68, 68, 66), 2, []int64{4, 5}, nil, 0},
		{"a tie for the second prize", scored(90, 80, 70, 68, 66, 66), 2, []int64{4}, []int64{5, 6}, 1},
		{"three tie for both prizes", scored(90, 80, 70, 68, 68, 68, 66), 2, nil, []int64{4, 5, 6}, 2},
		{"two tie for the only prize", scored(90, 90, 80, 70, 68, 68), 1, nil, []int64{5, 6}, 1},
		{"exactly 5 behind 3rd counts", scored(90, 80, 70, 65), 2, []int64{4}, nil, 0},
		{"just over 5 behind doesn't", scored(90, 80, 70, 64.99), 2, nil, nil, 0},
		{"5 behind, in decimals", scored(90, 80, 70.1, 65.1), 2, []int64{4}, nil, 0},
		{"4th close enough, 5th not", scored(90, 80, 70, 66, 60), 2, []int64{4}, nil, 0},
		{"measured from 3rd, not from the entry above", scored(90, 80, 70, 66, 62), 2, []int64{4}, nil, 0},
		{"measured from 3rd, not from 1st or 2nd", scored(90, 90, 80, 70, 67), 1, []int64{5}, nil, 0},
		{"a tie too far behind isn't a tie to settle", scored(90, 80, 70, 66, 60, 60), 2, []int64{4}, nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanConsolation(Rank(tt.entries, threePlaces, TiebreakConfig{}), len(threePlaces), 5)
			if got.Slots != tt.slots || got.Pick != tt.pick || !slices.Equal(got.Winners, tt.winners) || !slices.Equal(got.Tied, tt.tied) {
				t.Errorf("got %+v, want slots %d, winners %v, tied %v, pick %d", got, tt.slots, tt.winners, tt.tied, tt.pick)
			}
		})
	}
}

// The gap is a percentage of the event's total marks.
func TestPlanConsolation_GapPercent(t *testing.T) {
	outOfTen := scored(9, 8, 7, 6.5, 6.49)
	tests := []struct {
		name    string
		entries []EntryTotal
		config  ConsolationConfig
		winners []int64
	}{
		{"5% of 10 is half a mark", outOfTen, ConsolationConfig{GapPercent: 5, TotalMarks: 10}, []int64{4}},
		{"10% of 10 is one mark", outOfTen, ConsolationConfig{GapPercent: 10, TotalMarks: 10}, []int64{4, 5}},
		{"5% of 200 is ten marks", scored(180, 160, 140, 130, 129), ConsolationConfig{GapPercent: 5, TotalMarks: 200}, []int64{4}},
		{"100% leaves nobody out", scored(90, 80, 70, 1, 0), ConsolationConfig{GapPercent: 100, TotalMarks: 100}, []int64{4, 5}},
		{"0% needs the same total", outOfTen, ConsolationConfig{GapPercent: 0, TotalMarks: 10}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanConsolation(Rank(tt.entries, threePlaces, TiebreakConfig{}), 3, tt.config.MaxGap())
			if !slices.Equal(got.Winners, tt.winners) || got.Pick != 0 {
				t.Errorf("got %+v, want winners %v", got, tt.winners)
			}
		})
	}
}

// Level with 3rd on total but put 4th by the tie-break: no gap, so even 0%
// lets it in.
func TestPlanConsolation_ZeroGapAfterTiebreak(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: []TiebreakCriterion{{ID: 1, Title: "Rhythm"}},
		Averages: map[int64]map[int64]float64{3: {1: 30}, 4: {1: 20}},
	}
	got := PlanConsolation(Rank(scored(90, 80, 70, 70, 69), threePlaces, tb), 3, 0)
	if !slices.Equal(got.Winners, []int64{4}) {
		t.Errorf("got %+v, want only entry 4", got)
	}
}

// An unscored entry is skipped; a genuine total of 0 is not.
func TestPlanConsolation_Unscored(t *testing.T) {
	entries := append(scored(10, 8, 4, 0), EntryTotal{EntryID: 5})
	got := PlanConsolation(Rank(entries, threePlaces, TiebreakConfig{}), 3, 5)
	if !slices.Equal(got.Winners, []int64{4}) || got.Pick != 0 {
		t.Errorf("got %+v, want only entry 4", got)
	}
}

// The event's tie-break criteria settle a tie for the last prize before an
// admin is asked.
func TestPlanConsolation_TiebreakFirst(t *testing.T) {
	entries := scored(90, 80, 70, 68, 66, 66)
	tb := TiebreakConfig{
		Criteria: []TiebreakCriterion{{ID: 1, Title: "Rhythm"}},
		Averages: map[int64]map[int64]float64{5: {1: 20}, 6: {1: 30}},
	}
	got := PlanConsolation(Rank(entries, threePlaces, tb), 3, 5)
	if !slices.Equal(got.Winners, []int64{4, 6}) || got.Pick != 0 {
		t.Errorf("got %+v, want winners 4 and 6 with nothing to pick", got)
	}
}

func TestAward(t *testing.T) {
	// entry 4 wins outright; 5, 6 and 7 tie for the one prize left
	entries := scored(90, 80, 70, 68, 66, 66, 66)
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
			err := PlanConsolation(ranked, 3, 5).Award(ranked, tt.picks)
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
	ranked := Rank(scored(90, 80, 70, 68, 68, 68), threePlaces, TiebreakConfig{})
	if err := PlanConsolation(ranked, 3, 5).Award(ranked, []int64{4, 4}); err != ErrConsolationPickInvalid {
		t.Errorf("got %v, want ErrConsolationPickInvalid", err)
	}
}

// With no tie, or consolation prizes off (the zero plan), a pick means the
// admin was looking at something out of date.
func TestAward_PickWithoutATie(t *testing.T) {
	ranked := Rank(scored(90, 80, 70, 68, 66), threePlaces, TiebreakConfig{})
	if err := PlanConsolation(ranked, 3, 5).Award(ranked, []int64{4}); err != ErrConsolationPickInvalid {
		t.Errorf("no tie: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := (ConsolationPlan{}).Award(ranked, []int64{4}); err != ErrConsolationPickInvalid {
		t.Errorf("off: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := PlanConsolation(ranked, 3, 5).Award(ranked, []int64{}); err != ErrConsolationPickInvalid {
		t.Errorf("chose none of a tie that is gone: got %v, want ErrConsolationPickInvalid", err)
	}
	if err := (ConsolationPlan{}).Award(ranked, nil); err != nil {
		t.Errorf("off, no pick: got %v, want nil", err)
	}
}
