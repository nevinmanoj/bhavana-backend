package placement

import (
	"errors"
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

func TestPlacementErrorResponse(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{placement.ErrUnauthorized, 403},
		{placement.ErrEventNotFound, 404},
		{placement.ErrEventNotOpen, 409},
		{placement.ErrLocked, 409},
		{placement.ErrConsolationFull, 409},
		{placement.ErrWinnersFull, 409},
		{placement.ErrNoConsolation, 400},
		{placement.ErrNotPositionMode, 400},
		{placement.ErrEntryMismatch, 400},
		{placement.ErrUnknownPosition, 400},
		{errors.New("boom"), 500},
	}
	for _, tt := range tests {
		resp := GetPlacementDomainErrorResponse(tt.err)
		if resp.StatusCode != tt.want {
			t.Errorf("%v: status %d, want %d", tt.err, resp.StatusCode, tt.want)
		}
		if tt.want < 500 && resp.Message != tt.err.Error() {
			t.Errorf("%v: message %q, want the error's own text", tt.err, resp.Message)
		}
	}
}
