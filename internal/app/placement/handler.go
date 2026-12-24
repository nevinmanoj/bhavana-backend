package placement

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/go-playground/validator/v10"
	. "github.com/nevinmanoj/bhavana-backend/api"
	"github.com/nevinmanoj/bhavana-backend/internal/domain/placement"
)

type PlacementHandler struct {
	service   placement.PlacementService
	validator *validator.Validate
}

func NewPlacementHandler(s placement.PlacementService, v *validator.Validate) *PlacementHandler {
	return &PlacementHandler{service: s, validator: v}
}

// GET /events/{eventId}/placements
func (h *PlacementHandler) GetPlacements(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	eventID, ok := parseID(w, r, "eventId", "event")
	if !ok {
		return
	}
	placements, err := h.service.GetEventPlacements(r.Context(), eventID)
	if err != nil {
		json.NewEncoder(w).Encode(GetPlacementDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(GetResponsePage[[]placement.Placement]{
		StatusCode: http.StatusOK,
		Message:    "Positions fetched successfully",
		Data:       placements,
	})
}

// PUT /events/{eventId}/placements/{entryId}  {"position": n} or {"consolation": true}
func (h *PlacementHandler) SetPlacement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	eventID, ok := parseID(w, r, "eventId", "event")
	if !ok {
		return
	}
	entryID, ok := parseID(w, r, "entryId", "entry")
	if !ok {
		return
	}
	var req SetPlacementRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{StatusCode: http.StatusBadRequest, Message: "invalid JSON body"})
		return
	}
	if err := h.validator.Struct(req); err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{StatusCode: http.StatusBadRequest, Message: err.Error()})
		return
	}
	placements, err := h.service.SetPlacement(r.Context(), eventID, entryID, req.Position)
	if err != nil {
		json.NewEncoder(w).Encode(GetPlacementDomainErrorResponse(err))
		return
	}
	json.NewEncoder(w).Encode(PutResponsePage[[]placement.Placement]{
		StatusCode: http.StatusOK,
		Message:    "Position saved",
		Data:       placements,
	})
}

// DELETE /events/{eventId}/placements/{entryId}
func (h *PlacementHandler) ClearPlacement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	eventID, ok := parseID(w, r, "eventId", "event")
	if !ok {
		return
	}
	entryID, ok := parseID(w, r, "entryId", "entry")
	if !ok {
		return
	}
	placements, err := h.service.ClearPlacement(r.Context(), eventID, entryID)
	if err != nil {
		json.NewEncoder(w).Encode(GetPlacementDomainErrorResponse(err))
		return
	}
	// returns the sheet, so 200 rather than the usual 204 of a delete
	json.NewEncoder(w).Encode(PutResponsePage[[]placement.Placement]{
		StatusCode: http.StatusOK,
		Message:    "Position cleared",
		Data:       placements,
	})
}

func parseID(w http.ResponseWriter, r *http.Request, param, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, param), 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(ErrorResponse{StatusCode: http.StatusBadRequest, Message: "invalid " + name + " ID"})
		return 0, false
	}
	return id, true
}
