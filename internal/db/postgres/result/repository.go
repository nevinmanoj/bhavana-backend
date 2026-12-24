package result

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/result"
)

type resultRepository struct {
}

func NewResultWriteRepository() result.ResultWriteRepository {
	return &resultRepository{}
}
func NewResultReadRepository() result.ResultReadRepository {
	return &resultRepository{}
}

// GetEntryTotals aggregates every entry's score into a single total: the sum,
// over criteria, of the average score across judges — the same aggregate
// score.GetEventScoresDetailed already shows in the UI's Scores tab.
// has_scores distinguishes "no judge ever scored this entry" (excluded from
// ranking) from a legitimate total of 0.00.
func (r *resultRepository) GetEntryTotals(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]result.EntryTotal, error) {
	totals := []result.EntryTotal{}
	query := `
		SELECT t.id AS entry_id, t.school_id, sc.name AS school_name, t.chest_number,
		       COALESCE(SUM(ca.avg_score), 0) AS total_score,
		       COUNT(ca.entry_id) > 0         AS has_scores
		FROM entries t
		JOIN schools sc ON sc.id = t.school_id
		LEFT JOIN (
		    SELECT s.entry_id, s.criteria_id, AVG(s.score) AS avg_score
		    FROM scores s
		    JOIN event_criteria ec ON ec.id = s.criteria_id
		    WHERE ec.event_id = $1
		    GROUP BY s.entry_id, s.criteria_id
		) ca ON ca.entry_id = t.id
		WHERE t.event_id = $1
		GROUP BY t.id, t.school_id, sc.name, t.chest_number
		ORDER BY has_scores DESC, total_score DESC, t.chest_number ASC
	`
	err := sqlx.SelectContext(ctx, db, &totals, query, eventID)
	if err != nil {
		return nil, result.ErrInternal
	}
	return totals, nil
}

func (r *resultRepository) GetTiebreakConfig(ctx context.Context, db sqlx.ExtContext, eventID int64) (result.TiebreakConfig, error) {
	cfg := result.TiebreakConfig{Averages: map[int64]map[int64]float64{}}

	// The first N criteria by rank, N = the event's tie-break count. LIMIT
	// clamps N to the number of criteria; N = 0 returns none (off).
	err := sqlx.SelectContext(ctx, db, &cfg.Criteria, `
		SELECT ec.id, ec.title
		FROM event_criteria ec
		WHERE ec.event_id = $1
		ORDER BY ec.sort_order, ec.id
		LIMIT (SELECT tiebreak_criteria_count FROM events WHERE id = $1)
	`, eventID)
	if err != nil {
		return cfg, result.ErrInternal
	}
	if len(cfg.Criteria) == 0 {
		return cfg, nil
	}

	// Same per-criterion average across judges that GetEntryTotals sums.
	type row struct {
		EntryID    int64   `db:"entry_id"`
		CriteriaID int64   `db:"criteria_id"`
		AvgScore   float64 `db:"avg_score"`
	}
	rows := []row{}
	err = sqlx.SelectContext(ctx, db, &rows, `
		SELECT s.entry_id, s.criteria_id, AVG(s.score) AS avg_score
		FROM scores s
		JOIN event_criteria ec ON ec.id = s.criteria_id
		WHERE ec.event_id = $1
		GROUP BY s.entry_id, s.criteria_id
	`, eventID)
	if err != nil {
		return cfg, result.ErrInternal
	}
	for _, rw := range rows {
		if cfg.Averages[rw.EntryID] == nil {
			cfg.Averages[rw.EntryID] = map[int64]float64{}
		}
		cfg.Averages[rw.EntryID][rw.CriteriaID] = rw.AvgScore
	}
	return cfg, nil
}

func (r *resultRepository) GetStandingsMap(ctx context.Context, db sqlx.ExtContext, eventID int64) (map[int64]float64, error) {
	type row struct {
		Position int64   `db:"position"`
		Points   float64 `db:"points"`
	}
	rows := []row{}
	err := sqlx.SelectContext(ctx, db, &rows,
		`SELECT position, points FROM event_standings WHERE event_id = $1`,
		eventID,
	)
	if err != nil {
		return nil, result.ErrInternal
	}
	m := make(map[int64]float64, len(rows))
	for _, rw := range rows {
		m[rw.Position] = rw.Points
	}
	return m, nil
}

func (r *resultRepository) GetScoringMode(ctx context.Context, db sqlx.ExtContext, eventID int64) (core.ScoringMode, error) {
	// Read through to_jsonb so this still works before the scoring_mode
	// column exists (backend deployed ahead of the DB patch): a missing key
	// reads as '' and Effective turns that into marks.
	var mode core.ScoringMode
	err := sqlx.GetContext(ctx, db, &mode,
		`SELECT COALESCE(to_jsonb(e) ->> 'scoring_mode', '') FROM events e WHERE e.id = $1`,
		eventID,
	)
	if err != nil {
		return "", result.ErrInternal
	}
	return mode.Effective(), nil
}

func (r *resultRepository) GetConsolationConfig(ctx context.Context, db sqlx.ExtContext, eventID int64) (result.ConsolationConfig, error) {
	// Through to_jsonb for the same reason as GetScoringMode: before the
	// columns exist they read as off and the default gap.
	var config result.ConsolationConfig
	err := sqlx.GetContext(ctx, db, &config, `
		SELECT COALESCE((to_jsonb(e) ->> 'consolation_enabled')::boolean, FALSE)   AS enabled,
		       COALESCE((to_jsonb(e) ->> 'consolation_gap_percent')::float8, $2)  AS gap_percent,
		       COALESCE((SELECT SUM(ec.max_score) FROM event_criteria ec WHERE ec.event_id = e.id), 0)::float8 AS total_marks
		FROM events e
		WHERE e.id = $1
	`, eventID, core.DefaultConsolationGapPercent)
	if err != nil {
		return config, result.ErrInternal
	}
	return config, nil
}

func (r *resultRepository) GetPlacements(ctx context.Context, db sqlx.ExtContext, eventID int64) (result.Placements, error) {
	sheet := result.Placements{Positions: map[int64]int64{}, Consolations: map[int64]bool{}}
	type row struct {
		EntryID  int64  `db:"entry_id"`
		Position *int64 `db:"position"` // NULL = consolation prize
	}
	rows := []row{}
	err := sqlx.SelectContext(ctx, db, &rows,
		`SELECT entry_id, position FROM entry_placements WHERE event_id = $1`,
		eventID,
	)
	if err != nil {
		return sheet, result.ErrInternal
	}
	for _, rw := range rows {
		if rw.Position == nil {
			sheet.Consolations[rw.EntryID] = true
		} else {
			sheet.Positions[rw.EntryID] = *rw.Position
		}
	}
	return sheet, nil
}

func (r *resultRepository) HasStandings(ctx context.Context, db sqlx.ExtContext, eventID int64) (bool, error) {
	var count int64
	err := sqlx.GetContext(ctx, db, &count,
		`SELECT COUNT(*) FROM event_standings WHERE event_id = $1`,
		eventID,
	)
	if err != nil {
		return false, result.ErrInternal
	}
	return count > 0, nil
}

func (r *resultRepository) CreateResults(ctx context.Context, db sqlx.ExtContext, results []result.Result) error {
	query := `
		INSERT INTO results (event_id, entry_id, school_id, position, points, total_score, tiebreak_criterion, is_consolation)
		VALUES (:event_id, :entry_id, :school_id, :position, :points, :total_score, :tiebreak_criterion, :is_consolation)
	`
	_, err := sqlx.NamedExecContext(ctx, db, query, results)
	if err != nil {
		return errorMapper(err)
	}
	return nil
}

func (r *resultRepository) GetResultsByEventID(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]result.EventResult, error) {
	results := []result.EventResult{}
	query := `
		SELECT r.entry_id, t.chest_number, r.school_id, sc.name AS school_name,
		       r.total_score, r.position, r.points, r.tiebreak_criterion, r.is_consolation
		FROM results r
		JOIN entries t   ON t.id = r.entry_id
		JOIN schools sc  ON sc.id = r.school_id
		WHERE r.event_id = $1
		ORDER BY r.position ASC NULLS LAST, r.is_consolation DESC, t.chest_number ASC
	`
	err := sqlx.SelectContext(ctx, db, &results, query, eventID)
	if err != nil {
		return nil, result.ErrInternal
	}
	return results, nil
}

func (r *resultRepository) GetLeaderboard(ctx context.Context, db sqlx.ExtContext, filter result.LeaderboardFilter) ([]result.LeaderboardRow, error) {
	rows := []result.LeaderboardRow{}
	query := `
		SELECT sc.id AS school_id, sc.name AS school_name, sc.address AS school_address,
		       e.id AS event_id, e.title AS event_name,
		       r.entry_id, t.chest_number, r.position, r.points
		FROM results r
		JOIN events  e  ON e.id  = r.event_id
		JOIN schools sc ON sc.id = r.school_id
		JOIN entries t  ON t.id  = r.entry_id
		WHERE r.points IS NOT NULL
	`
	args := []any{}
	if filter.Category != nil {
		// Common events count towards every category's leaderboard.
		query += ` AND e.category IN ($1, $2)`
		args = append(args, *filter.Category, core.CategoryCommon)
	}
	query += ` ORDER BY sc.id, e.id, r.position`

	err := sqlx.SelectContext(ctx, db, &rows, query, args...)
	if err != nil {
		return nil, result.ErrInternal
	}
	return rows, nil
}

// GetUnscoredEntries and GetJudgeGaps power the pre-finalize readiness check.
func (r *resultRepository) GetUnscoredEntries(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]result.UnscoredEntry, error) {
	entries := []result.UnscoredEntry{}
	query := `
		SELECT t.id AS entry_id, t.chest_number, sc.name AS school_name
		FROM entries t
		JOIN schools sc ON sc.id = t.school_id
		WHERE t.event_id = $1
		  AND NOT EXISTS (
		      SELECT 1 FROM scores s
		      JOIN event_criteria ec ON ec.id = s.criteria_id
		      WHERE s.entry_id = t.id AND ec.event_id = $1
		  )
		ORDER BY t.chest_number ASC
	`
	err := sqlx.SelectContext(ctx, db, &entries, query, eventID)
	if err != nil {
		return nil, result.ErrInternal
	}
	return entries, nil
}

func (r *resultRepository) GetJudgeGaps(ctx context.Context, db sqlx.ExtContext, eventID int64) ([]result.JudgeGap, error) {
	gaps := []result.JudgeGap{}
	query := `
		SELECT u.id, u.name,
		       (SELECT COUNT(*) FROM entries WHERE event_id = $1)
		     * (SELECT COUNT(*) FROM event_criteria WHERE event_id = $1)
		     - COUNT(s.id) AS missing
		FROM event_judges ej
		JOIN users u ON u.id = ej.user_id
		LEFT JOIN scores s ON s.judge_id = ej.user_id
		    AND s.entry_id IN (SELECT id FROM entries WHERE event_id = $1)
		WHERE ej.event_id = $1
		  -- a deleted judge will never finish; their given scores still count
		  AND u.deleted_at IS NULL
		GROUP BY u.id, u.name
		HAVING COUNT(s.id) < (SELECT COUNT(*) FROM entries WHERE event_id = $1)
		                   * (SELECT COUNT(*) FROM event_criteria WHERE event_id = $1)
		ORDER BY u.name ASC
	`
	err := sqlx.SelectContext(ctx, db, &gaps, query, eventID)
	if err != nil {
		return nil, result.ErrInternal
	}
	return gaps, nil
}

func (r *resultRepository) GetTotalEntriesCount(ctx context.Context, db sqlx.ExtContext, eventID int64) (int64, error) {
	var count int64
	err := sqlx.GetContext(ctx, db, &count, `SELECT COUNT(*) FROM entries WHERE event_id = $1`, eventID)
	if err != nil {
		return 0, result.ErrInternal
	}
	return count, nil
}
