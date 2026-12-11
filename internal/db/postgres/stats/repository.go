package stats

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/stats"
)

// statsRepository never reads the auth scope from the context: GET /stats is
// public, so there is none to read.
type statsRepository struct {
}

func NewStatsReadRepository() stats.StatsReadRepository {
	return &statsRepository{}
}

func (r *statsRepository) GetEvents(ctx context.Context, db sqlx.ExtContext) ([]stats.Event, error) {
	events := []stats.Event{}
	query := `SELECT id, title, category, age_group, max_members > 1 AS is_group FROM events WHERE status <> $1`
	if err := sqlx.SelectContext(ctx, db, &events, query, core.EventStatusDraft); err != nil {
		return nil, stats.ErrInternal
	}
	return events, nil
}

func (r *statsRepository) GetSchools(ctx context.Context, db sqlx.ExtContext) ([]stats.SchoolRow, error) {
	schools := []stats.SchoolRow{}
	// entered holds each student in at least one entry of a non-draft event,
	// once, so joining it never repeats a student row and the other counts
	// stay as they are.
	query := `
		SELECT sc.id, sc.name,
		       COUNT(st.id) FILTER (WHERE st.category = $2) AS students_pc,
		       COUNT(st.id) FILTER (WHERE st.category = $3) AS students_mc,
		       COUNT(st.id) FILTER (WHERE st.category = $4) AS students_hi,
		       COUNT(entered.student_id) FILTER (WHERE st.category = $2) AS in_events_pc,
		       COUNT(entered.student_id) FILTER (WHERE st.category = $3) AS in_events_mc,
		       COUNT(entered.student_id) FILTER (WHERE st.category = $4) AS in_events_hi,
		       sc.participants_pc, sc.participants_mc, sc.participants_hi,
		       sc.non_participants, sc.total_staff, sc.total_parents
		FROM schools sc
		LEFT JOIN students st ON st.school_id = sc.id
		LEFT JOIN (
			SELECT DISTINCT em.student_id
			FROM entry_members em
			JOIN entries t ON t.id = em.entry_id
			JOIN events e ON e.id = t.event_id
			WHERE e.status <> $5
		) entered ON entered.student_id = st.id
		WHERE sc.status = $1
		GROUP BY sc.id
		ORDER BY lower(sc.name) ASC, sc.id ASC
	`
	err := sqlx.SelectContext(ctx, db, &schools, query,
		core.SchoolStatusAccepted, core.CategoryPC, core.CategoryMC, core.CategoryHI, core.EventStatusDraft)
	if err != nil {
		return nil, stats.ErrInternal
	}
	return schools, nil
}

// GetMemberCounts counts entry members, so an individual event gives its
// participants and a group event the members of all its teams. A student can
// be in only one entry per event, so no one is counted twice. Entries are
// distinct because the join repeats each one for every member.
func (r *statsRepository) GetMemberCounts(ctx context.Context, db sqlx.ExtContext) ([]stats.MemberCount, error) {
	counts := []stats.MemberCount{}
	query := `
		SELECT t.school_id, t.event_id, COUNT(*) AS members, COUNT(DISTINCT t.id) AS entries
		FROM entries t
		JOIN entry_members em ON em.entry_id = t.id
		GROUP BY t.school_id, t.event_id
	`
	if err := sqlx.SelectContext(ctx, db, &counts, query); err != nil {
		return nil, stats.ErrInternal
	}
	return counts, nil
}

func (r *statsRepository) GetStudentCounts(ctx context.Context, db sqlx.ExtContext, eventIDs []int64) ([]stats.StudentCount, error) {
	counts := []stats.StudentCount{}
	query := `
		SELECT t.school_id, COUNT(DISTINCT em.student_id) AS students
		FROM entries t
		JOIN entry_members em ON em.entry_id = t.id
		WHERE t.event_id = ANY($1)
		GROUP BY t.school_id
	`
	if err := sqlx.SelectContext(ctx, db, &counts, query, pq.Array(eventIDs)); err != nil {
		return nil, stats.ErrInternal
	}
	return counts, nil
}
