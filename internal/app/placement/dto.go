package placement

type SetPlacementRequest struct {
	Position int64 `json:"position" validate:"required,gte=1"`
}
