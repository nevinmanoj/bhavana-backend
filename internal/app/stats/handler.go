package stats

import (
	"encoding/json"
	"errors"
	"net/http"

	. "github.com/nevinmanoj/bhavana-backend/api"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/stats"
)

type StatsHandler struct {
	service stats.StatsService
}

func NewStatsHandler(s stats.StatsService) *StatsHandler {
	return &StatsHandler{service: s}
}

// GetPublicStats is GET /stats: no sign-in, refused while the public
// statistics switch in Settings is off.
func (h *StatsHandler) GetPublicStats(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetPublicStats(r.Context())
	writeStats(w, data, err)
}

// GetStats is GET /stats/admin: the same table for admins, switch or not.
func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetStats(r.Context())
	writeStats(w, data, err)
}

func writeStats(w http.ResponseWriter, data *stats.Stats, err error) {
	w.Header().Set("Content-Type", "application/json")
	var resp any
	switch {
	case errors.Is(err, stats.ErrNotPublic):
		resp = ErrorResponse{
			StatusCode: http.StatusForbidden,
			Message:    "Statistics are not public right now",
		}
	case err != nil:
		resp = ErrorResponse{
			StatusCode: http.StatusInternalServerError,
			Message:    "Internal server error",
		}
	default:
		resp = GetResponsePage[stats.Stats]{
			StatusCode: http.StatusOK,
			Message:    "Statistics fetched successfully",
			Data:       *data,
		}
	}
	json.NewEncoder(w).Encode(resp)
}
