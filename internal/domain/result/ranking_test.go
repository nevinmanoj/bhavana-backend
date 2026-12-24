package result

import "testing"

func TestRank_Empty(t *testing.T) {
	got := Rank(nil, map[int64]float64{1: 10}, TiebreakConfig{})
	if len(got) != 0 {
		t.Fatalf("expected 0 results, got %d", len(got))
	}
}

func TestRank_SimpleOrdering(t *testing.T) {
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 90, HasScores: true},
		{EntryID: 2, TotalScore: 80, HasScores: true},
		{EntryID: 3, TotalScore: 70, HasScores: true},
	}
	standings := map[int64]float64{1: 10, 2: 7, 3: 5}

	got := Rank(entries, standings, TiebreakConfig{})

	want := []struct {
		entryID  int64
		position int64
		points   float64
	}{
		{1, 1, 10},
		{2, 2, 7},
		{3, 3, 5},
	}
	for i, w := range want {
		r := got[i]
		if r.Position == nil || *r.Position != w.position {
			t.Fatalf("entry %d: expected position %d, got %v", w.entryID, w.position, r.Position)
		}
		if r.Points == nil || *r.Points != w.points {
			t.Fatalf("entry %d: expected points %v, got %v", w.entryID, w.points, r.Points)
		}
	}
}

func TestRank_TieSharesPositionAndFullPoints(t *testing.T) {
	// Two entries tie for 1st (both 90.00): both get position 1 and the FULL
	// 1st-place points (not split). The next distinct score takes position 2,
	// not 3 — dense ranking, no gap.
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 90, HasScores: true},
		{EntryID: 2, TotalScore: 90, HasScores: true},
		{EntryID: 3, TotalScore: 80, HasScores: true},
	}
	standings := map[int64]float64{1: 10, 2: 7, 3: 5}

	got := Rank(entries, standings, TiebreakConfig{})

	for _, r := range got[:2] {
		if r.Position == nil || *r.Position != 1 {
			t.Fatalf("tied entry %d: expected position 1, got %v", r.EntryID, r.Position)
		}
		if r.Points == nil || *r.Points != 10 {
			t.Fatalf("tied entry %d: expected full points 10, got %v", r.EntryID, r.Points)
		}
	}
	third := got[2]
	if third.Position == nil || *third.Position != 2 {
		t.Fatalf("entry after tie: expected position 2 (dense rank, no skip), got %v", third.Position)
	}
	if third.Points == nil || *third.Points != 7 {
		t.Fatalf("entry after tie: expected points 7, got %v", third.Points)
	}
}

func TestRank_UnmappedPositionGetsNilPoints(t *testing.T) {
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 90, HasScores: true},
		{EntryID: 2, TotalScore: 80, HasScores: true},
	}
	// only position 1 has a mapping
	standings := map[int64]float64{1: 10}

	got := Rank(entries, standings, TiebreakConfig{})

	if got[1].Position == nil || *got[1].Position != 2 {
		t.Fatalf("expected entry 2 ranked at position 2, got %v", got[1].Position)
	}
	if got[1].Points != nil {
		t.Fatalf("expected nil points for unmapped position 2, got %v", *got[1].Points)
	}
}

func TestRank_UnscoredEntriesExcludedFromRanking(t *testing.T) {
	// Two unscored entries must NOT tie with each other for a position, and
	// must NOT tie with an entry that was genuinely scored 0.00 by every judge.
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 90, HasScores: true},
		{EntryID: 2, TotalScore: 0, HasScores: true}, // scored zero by every judge — still ranked
		{EntryID: 3, TotalScore: 0, HasScores: false},
		{EntryID: 4, TotalScore: 0, HasScores: false},
	}
	standings := map[int64]float64{1: 10, 2: 7}

	got := Rank(entries, standings, TiebreakConfig{})

	// entry 1: position 1
	if got[0].Position == nil || *got[0].Position != 1 {
		t.Fatalf("entry 1: expected position 1, got %v", got[0].Position)
	}
	// entry 2: scored zero, but IS ranked — position 2, mapped points 7
	if got[1].Position == nil || *got[1].Position != 2 {
		t.Fatalf("entry 2 (scored zero): expected position 2, got %v", got[1].Position)
	}
	if got[1].Points == nil || *got[1].Points != 7 {
		t.Fatalf("entry 2 (scored zero): expected points 7, got %v", got[1].Points)
	}
	// entries 3 and 4: unscored, excluded from ranking entirely
	for _, r := range got[2:] {
		if r.Position != nil {
			t.Fatalf("unscored entry %d: expected nil position, got %v", r.EntryID, *r.Position)
		}
		if r.Points != nil {
			t.Fatalf("unscored entry %d: expected nil points, got %v", r.EntryID, *r.Points)
		}
	}
}

func TestRank_RoundingMakesNearEqualTotalsTie(t *testing.T) {
	// Averaging across judges produces repeating decimals; two totals that
	// land in the same cent (both round to 81.00) must tie even though the
	// raw floats differ, rather than drifting apart on float noise.
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 81.001, HasScores: true},
		{EntryID: 2, TotalScore: 81.004, HasScores: true},
	}
	got := Rank(entries, map[int64]float64{1: 10}, TiebreakConfig{})

	if *got[0].Position != *got[1].Position {
		t.Fatalf("expected both entries tied at the same position after rounding, got %v and %v", *got[0].Position, *got[1].Position)
	}
}

// --- tie-break by criteria ---------------------------------------------------

// tbCriteria builds n tie-break criteria with ids 1..n titled C1..Cn.
func tbCriteria(n int) []TiebreakCriterion {
	cs := make([]TiebreakCriterion, n)
	for i := range cs {
		cs[i] = TiebreakCriterion{ID: int64(i + 1), Title: "C" + string(rune('1'+i))}
	}
	return cs
}

type wantRow struct {
	entryID  int64
	position int64
	tiebreak string // "" = no note
}

func checkRows(t *testing.T, got []Result, want []wantRow) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d results, got %d", len(want), len(got))
	}
	for i, w := range want {
		r := got[i]
		if r.EntryID != w.entryID {
			t.Fatalf("row %d: expected entry %d, got %d", i, w.entryID, r.EntryID)
		}
		if r.Position == nil || *r.Position != w.position {
			t.Fatalf("entry %d: expected position %d, got %v", w.entryID, w.position, r.Position)
		}
		gotTB := ""
		if r.TiebreakCriterion != nil {
			gotTB = *r.TiebreakCriterion
		}
		if gotTB != w.tiebreak {
			t.Fatalf("entry %d: expected tie-break note %q, got %q", w.entryID, w.tiebreak, gotTB)
		}
	}
}

// Three entries on the same total; averages per entry per criterion.
var tiedEntries = []EntryTotal{
	{EntryID: 1, TotalScore: 30, HasScores: true},
	{EntryID: 2, TotalScore: 30, HasScores: true},
	{EntryID: 3, TotalScore: 30, HasScores: true},
}

func TestRank_TiebreakOff(t *testing.T) {
	entries := append([]EntryTotal{{EntryID: 9, TotalScore: 40, HasScores: true}}, tiedEntries...)
	avgs := map[int64]map[int64]float64{2: {1: 10}, 3: {1: 9}, 1: {1: 8}}
	got := Rank(entries, map[int64]float64{1: 5, 2: 3}, TiebreakConfig{Averages: avgs})
	checkRows(t, got, []wantRow{{9, 1, ""}, {1, 2, ""}, {2, 2, ""}, {3, 2, ""}})
	for _, r := range got[1:] {
		if r.Points == nil || *r.Points != 3 {
			t.Fatalf("entry %d: shared position should get full points 3, got %v", r.EntryID, r.Points)
		}
	}
}

func TestRank_TiebreakFirstCriterion(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(1),
		Averages: map[int64]map[int64]float64{1: {1: 8}, 2: {1: 10}, 3: {1: 9}},
	}
	got := Rank(tiedEntries, map[int64]float64{1: 5, 2: 3, 3: 1}, tb)
	checkRows(t, got, []wantRow{{2, 1, "C1"}, {3, 2, "C1"}, {1, 3, "C1"}})
	if *got[0].Points != 5 || *got[1].Points != 3 || *got[2].Points != 1 {
		t.Fatalf("points should follow the broken positions, got %v %v %v", *got[0].Points, *got[1].Points, *got[2].Points)
	}
}

func TestRank_TiebreakSecondCriterionDecides(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(2),
		Averages: map[int64]map[int64]float64{
			1: {1: 10, 2: 4},
			2: {1: 10, 2: 6},
		},
	}
	got := Rank(tiedEntries[:2], nil, tb)
	checkRows(t, got, []wantRow{{2, 1, "C2"}, {1, 2, "C2"}})
}

// N = 2 of 4 criteria: entries level on C1 and C2 share the position even
// though they differ on C3, because C3 is never looked at.
func TestRank_TiebreakStopsAfterN(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(2), // the repository already cut the 4 criteria to N = 2
		Averages: map[int64]map[int64]float64{
			1: {1: 9, 2: 7, 3: 2, 4: 12},
			2: {1: 9, 2: 7, 3: 9, 4: 5},
			3: {1: 10, 2: 7, 3: 1, 4: 12},
		},
	}
	got := Rank(tiedEntries, nil, tb)
	// 3 wins on C1; 1 and 2 stay level after C2 and share 2nd, listed by entry
	// order (no chest numbers) with no note.
	checkRows(t, got, []wantRow{{3, 1, "C1"}, {1, 2, ""}, {2, 2, ""}})
}

func TestRank_TiebreakMissingAverageIsZero(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(1),
		Averages: map[int64]map[int64]float64{2: {1: 0.5}}, // entry 1 never scored on C1
	}
	got := Rank(tiedEntries[:2], nil, tb)
	checkRows(t, got, []wantRow{{2, 1, "C1"}, {1, 2, "C1"}})
}

// A higher total always wins, whatever the criteria say, and entries with no
// tie on total get no note.
func TestRank_TiebreakDoesNotOverrideTotals(t *testing.T) {
	entries := []EntryTotal{
		{EntryID: 1, TotalScore: 50, HasScores: true},
		{EntryID: 2, TotalScore: 40, HasScores: true},
		{EntryID: 3, TotalScore: 40, HasScores: true},
		{EntryID: 4, TotalScore: 10, HasScores: true},
		{EntryID: 5, HasScores: false},
	}
	tb := TiebreakConfig{
		Criteria: tbCriteria(1),
		Averages: map[int64]map[int64]float64{
			1: {1: 1}, 2: {1: 2}, 3: {1: 30}, 4: {1: 99},
		},
	}
	got := Rank(entries, nil, tb)
	checkRows(t, got[:4], []wantRow{{1, 1, ""}, {3, 2, "C1"}, {2, 3, "C1"}, {4, 4, ""}})
	if got[4].EntryID != 5 || got[4].Position != nil || got[4].TiebreakCriterion != nil {
		t.Fatalf("unscored entry should stay unranked with no note, got %+v", got[4])
	}
}

// Averages are compared at 2 dp, like totals.
func TestRank_TiebreakRoundsAverages(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(1),
		Averages: map[int64]map[int64]float64{1: {1: 20.0 / 3}, 2: {1: 6.666666}},
	}
	got := Rank(tiedEntries[:2], nil, tb)
	checkRows(t, got, []wantRow{{1, 1, ""}, {2, 1, ""}})
}

// Within a shared position, entries are listed by chest number.
func TestRank_SharedPositionOrderedByChestNumber(t *testing.T) {
	c5, c2 := int64(5), int64(2)
	entries := []EntryTotal{
		{EntryID: 1, ChestNumber: &c5, TotalScore: 30, HasScores: true},
		{EntryID: 2, ChestNumber: &c2, TotalScore: 30, HasScores: true},
	}
	got := Rank(entries, nil, TiebreakConfig{})
	checkRows(t, got, []wantRow{{2, 1, ""}, {1, 1, ""}})
}

// An entry that shares its position gets no note even if a criterion broke a
// tie with another entry on the same total.
func TestRank_SharedPositionHasNoNote(t *testing.T) {
	tb := TiebreakConfig{
		Criteria: tbCriteria(1),
		Averages: map[int64]map[int64]float64{1: {1: 10}, 2: {1: 8}, 3: {1: 8}},
	}
	got := Rank(tiedEntries, nil, tb)
	checkRows(t, got, []wantRow{{1, 1, "C1"}, {2, 2, ""}, {3, 2, ""}})
}

func chest(n int64) *int64 { return &n }

func TestRankByPlacement(t *testing.T) {
	entries := []EntryTotal{
		{EntryID: 1, SchoolID: 10, ChestNumber: chest(5)},
		{EntryID: 2, SchoolID: 20, ChestNumber: chest(3)},
		{EntryID: 3, SchoolID: 30, ChestNumber: chest(9)},
		{EntryID: 4, SchoolID: 40, ChestNumber: chest(1)},
		{EntryID: 5, SchoolID: 50, ChestNumber: chest(2)},
	}
	// two entries share 2nd; entry 4 is placed on a position with no points
	// row (the DB refuses this, but stay safe); entry 5 is not placed
	placements := map[int64]int64{1: 2, 2: 1, 3: 2, 4: 7}
	standings := map[int64]float64{1: 10, 2: 7, 3: 5}

	got := RankByPlacement(entries, Placements{Positions: placements}, standings)

	want := []struct {
		entryID  int64
		schoolID int64
		position *int64
		points   *float64
	}{
		{2, 20, chest(1), ptrF(10)},
		{1, 10, chest(2), ptrF(7)}, // chest 5 before chest 9 within 2nd
		{3, 30, chest(2), ptrF(7)},
		{4, 40, chest(7), nil},
		{5, 50, nil, nil},
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d results, got %d", len(want), len(got))
	}
	for i, w := range want {
		r := got[i]
		if r.EntryID != w.entryID || r.SchoolID != w.schoolID {
			t.Fatalf("row %d: expected entry %d (school %d), got entry %d (school %d)", i, w.entryID, w.schoolID, r.EntryID, r.SchoolID)
		}
		if !eqI(r.Position, w.position) {
			t.Fatalf("entry %d: expected position %v, got %v", w.entryID, deref(w.position), deref(r.Position))
		}
		if !eqF(r.Points, w.points) {
			t.Fatalf("entry %d: expected points %v, got %v", w.entryID, derefF(w.points), derefF(r.Points))
		}
		if r.TotalScore != 0 || r.TiebreakCriterion != nil {
			t.Fatalf("entry %d: expected no score and no tie-break", w.entryID)
		}
	}
}

func TestRankByPlacement_NothingPlaced(t *testing.T) {
	entries := []EntryTotal{{EntryID: 1, ChestNumber: chest(2)}, {EntryID: 2, ChestNumber: chest(1)}}
	got := RankByPlacement(entries, Placements{}, map[int64]float64{1: 10})
	if len(got) != 2 || got[0].EntryID != 2 || got[1].EntryID != 1 {
		t.Fatalf("expected both entries, by chest number, got %+v", got)
	}
	for _, r := range got {
		if r.Position != nil || r.Points != nil {
			t.Fatalf("entry %d: expected no position or points", r.EntryID)
		}
	}
}

// Consolation prizes come after the places and before the rest, by chest
// number, with no position and no points.
func TestRankByPlacement_Consolation(t *testing.T) {
	entries := []EntryTotal{
		{EntryID: 1, ChestNumber: chest(1)}, // nothing
		{EntryID: 2, ChestNumber: chest(8)}, // consolation
		{EntryID: 3, ChestNumber: chest(9)}, // 1st
		{EntryID: 4, ChestNumber: chest(4)}, // consolation
	}
	sheet := Placements{Positions: map[int64]int64{3: 1}, Consolations: map[int64]bool{2: true, 4: true}}

	got := RankByPlacement(entries, sheet, map[int64]float64{1: 10, 2: 7, 3: 5})

	wantIDs := []int64{3, 4, 2, 1}
	for i, id := range wantIDs {
		r := got[i]
		if r.EntryID != id {
			t.Fatalf("row %d: got entry %d, want %d", i, r.EntryID, id)
		}
		if r.IsConsolation != (id == 2 || id == 4) {
			t.Errorf("entry %d: IsConsolation = %v", id, r.IsConsolation)
		}
		if r.IsConsolation && (r.Position != nil || r.Points != nil) {
			t.Errorf("entry %d: a consolation prize has no position and no points", id)
		}
	}
}

func ptrF(v float64) *float64 { return &v }
func eqI(a, b *int64) bool    { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
func eqF(a, b *float64) bool  { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }
func deref(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
func derefF(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestEmptyPositions(t *testing.T) {
	standings := map[int64]float64{1: 10, 2: 7, 3: 5, 4: 2}
	// 2nd is shared, 1st and 4th are empty
	got := emptyPositions(standings, map[int64]int64{11: 2, 12: 2, 13: 3})
	want := []int64{1, 4}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := emptyPositions(standings, map[int64]int64{1: 1, 2: 2, 3: 3, 4: 4}); len(got) != 0 {
		t.Fatalf("every position held: got %v, want none", got)
	}
}
