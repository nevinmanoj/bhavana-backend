package core

// PrizeLimit is how many winners consolation prizes bring an event up to.
//
// The limit and ConsolationSlots are mirrored in the DB (validate_placement in
// db/init/016_create_entry_placements.sql) and in the frontend
// (lib/consolation.ts): change all three together.
const PrizeLimit = 5

// ConsolationSlots is how many consolation prizes an event can give, from how
// many entries hold a place and how many positions its points list has. With
// 1st, 2nd and 3rd listed that is never more than 2: a place nobody holds does
// not become a consolation prize. Places themselves are never limited, so
// winners can exceed PrizeLimit, which leaves no consolation prizes.
func ConsolationSlots(winners, positionsListed int) int {
	return max(0, PrizeLimit-max(winners, positionsListed))
}
