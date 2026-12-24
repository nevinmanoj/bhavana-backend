package core

import "math"

// PrizeLimit is how many winners consolation prizes bring an event up to.
//
// The limit and ConsolationSlots are mirrored in the DB (validate_placement in
// db/init/016_create_entry_placements.sql) and in the frontend
// (lib/consolation.ts): change all three together.
const PrizeLimit = 5

// DefaultConsolationGapPercent is what a new event's consolation gap is set to
// (events.consolation_gap_percent), see ConsolationMaxGap.
const DefaultConsolationGapPercent = 5.0

// ConsolationMaxGap is how many marks an entry's total may be behind the lowest
// place held for it to still get a consolation prize: percent of totalMarks,
// the most an entry can score in the event. Totals have 2 decimals, so it is
// rounded down to 2. The frontend shows the same figure (lib/consolation.ts).
func ConsolationMaxGap(totalMarks, percent float64) float64 {
	// the small addition keeps float error from dropping a whole hundredth
	return math.Floor(totalMarks*percent+1e-6) / 100
}

// ConsolationSlots is how many consolation prizes an event can give, from how
// many entries hold a place and how many positions its points list has. With
// 1st, 2nd and 3rd listed that is never more than 2: a place nobody holds does
// not become a consolation prize. Places themselves are never limited, so
// winners can exceed PrizeLimit, which leaves no consolation prizes.
func ConsolationSlots(winners, positionsListed int) int {
	return max(0, PrizeLimit-max(winners, positionsListed))
}
