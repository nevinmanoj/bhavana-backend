package event

import (
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/domain/event"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/result"
)

// Consolation refusals reach the admin as a readable 409, including the ones
// the result domain raises while finalizing.
func TestConsolationErrorResponses(t *testing.T) {
	for _, err := range []error{event.ErrConsolationInUse, result.ErrConsolationPickNeeded, result.ErrConsolationPickInvalid} {
		if resp := GetEventDomainErrorResponse(err); resp.StatusCode != 409 || resp.Message != err.Error() {
			t.Errorf("%v: got %d %q", err, resp.StatusCode, resp.Message)
		}
	}
}
