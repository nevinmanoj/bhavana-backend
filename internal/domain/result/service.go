package result

import (
	"context"
	"sort"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
)

type ResultService interface {
	// GenerateForEvent ranks every entry in the event from its aggregate score
	// (or, for an event scored by positions, takes the positions the judges
	// gave), maps each position onto the event's standings, and bulk-inserts
	// the immutable results snapshot. Runs inside the caller's finalize
	// transaction. Satisfies event.ResultGenerator.
	//
	// consolationPicks: the entries the admin chose when some tie for the last
	// consolation prizes, possibly none of them (see ConsolationPlan.Award);
	// nil when there was nothing to choose.
	GenerateForEvent(ctx context.Context, tx *sqlx.Tx, eventID int64, consolationPicks []int64) error

	GetEventResults(ctx context.Context, eventID int64) ([]EventResult, error)
	GetReadiness(ctx context.Context, eventID int64) (*FinalizeReadiness, error)
	GetLeaderboard(ctx context.Context, filter LeaderboardFilter) ([]LeaderboardSchoolScore, error)
}

type resultService struct {
	db   *sqlx.DB
	repo ResultWriteRepository
}

func NewResultService(db *sqlx.DB, repo ResultWriteRepository) ResultService {
	return &resultService{db: db, repo: repo}
}

func (s *resultService) GenerateForEvent(ctx context.Context, tx *sqlx.Tx, eventID int64, consolationPicks []int64) error {
	entries, err := s.repo.GetEntryTotals(ctx, tx, eventID)
	if err != nil {
		return err
	}
	standings, err := s.repo.GetStandingsMap(ctx, tx, eventID)
	if err != nil {
		return err
	}
	mode, err := s.repo.GetScoringMode(ctx, tx, eventID)
	if err != nil {
		return err
	}

	var ranked []Result
	if mode == core.ScoringModePositions {
		placements, err := s.repo.GetPlacements(ctx, tx, eventID)
		if err != nil {
			return err
		}
		// the judges already chose, so there is nothing for the admin to pick
		if consolationPicks != nil {
			return ErrConsolationPickInvalid
		}
		ranked = RankByPlacement(entries, placements, standings)
	} else {
		tiebreak, err := s.repo.GetTiebreakConfig(ctx, tx, eventID)
		if err != nil {
			return err
		}
		consolation, err := s.repo.GetConsolationConfig(ctx, tx, eventID)
		if err != nil {
			return err
		}
		ranked = Rank(entries, standings, tiebreak)
		var plan ConsolationPlan // the zero plan awards nothing and refuses any pick
		if consolation.Enabled {
			plan = PlanConsolation(ranked, len(standings), consolation.MaxGap())
		}
		if err := plan.Award(ranked, consolationPicks); err != nil {
			return err
		}
	}
	for i := range ranked {
		ranked[i].EventID = eventID
	}

	if len(ranked) == 0 {
		return nil
	}

	return s.repo.CreateResults(ctx, tx, ranked)
}

func (s *resultService) GetEventResults(ctx context.Context, eventID int64) ([]EventResult, error) {
	results, err := s.repo.GetResultsByEventID(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}
	if results == nil {
		return []EventResult{}, nil
	}
	return results, nil
}

func (s *resultService) GetReadiness(ctx context.Context, eventID int64) (*FinalizeReadiness, error) {
	totalEntries, err := s.repo.GetTotalEntriesCount(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}
	hasStandings, err := s.repo.HasStandings(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}
	mode, err := s.repo.GetScoringMode(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}

	consolation, err := s.getConsolationReadiness(ctx, eventID, mode)
	if err != nil {
		return nil, err
	}

	if mode == core.ScoringModePositions {
		placements, err := s.repo.GetPlacements(ctx, s.db, eventID)
		if err != nil {
			return nil, err
		}
		standings, err := s.repo.GetStandingsMap(ctx, s.db, eventID)
		if err != nil {
			return nil, err
		}
		return &FinalizeReadiness{
			ScoringMode:     mode,
			TotalEntries:    totalEntries,
			UnscoredEntries: []UnscoredEntry{},
			JudgeGaps:       []JudgeGap{},
			HasStandings:    hasStandings,
			PlacedCount:     int64(len(placements.Positions)),
			EmptyPositions:  emptyPositions(standings, placements.Positions),
			Consolation:     consolation,
		}, nil
	}

	unscored, err := s.repo.GetUnscoredEntries(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}
	judgeGaps, err := s.repo.GetJudgeGaps(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}

	if unscored == nil {
		unscored = []UnscoredEntry{}
	}
	if judgeGaps == nil {
		judgeGaps = []JudgeGap{}
	}

	return &FinalizeReadiness{
		ScoringMode:     mode,
		TotalEntries:    totalEntries,
		UnscoredEntries: unscored,
		JudgeGaps:       judgeGaps,
		HasStandings:    hasStandings,
		EmptyPositions:  []int64{},
		Consolation:     consolation,
	}, nil
}

// getConsolationReadiness previews the consolation prizes finalize would give,
// working them out the same way GenerateForEvent does. nil when the event
// gives none.
func (s *resultService) getConsolationReadiness(ctx context.Context, eventID int64, mode core.ScoringMode) (*ConsolationReadiness, error) {
	config, err := s.repo.GetConsolationConfig(ctx, s.db, eventID)
	if err != nil || !config.Enabled {
		return nil, err
	}
	entries, err := s.repo.GetEntryTotals(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}
	standings, err := s.repo.GetStandingsMap(ctx, s.db, eventID)
	if err != nil {
		return nil, err
	}

	var plan ConsolationPlan
	var gap *ConsolationGap
	if mode == core.ScoringModePositions {
		sheet, err := s.repo.GetPlacements(ctx, s.db, eventID)
		if err != nil {
			return nil, err
		}
		plan.Slots = core.ConsolationSlots(len(sheet.Positions), len(standings))
		for _, r := range RankByPlacement(entries, sheet, standings) {
			if r.IsConsolation {
				plan.Winners = append(plan.Winners, r.EntryID)
			}
		}
	} else {
		tiebreak, err := s.repo.GetTiebreakConfig(ctx, s.db, eventID)
		if err != nil {
			return nil, err
		}
		plan = PlanConsolation(Rank(entries, standings, tiebreak), len(standings), config.MaxGap())
		gap = &ConsolationGap{Percent: config.GapPercent, Marks: config.MaxGap()}
	}

	byID := make(map[int64]EntryTotal, len(entries))
	for _, e := range entries {
		byID[e.EntryID] = e
	}
	describe := func(ids []int64) []ConsolationEntry {
		out := make([]ConsolationEntry, 0, len(ids))
		for _, id := range ids {
			out = append(out, ConsolationEntry{EntryID: id, ChestNumber: byID[id].ChestNumber, SchoolName: byID[id].SchoolName})
		}
		return out
	}
	return &ConsolationReadiness{
		Slots:   plan.Slots,
		Winners: describe(plan.Winners),
		Tied:    describe(plan.Tied),
		Pick:    plan.Pick,
		Gap:     gap,
	}, nil
}

// emptyPositions lists, ascending, the positions in the points list that no
// placed entry holds.
func emptyPositions(standings map[int64]float64, placements map[int64]int64) []int64 {
	held := map[int64]bool{}
	for _, pos := range placements {
		held[pos] = true
	}
	empty := []int64{}
	for pos := range standings {
		if !held[pos] {
			empty = append(empty, pos)
		}
	}
	sort.Slice(empty, func(i, j int) bool { return empty[i] < empty[j] })
	return empty
}

func (s *resultService) GetLeaderboard(ctx context.Context, filter LeaderboardFilter) ([]LeaderboardSchoolScore, error) {
	rows, err := s.repo.GetLeaderboard(ctx, s.db, filter)
	if err != nil {
		return nil, err
	}

	order := []int64{}
	bySchool := map[int64]*LeaderboardSchoolScore{}
	eventSeen := map[int64]map[int64]bool{}

	for _, r := range rows {
		school, ok := bySchool[r.SchoolID]
		if !ok {
			school = &LeaderboardSchoolScore{
				SchoolID:      r.SchoolID,
				SchoolName:    r.SchoolName,
				SchoolAddress: r.SchoolAddress,
			}
			bySchool[r.SchoolID] = school
			eventSeen[r.SchoolID] = map[int64]bool{}
			order = append(order, r.SchoolID)
		}

		school.TotalPoints += r.Points
		school.EventBreakdowns = append(school.EventBreakdowns, LeaderboardEventBreakdown{
			EventID:     r.EventID,
			EventName:   r.EventName,
			EntryID:     r.EntryID,
			ChestNumber: r.ChestNumber,
			Position:    r.Position,
			Points:      r.Points,
		})
		if !eventSeen[r.SchoolID][r.EventID] {
			eventSeen[r.SchoolID][r.EventID] = true
			school.EventCount++
		}
	}

	schools := make([]LeaderboardSchoolScore, 0, len(order))
	for _, id := range order {
		schools = append(schools, *bySchool[id])
	}

	// The UI derives rank from array index and does no sorting of its own, so
	// the API must return schools pre-sorted: total points desc, name asc as
	// a deterministic tiebreaker.
	sort.SliceStable(schools, func(i, j int) bool {
		if schools[i].TotalPoints != schools[j].TotalPoints {
			return schools[i].TotalPoints > schools[j].TotalPoints
		}
		return schools[i].SchoolName < schools[j].SchoolName
	})

	return schools, nil
}
