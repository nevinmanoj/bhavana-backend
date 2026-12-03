package stats

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
)

// StatsReadRepository reads no auth scope from the context, so it is safe to
// call from the public GET /stats route.
type StatsReadRepository interface {
	// GetEvents returns every event that is not a draft, in no set order.
	GetEvents(ctx context.Context, db sqlx.ExtContext) ([]Event, error)
	// GetSchools returns accepted schools A-Z with their student counts.
	GetSchools(ctx context.Context, db sqlx.ExtContext) ([]SchoolRow, error)
	// GetMemberCounts returns, per school and event, the students entered.
	GetMemberCounts(ctx context.Context, db sqlx.ExtContext) ([]MemberCount, error)
}

// SettingsReader is what the service needs from the school repository: the
// public switch. Its GetSettings reads no auth scope either.
type SettingsReader interface {
	GetSettings(ctx context.Context, db sqlx.ExtContext) (*school.Settings, error)
}
