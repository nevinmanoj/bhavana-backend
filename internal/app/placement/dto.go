package placement

// SetPlacementRequest gives an entry either a position or a consolation prize,
// never both.
type SetPlacementRequest struct {
	Position    *int64 `json:"position" validate:"required_without=Consolation,excluded_with=Consolation,omitempty,gte=1"`
	Consolation bool   `json:"consolation"`
}
