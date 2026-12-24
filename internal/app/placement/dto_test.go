package placement

import (
	"encoding/json"
	"testing"

	"github.com/go-playground/validator/v10"
)

// An entry gets either a position or a consolation prize, never both.
func TestSetPlacementRequestValidation(t *testing.T) {
	tests := []struct {
		body string
		ok   bool
	}{
		{`{"position": 2}`, true},
		{`{"consolation": true}`, true},
		{`{"position": 2, "consolation": false}`, true},
		{`{"position": null, "consolation": true}`, true},
		{`{}`, false},
		{`{"position": 0}`, false},
		{`{"position": -1}`, false},
		{`{"consolation": false}`, false},
		{`{"position": 2, "consolation": true}`, false},
	}
	v := validator.New()
	for _, tt := range tests {
		var req SetPlacementRequest
		if err := json.Unmarshal([]byte(tt.body), &req); err != nil {
			t.Fatal(err)
		}
		if err := v.Struct(req); (err == nil) != tt.ok {
			t.Errorf("%s: err = %v, want ok = %v", tt.body, err, tt.ok)
		}
	}
}
