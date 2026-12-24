package result

import "github.com/nevinmanoj/bhavana-backend/internal/core"

// ConsolationPlan is who gets an event's consolation prizes: Winners get one
// outright. When entries tie for the last of the prizes and there aren't
// enough for all of them, Tied lists them and Pick (at least 1, fewer than
// len(Tied)) is how many prizes are left for them. An admin decides who among
// them gets one, and may go over Pick or give none.
type ConsolationPlan struct {
	Slots   int
	Winners []int64
	Tied    []int64
	Pick    int
}

// PlanConsolation works out the consolation prizes of an event scored by
// marks, from its ranked entries (Rank's output, in rank order). It is a pure
// function, like Rank.
//
// They go to the best ranked entries without a place, a place being a position
// with points, as long as their total is within maxGap marks of the lowest
// place held (normally 3rd); exactly maxGap behind counts. Each is measured against that
// place, not against the entry above it. Rank has already applied the event's
// tie-break criteria, so entries sharing a position here are level on all of
// them. Unscored entries never get one. So some prizes can stay ungiven.
func PlanConsolation(ranked []Result, positionsListed int, maxGap float64) ConsolationPlan {
	placed := 0
	lastPlace := 0.0 // the total of the lowest place held; ranked is in rank order
	candidates := []Result{}
	for _, r := range ranked {
		switch {
		case r.Points != nil:
			placed++
			lastPlace = r.TotalScore
		case r.Position != nil && round2(lastPlace-r.TotalScore) <= maxGap:
			candidates = append(candidates, r)
		}
	}

	plan := ConsolationPlan{Slots: core.ConsolationSlots(placed, positionsListed)}
	left := plan.Slots
	for i := 0; i < len(candidates) && left > 0; {
		// the group sharing the next position
		group := []int64{}
		for pos := *candidates[i].Position; i < len(candidates) && *candidates[i].Position == pos; i++ {
			group = append(group, candidates[i].EntryID)
		}
		if len(group) > left {
			plan.Tied = group
			plan.Pick = left
			break
		}
		plan.Winners = append(plan.Winners, group...)
		left -= len(group)
	}
	return plan
}

// Award marks the consolation winners in ranked: the plan's Winners, plus the
// admin's picks among its Tied entries: any of them, all of them (which takes
// the event over core.PrizeLimit) or none. nil picks mean the admin hasn't
// decided, which is refused when there is a tie; an empty, non-nil slice means
// they chose none. Without a tie, picks must be nil.
func (p ConsolationPlan) Award(ranked []Result, picks []int64) error {
	if p.Pick > 0 && picks == nil {
		return ErrConsolationPickNeeded
	}
	if p.Pick == 0 && picks != nil {
		return ErrConsolationPickInvalid
	}
	tied := make(map[int64]bool, len(p.Tied))
	for _, id := range p.Tied {
		tied[id] = true
	}
	won := make(map[int64]bool, len(p.Winners)+len(picks))
	for _, id := range p.Winners {
		won[id] = true
	}
	for _, id := range picks {
		if !tied[id] || won[id] { // not in the tie, or picked twice
			return ErrConsolationPickInvalid
		}
		won[id] = true
	}
	for i := range ranked {
		ranked[i].IsConsolation = won[ranked[i].EntryID]
	}
	return nil
}
