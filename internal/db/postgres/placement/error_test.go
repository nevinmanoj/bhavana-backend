package placement

import (
	"errors"
	"testing"

	"github.com/lib/pq"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

// The codes raised by db/init/016_create_entry_placements.sql, and what each
// becomes for the caller.
func TestErrorMapper(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{"P0701", placement.ErrEventNotOpen},
		{"P0702", placement.ErrNotPositionMode},
		{"P0703", placement.ErrEntryMismatch},
		{"23503", placement.ErrEntryMismatch},
		{"P0704", placement.ErrUnknownPosition},
		{"P0705", placement.ErrLocked},
		{"P0706", placement.ErrNoConsolation},
		{"P0707", placement.ErrConsolationFull},
		{"P0708", placement.ErrWinnersFull},
		{"XX000", placement.ErrInternal},
	}
	for _, tt := range tests {
		if got := errorMapper(&pq.Error{Code: pq.ErrorCode(tt.code)}); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.code, got, tt.want)
		}
	}
	if got := errorMapper(errors.New("connection reset")); got != placement.ErrInternal {
		t.Errorf("non-postgres error: got %v, want ErrInternal", got)
	}
}
