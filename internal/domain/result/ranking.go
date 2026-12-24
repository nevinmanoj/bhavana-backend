package result

import (
	"math"
	"sort"
)

// round2 rounds to 2 decimal places, matching the NUMERIC(10,2) precision
// scores are stored at. Comparing rounded totals (rather than raw floats) is
// what makes ties detectable: averaging produces repeating decimals that
// would otherwise almost never compare exactly equal.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// rankKey is what an entry is ranked on, highest first: its total, then its
// average on each tie-break criterion in rank order.
func rankKey(t EntryTotal, tb TiebreakConfig) []float64 {
	key := make([]float64, 0, 1+len(tb.Criteria))
	key = append(key, round2(t.TotalScore))
	for _, c := range tb.Criteria {
		// a criterion no judge scored for this entry counts as 0
		key = append(key, round2(tb.Averages[t.EntryID][c.ID]))
	}
	return key
}

// firstDiff returns the index of the first element where a and b differ, or
// -1 when they are equal. Keys of one Rank call all have the same length.
func firstDiff(a, b []float64) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return -1
}

// chestLess orders by chest number, entries without one last.
func chestLess(a, b *int64) bool {
	if a == nil || b == nil {
		return a != nil && b == nil
	}
	return *a < *b
}

// Rank computes each entry's position and points from its aggregate score.
// It is a pure function: no DB, no context, so it is unit-testable on its
// own (see ranking_test.go).
//
// Entries are ranked on their rounded total and, to break a tie on total, on
// their rounded average for each criterion in tb.Criteria, in order. Only
// those criteria are looked at: entries still level after the last of them
// share the position. An empty tb.Criteria turns the tie-break off.
//
// Entries with HasScores == false are excluded from ranking entirely: they
// get Position == nil, Points == nil, so they can never tie with each other
// or with an entry that was genuinely scored 0 by every judge.
//
// Ranking is dense: tied entries (equal key) share a position and each
// receives that position's full points; the next distinct key takes the next
// position number, with no gap. Within a shared position entries are listed
// by chest number.
//
// TiebreakCriterion is set on an entry whose total equals a neighbour's but
// whose position does not: it names the criterion that separated it from the
// entry above, or failing that from the entry below.
func Rank(entries []EntryTotal, standings map[int64]float64, tb TiebreakConfig) []Result {
	results := make([]Result, 0, len(entries))

	scored := make([]EntryTotal, 0, len(entries))
	unscored := make([]EntryTotal, 0)
	for _, t := range entries {
		if t.HasScores {
			scored = append(scored, t)
		} else {
			unscored = append(unscored, t)
		}
	}

	keys := make(map[int64][]float64, len(scored))
	for _, t := range scored {
		keys[t.EntryID] = rankKey(t, tb)
	}
	sort.SliceStable(scored, func(i, j int) bool {
		ki, kj := keys[scored[i].EntryID], keys[scored[j].EntryID]
		if d := firstDiff(ki, kj); d >= 0 {
			return ki[d] > kj[d]
		}
		return chestLess(scored[i].ChestNumber, scored[j].ChestNumber)
	})

	positions := make([]int64, len(scored))
	var position int64
	for i, t := range scored {
		if i == 0 || firstDiff(keys[t.EntryID], keys[scored[i-1].EntryID]) >= 0 {
			position++
		}
		positions[i] = position
	}

	for i, t := range scored {
		key := keys[t.EntryID]
		pos := positions[i]

		var points *float64
		if p, ok := standings[pos]; ok {
			pointsVal := p
			points = &pointsVal
		}

		var tiebreak *string
		shared := (i > 0 && positions[i-1] == pos) || (i+1 < len(scored) && positions[i+1] == pos)
		if !shared {
			for _, n := range []int{i - 1, i + 1} {
				if n < 0 || n >= len(scored) {
					continue
				}
				nKey := keys[scored[n].EntryID]
				if nKey[0] != key[0] {
					continue
				}
				// equal totals, different positions: a criterion decided it
				title := tb.Criteria[firstDiff(key, nKey)-1].Title
				tiebreak = &title
				break
			}
		}

		results = append(results, Result{
			EntryID:           t.EntryID,
			SchoolID:          t.SchoolID,
			TotalScore:        key[0],
			Position:          &pos,
			Points:            points,
			TiebreakCriterion: tiebreak,
		})
	}

	for _, t := range unscored {
		results = append(results, Result{
			EntryID:    t.EntryID,
			SchoolID:   t.SchoolID,
			TotalScore: 0,
			Position:   nil,
			Points:     nil,
		})
	}

	return results
}

// RankByPlacement builds the results of an event scored by positions: the
// judges have already given each placed entry its position (placements:
// entryID -> position), so nothing is ranked here. It is a pure function,
// like Rank (see ranking_test.go).
//
// A placed entry gets its position and that position's full points; several
// entries may share a position and each gets the full points. Entries the
// judges did not place get Position == nil, Points == nil, like unscored
// entries in Rank. TotalScore is 0 (results.total_score is NOT NULL; there
// is no score in this mode) and there is never a tie-break.
//
// Entries given a consolation prize get IsConsolation, with no position and no
// points.
//
// Placed entries come first, by position then chest number, then consolation
// prizes and then the rest, each by chest number.
func RankByPlacement(entries []EntryTotal, sheet Placements, standings map[int64]float64) []Result {
	placements := sheet.Positions
	sorted := make([]EntryTotal, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool {
		pi, iPlaced := placements[sorted[i].EntryID]
		pj, jPlaced := placements[sorted[j].EntryID]
		if iPlaced != jPlaced {
			return iPlaced
		}
		if iPlaced && pi != pj {
			return pi < pj
		}
		if ci, cj := sheet.Consolations[sorted[i].EntryID], sheet.Consolations[sorted[j].EntryID]; ci != cj {
			return ci
		}
		return chestLess(sorted[i].ChestNumber, sorted[j].ChestNumber)
	})

	results := make([]Result, 0, len(sorted))
	for _, t := range sorted {
		r := Result{EntryID: t.EntryID, SchoolID: t.SchoolID, IsConsolation: sheet.Consolations[t.EntryID]}
		if pos, ok := placements[t.EntryID]; ok {
			position := pos
			r.Position = &position
			if p, ok := standings[pos]; ok {
				points := p
				r.Points = &points
			}
		}
		results = append(results, r)
	}
	return results
}
