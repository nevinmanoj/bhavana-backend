package core

import "testing"

func TestConsolationSlots(t *testing.T) {
	tests := []struct {
		name            string
		winners, listed int
		want            int
	}{
		{"1/1/1", 3, 3, 2},
		{"2/1/1", 4, 3, 1},
		{"2/2/1", 5, 3, 0},
		{"3/2/1", 6, 3, 0},
		{"1/1/none", 2, 3, 2},
		{"nobody placed", 0, 3, 2},
		{"four positions listed", 4, 4, 1},
		{"seven positions listed", 3, 7, 0},
	}
	for _, tt := range tests {
		if got := ConsolationSlots(tt.winners, tt.listed); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestConsolationMaxGap(t *testing.T) {
	tests := []struct{ total, percent, want float64 }{
		{10, 5, 0.5},
		{100, 5, 5},
		{300, 5, 15},
		{15, 2.5, 0.37}, // 0.375, rounded down
		{22, 5, 1.1},
		{70.1, 10, 7.01},
		{100, 0, 0},
		{0, 5, 0},
	}
	for _, tt := range tests {
		if got := ConsolationMaxGap(tt.total, tt.percent); got != tt.want {
			t.Errorf("ConsolationMaxGap(%v, %v) = %v, want %v", tt.total, tt.percent, got, tt.want)
		}
	}
}
